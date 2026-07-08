package room

import (
	"fmt"
	"log"
	"sync"
	"time"

	"aiKill/backend/ai"
	"aiKill/backend/card"
	"aiKill/backend/engine"
	"aiKill/backend/skill"
)

// ============================================================
// 房间会话
// ============================================================

// RoomPlayer 房间中的玩家
type RoomPlayer struct {
	Player *engine.Player
	Conn   *engine.PlayerConn
	Ready  bool
	IsAI   bool
	AICtrl *ai.AIPlayer
}

// Session 房间会话
type Session struct {
	RoomID  string
	Config  RoomConfig
	Players []*RoomPlayer
	Engine  *engine.Engine
	Started bool
	Over    bool
	Mode    string

	cardReg  *card.Registry
	skillReg *skill.Registry
	manager  *Manager

	mu sync.RWMutex
}

// NewSession 创建房间会话
func NewSession(roomID string, config RoomConfig, cardReg *card.Registry, skillReg *skill.Registry, manager *Manager) *Session {
	if config.MaxPlayers == 0 {
		switch config.Mode {
		case "1v1": config.MaxPlayers = 2
		case "2v2": config.MaxPlayers = 4
		case "identity5": config.MaxPlayers = 5
		default: config.MaxPlayers = 8
		}
	}
	return &Session{
		RoomID:   roomID,
		Config:   config,
		Players:  make([]*RoomPlayer, 0),
		Engine:   engine.NewEngine(cardReg, skillReg),
		cardReg:  cardReg,
		skillReg: skillReg,
		manager:  manager,
	}
}

// AddPlayer 添加玩家到房间
func (s *Session) AddPlayer(conn *engine.PlayerConn, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Started {
		return fmt.Errorf("游戏已开始")
	}
	if len(s.Players) >= s.Config.MaxPlayers {
		return fmt.Errorf("房间已满")
	}

	playerID := s.manager.AllocatePlayerID()
	player := engine.NewPlayer(playerID, name, len(s.Players))
	conn.PlayerID = playerID

	rp := &RoomPlayer{
		Player: player,
		Conn:   conn,
		Ready:  false,
		IsAI:   false,
	}

	s.Players = append(s.Players, rp)
	s.Engine.AddPlayer(player)
	s.broadcastRoomUpdate()

	log.Printf("[Session:AddPlayer] room=%s player=%s id=%d total=%d", s.RoomID, name, playerID, len(s.Players))
	return nil
}

// RemovePlayer 移除玩家
func (s *Session) RemovePlayer(playerID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, rp := range s.Players {
		if rp.Player.ID == playerID {
			s.Players = append(s.Players[:i], s.Players[i+1:]...)
			break
		}
	}
	s.broadcastRoomUpdate()
}

// PlayerReady 准备/取消准备
func (s *Session) PlayerReady(playerID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rp := range s.Players {
		if rp.Player.ID == playerID {
			rp.Ready = !rp.Ready
			break
		}
	}
	s.broadcastRoomUpdate()
}

// StartGame 开始游戏
func (s *Session) StartGame(requesterID int) {
	s.mu.Lock()

	if s.Started {
		s.mu.Unlock()
		return
	}

	// 检查人数
	humanCount := 0
	for _, rp := range s.Players {
		if !rp.IsAI {
			humanCount++
		}
	}
	if humanCount < 1 {
		s.mu.Unlock()
		return
	}

	// 补齐 AI
	modeNeeds := 8
	switch s.Config.Mode {
	case "1v1": modeNeeds = 2
	case "2v2": modeNeeds = 4
	case "identity5": modeNeeds = 5
	}
	needAI := modeNeeds - len(s.Players)
	aiNames := []string{"曹操", "刘备", "孙权", "张角", "司马懿", "夏侯惇", "赵云", "许褚"}
	aiSkills := [][]string{
		{"护驾"},           // 曹操
		{"激将"},           // 刘备
		{"救援"},           // 孙权
		{},                // 张角
		{"反馈", "鬼才"},   // 司马懿
		{"刚烈"},           // 夏侯惇
		{"龙魂"},           // 赵云
		{},                // 许褚
	}

	for i := 0; i < needAI && i < len(aiNames); i++ {
		name := aiNames[i]
		aiPlayer := s.manager.AIPlayer(name)
		player := engine.NewPlayer(aiPlayer.ID, name, len(s.Players))
		player.Skills = append(player.Skills, aiSkills[i]...)

		rp := &RoomPlayer{
			Player: player,
			Conn:   nil,
			Ready:  true,
			IsAI:   true,
			AICtrl: aiPlayer,
		}
		s.Players = append(s.Players, rp)
		s.Engine.AddPlayer(player)
		log.Printf("[Session:StartGame] added AI player=%s", name)
	}

	// 设置游戏模式
	if s.Config.Mode != "" {
		s.Engine.Mode = s.Config.Mode
	} else {
		s.Engine.Mode = "identity8"
	}

	// 分配身份/队伍
	s.Engine.AssignRoles()

	// 注册所有技能触发器
	for _, rp := range s.Players {
		s.skillReg.RegisterAllTriggers(s.Engine, rp.Player)
	}

	s.Started = true
	s.mu.Unlock()

	s.broadcastRoomUpdate()

	// 在 goroutine 中运行游戏（StartGame 会阻塞直到需要人类玩家操作）
	go s.runGameLoop()
}

// runGameLoop 在 goroutine 中运行游戏主循环
func (s *Session) runGameLoop() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Session:Panic] room=%s err=%v", s.RoomID, r)
		}
	}()

	// 在每个玩家回合前，设置 AI 控制标志
	// 在 goroutine 中启动 StartGame，并拦截 play/discard 阶段的等待
	go func() {
		s.setupAIPlayerHooks()
		s.Engine.StartGame()
		s.mu.Lock()
		s.Over = s.Engine.Over
		s.mu.Unlock()
		s.broadcastGameState()
	}()

	// 游戏主循环：持续广播状态 + AI 自动出牌
	for {
		s.mu.RLock()
		over := s.Engine.Over
		s.mu.RUnlock()

		if over {
			s.broadcastGameOver(s.Engine.Winner)
			return
		}

		s.broadcastGameState()

		// AI 自动出牌
		s.autoPlayAI()

		time.Sleep(300 * time.Millisecond)
	}
}

// setupAIPlayerHooks 在每个回合前检查当前玩家是否为 AI，设置标志
func (s *Session) setupAIPlayerHooks() {
	// 注册 turnBegin 触发器：在玩家回合开始时检查是否为 AI
	s.Engine.RegisterTrigger(&engine.Trigger{
		Name:  "_system_check_ai",
		Event: engine.EventTurnBegin,
		Phase: engine.TriggerPhaseBefore,
		Forced: true,
		Filter: func(e *engine.GameEvent) bool {
			return true
		},
		Execute: func(event *engine.GameEvent) engine.TriggerResult {
			current := event.Engine.CurrentPlayer()
			if current == nil {
				return engine.TriggerContinue
			}
			s.mu.RLock()
			for _, rp := range s.Players {
				if rp.Player.ID == current.ID && rp.IsAI {
					s.mu.RUnlock()
					event.Engine.IsAIControlled = true
					return engine.TriggerContinue
				}
			}
			s.mu.RUnlock()
			event.Engine.IsAIControlled = false
			return engine.TriggerContinue
		},
	})

	// 注册 play phase begin 触发器：AI 自动出牌
	// 暂时禁用：AI 触发器在 runStack 内部直接执行卡牌效果会导致栈管理混乱
	// AI 通过外部 WebSocket 客户端（如 duel 测试程序）出牌
	s.Engine.RegisterTrigger(&engine.Trigger{
		Name:  "_system_ai_play_DISABLED",
		Event: engine.EventPhaseBegin,
		Phase: engine.TriggerPhaseContent,
		Forced: true,
		Filter: func(e *engine.GameEvent) bool {
			return false // 永远不触发
		},
		Execute: func(event *engine.GameEvent) engine.TriggerResult {
			return engine.TriggerContinue
		},
	})
}

// ============================================================
// 游戏操作接口（处理人类玩家的 WebSocket 消息）
// ============================================================

// autoPlayAI AI 玩家自动出牌（在 runGameLoop 独立 goroutine 中调用）
func (s *Session) autoPlayAI() {
	// 检查是否是 AI 玩家的回合
	if !s.Engine.IsAIControlled {
		return
	}
	if s.Engine.Phase != engine.PhasePlay {
		return
	}

	// 找到当前 AI 玩家
	current := s.Engine.CurrentPlayer()
	if current == nil {
		return
	}

	s.mu.RLock()
	var aiCtrl *ai.AIPlayer
	for _, rp := range s.Players {
		if rp.Player.ID == current.ID && rp.IsAI && rp.AICtrl != nil {
			aiCtrl = rp.AICtrl
			break
		}
	}
	s.mu.RUnlock()

	if aiCtrl == nil {
		return
	}

	// AI 决策
	actions := aiCtrl.PlayPhase(s.Engine, current)

	// 过滤掉重复装备的 action
	filteredActions := make([]ai.AIAction, 0, len(actions))
	for _, act := range actions {
		// 查找卡牌实例
		var found *engine.CardInstance
		for _, c := range current.HandCards {
			if c.ID == act.CardID {
				found = c
				break
			}
		}
		if found == nil {
			continue
		}
		// 检查是否已装备同类型
		switch found.Def.Subtype {
		case engine.SubtypeWeapon:
			if current.EquipWeapon != nil {
				continue
			}
		case engine.SubtypeArmor:
			if current.EquipArmor != nil {
				continue
			}
		case engine.SubtypePlusHorse:
			if current.EquipPlusHorse != nil {
				continue
			}
		case engine.SubtypeMinusHorse:
			if current.EquipMinusHorse != nil {
				continue
			}
		}
		filteredActions = append(filteredActions, act)
	}

	if len(filteredActions) == 0 {
		// 结束出牌
		s.mu.Lock()
		s.Engine.PlayPhaseDone = true
		s.Engine.RespondToPrompt(&engine.PromptResponse{
			PlayerID: current.ID,
			Type:     "play_card",
			Cancel:   true,
		})
		s.mu.Unlock()
		return
	}

	// 执行第一个 action（一次只执行一个，避免复杂状态）
	act := filteredActions[0]
	s.mu.Lock()
	defer s.mu.Unlock()

	card := current.RemoveCard(act.CardID)
	if card == nil {
		return
	}

	// 检查 CanUse（不可用时放回手牌，响应 prompt 继续）
	if cardExt := s.cardReg.GetExt(card.Def.Name); cardExt != nil && cardExt.CanUse != nil {
		if !cardExt.CanUse(s.Engine, current, card) {
			current.AddCard(card)
			log.Printf("[AutoPlayAI] can't use card=%s, skip", card.Name)
			s.Engine.RespondToPrompt(&engine.PromptResponse{
				PlayerID: current.ID,
				Type:     "play_card",
				Cancel:   false,
			})
			return
		}
	}

	targets := make([]*engine.Player, 0)
	if act.TargetID > 0 {
		t := s.Engine.FindPlayerByID(act.TargetID)
		if t != nil {
			targets = append(targets, t)
		}
	}

	cardExt := s.cardReg.GetExt(card.Def.Name)
	if cardExt != nil && cardExt.Effect != nil {
		cardExt.Effect(s.Engine, current, targets, card)
	}
	if card.Def.Type != engine.TypeEquip {
		s.Engine.DiscardCard(card)
	}

	// 响应 prompt 让循环继续
	s.Engine.RespondToPrompt(&engine.PromptResponse{
		PlayerID: current.ID,
		Type:     "play_card",
		Cancel:   false,
	})
}

// PlayCard 出牌
func (s *Session) PlayCard(playerID int, cardIDs []int, targetIDs []int) {
	log.Printf("[Session:PlayCard:Entry] player=%d cardIDs=%v targetIDs=%v", playerID, cardIDs, targetIDs)
	s.mu.Lock()
	defer s.mu.Unlock()

	player := s.Engine.FindPlayerByID(playerID)
	if player == nil {
		return
	}

	// 检查是否在当前玩家的出牌阶段
	current := s.Engine.CurrentPlayer()
	if current == nil || current.ID != playerID {
		log.Printf("[Session:PlayCard] not current player, current=%d sender=%d",
			func() int {
				if current != nil {
					return current.ID
				}
				return -1
			}(), playerID)
		return
	}

	if s.Engine.Phase != engine.PhasePlay {
		return
	}

	if len(cardIDs) == 0 {
		// 结束出牌阶段
		s.Engine.PlayPhaseDone = true
		s.Engine.RespondToPrompt(&engine.PromptResponse{
			PlayerID: playerID,
			Type: "play_card",
			Cancel: true,
		})
		return
	}

	// 移除手牌并执行效果
	cards := make([]*engine.CardInstance, 0)
	for _, cid := range cardIDs {
		card := player.RemoveCard(cid)
		if card != nil {
			// 检查 CanUse（杀限一次、桃受伤时等）
			if cardExt := s.cardReg.GetExt(card.Def.Name); cardExt != nil && cardExt.CanUse != nil {
				if !cardExt.CanUse(s.Engine, player, card) {
					// 不可使用，放回手牌
					player.AddCard(card)
					log.Printf("[Session:PlayCard] can't use card=%s, returned to hand", card.Name)
					continue
				}
			}
			cards = append(cards, card)
		} else {
			log.Printf("[Session:PlayCard] card not found in hand, cid=%d hand_ids=%v", cid, func() []int {
				ids := make([]int, len(player.HandCards))
				for i, c := range player.HandCards { ids[i] = c.ID }
				return ids
			}())
		}
	}

	if len(cards) == 0 {
		log.Printf("[Session:PlayCard] card not usable, respond prompt to continue")
		// 必须响应 prompt，否则出牌阶段卡住
		s.Engine.RespondToPrompt(&engine.PromptResponse{
			PlayerID: playerID,
			Type:     "play_card",
			Cancel:   false,
		})
		s.broadcastGameState()
		return
	}

	card := cards[0]

	// 查找目标
	targets := make([]*engine.Player, 0)
	for _, tid := range targetIDs {
		t := s.Engine.FindPlayerByID(tid)
		if t != nil {
			targets = append(targets, t)
		}
	}

	// 执行卡牌效果
	cardExt := s.cardReg.GetExt(card.Def.Name)
	if cardExt != nil && cardExt.Effect != nil {
		cardExt.Effect(s.Engine, player, targets, card)
	}

	// 装备牌不进入弃牌堆（EquipCard 已将其装备到装备区）
	// 其他牌（基本牌/锦囊牌）进入弃牌堆
	if card.Def.Type != engine.TypeEquip {
		s.Engine.DiscardCard(card)
	}
	log.Printf("[Session:PlayCard] player=%s card=%s type=%v targets=%d", player.Name, cards[0].Name, card.Def.Type, len(targets))

	// 响应 prompt，让出牌阶段循环继续（等待下一张牌或结束）
	s.Engine.RespondToPrompt(&engine.PromptResponse{
		PlayerID: playerID,
		Type: "play_card",
		Cancel: false,
	})
	s.broadcastGameState()
}

// CancelAction 取消当前操作 / 结束出牌阶段
func (s *Session) CancelAction(playerID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := s.Engine.CurrentPlayer()
	if current == nil || current.ID != playerID {
		return
	}

	s.Engine.RespondToPrompt(&engine.PromptResponse{
		PlayerID: playerID,
		Cancel:   true,
	})

	if s.Engine.Phase == engine.PhasePlay {
		s.Engine.PlayPhaseDone = true
	}
}

// SelectCards 选择卡牌（响应弃牌 prompt）
func (s *Session) SelectCards(playerID int, cardIDs []int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Engine.RespondToPrompt(&engine.PromptResponse{
		PlayerID: playerID,
		Type: "discard",
		CardIDs: cardIDs,
	})

	s.broadcastGameState()
}

// SelectTarget 选择目标
func (s *Session) SelectTarget(playerID int, targetID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Engine.RespondToPrompt(&engine.PromptResponse{
		PlayerID: playerID,
		TargetID: targetID,
	})
}

// UseSkill 使用技能
func (s *Session) UseSkill(playerID int, skillName string, targetIDs []int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	player := s.Engine.FindPlayerByID(playerID)
	if player == nil {
		return
	}

	log.Printf("[Session:UseSkill] player=%s skill=%s", player.Name, skillName)

	event := s.Engine.NewEvent(engine.EventUseCard).SetSource(player)
	if len(targetIDs) > 0 {
		targets := make([]*engine.Player, 0)
		for _, tid := range targetIDs {
			t := s.Engine.FindPlayerByID(tid)
			if t != nil {
				targets = append(targets, t)
			}
		}
		event.SetTargets(targets)
	}
	s.Engine.FireEvent(event)
	s.broadcastGameState()
}

// ChatMessage 聊天
func (s *Session) ChatMessage(playerID int, text string) {
	player := s.Engine.FindPlayerByID(playerID)
	if player == nil {
		return
	}
	s.broadcastChat(player.Name, text)
}

// PlayerDisconnected 玩家断线（替换为 AI）
func (s *Session) PlayerDisconnected(playerID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rp := range s.Players {
		if rp.Player.ID == playerID && !rp.IsAI {
			rp.IsAI = true
			rp.AICtrl = s.manager.AIPlayer(rp.Player.Name + "(AI)")
			log.Printf("[Session:Disconnect] player=%s replaced with AI", rp.Player.Name)
		}
	}
	s.broadcastRoomUpdate()
}

// ============================================================
// 广播方法
// ============================================================

// broadcastGameState 广播游戏状态
func (s *Session) broadcastGameState() {
	snapshot := s.Engine.ToStateSnapshot()

	for _, rp := range s.Players {
		if rp.IsAI || rp.Conn == nil {
			continue
		}
		_ = s.Engine.GetPlayerHandCards(rp.Player.ID) // 不再打印广播日志

		type PlayerView struct {
			engine.GameStateSnapshot
			MyHand  []engine.CardInstanceInfo `json:"my_hand"`
			MyID    int                        `json:"my_id"`
			MyRole  string                     `json:"my_role"`
			Prompt  *engine.Prompt             `json:"prompt,omitempty"`
		}

		view := PlayerView{
			GameStateSnapshot: snapshot,
			MyHand:            s.Engine.GetPlayerHandCards(rp.Player.ID),
			MyID:              rp.Player.ID,
			MyRole:            rp.Player.Role.String(),
			Prompt:            s.Engine.PendingPrompt,
		}

		rp.Conn.SendStateSync(view)
	}
}

// broadcastRoomUpdate 广播房间更新
func (s *Session) broadcastRoomUpdate() {
	players := make([]map[string]interface{}, 0)
	for _, rp := range s.Players {
		p := map[string]interface{}{
			"id":    rp.Player.ID,
			"name":  rp.Player.Name,
			"seat":  rp.Player.Seat,
			"ready": rp.Ready,
			"is_ai": rp.IsAI,
		}
		players = append(players, p)
	}

	msg := map[string]interface{}{
		"room_id": s.RoomID,
		"players": players,
		"max":     s.Config.MaxPlayers,
		"started": s.Started,
		"mode":    "八人身份局",
	}

	for _, rp := range s.Players {
		if !rp.IsAI && rp.Conn != nil {
			rp.Conn.SendMsg(engine.ServerMessage{
				Type: "room_update",
				Data: msg,
			})
		}
	}
}

// broadcastChat 广播聊天
func (s *Session) broadcastChat(playerName, text string) {
	for _, rp := range s.Players {
		if !rp.IsAI && rp.Conn != nil {
			rp.Conn.SendMsg(engine.ServerMessage{
				Type: "chat_message",
				Data: map[string]string{"player": playerName, "text": text},
			})
		}
	}
}

// broadcastGameOver 广播游戏结束
func (s *Session) broadcastGameOver(winner string) {
	for _, rp := range s.Players {
		if !rp.IsAI && rp.Conn != nil {
			rp.Conn.SendMsg(engine.ServerMessage{
				Type: "game_over",
				Data: map[string]string{
					"winner":  winner,
					"message": fmt.Sprintf("游戏结束！%s胜利！", winner),
				},
			})
		}
	}
}

// Status 房间状态
func (s *Session) Status() string {
	if s.Over {
		return "finished"
	}
	if s.Started {
		return "playing"
	}
	return "waiting"
}
