package engine

import (
	"fmt"
	"log"
	"math/rand"
	"sort"
)

// ============================================================
// 游戏整体流程编排 — 严格对齐 noname content.js phaseLoop + phase()
//
// noname phaseLoop (content.js:3028-3051):
//   step 0: 分配座位号
//   step 1: player.phase() — 当前玩家回合
//   step 2: event.trigger("phaseOver")
//   step 3: event.player = event.player.next → goto(1) 无限循环
//
// noname phase() (content.js:3635-3852):
//   step 0: trigger("phaseBefore")          ← turnBefore
//   step 2: trigger("phaseBeforeStart")     ← turnBeforeStart
//   step 3: trigger("phaseBeforeEnd")       ← turnBeforeEnd
//   step 4: [翻面检测] — player.isTurnedOver() → event.cancel()
//   step 6: trigger("phaseBeginStart")      ← turnBeginStart
//   step 7: trigger("phaseBegin")           ← turnBegin
//   step 8-10: [阶段循环] phaseChange → phaseZhunbei → phaseJudge → ... → phaseJieshu
//   step 11: trigger("phaseEnd")            ← turnEnd
//   step 12: trigger("phaseAfter")          ← turnAfter
//   step 13: cleanup
// ============================================================

// StartGame 开始游戏
func (eng *Engine) StartGame() {
	eng.Started = true
	eng.DrawPile = make([]*CardInstance, 0)
	eng.DiscardPile = make([]*CardInstance, 0)

	log.Printf("[GameFlow:StartGame] players=%d", len(eng.Players))

	eng.BuildDeck()
	eng.ShuffleDeck()

	// 每人摸4张初始手牌
	for _, p := range eng.Players {
		cards := eng.DrawCards(4)
		p.HandCards = append(p.HandCards, cards...)
		log.Printf("[GameFlow:InitHand] player=%s cards=%d", p.Name, len(cards))
	}

	// 从座位0（主公）开始
	eng.CurrentTurn = 0
	eng.RoundNumber = 1

	// 触发回合开始事件
	eng.FireEvent(eng.NewEvent(EventRoundStart))

	// 进入第一个玩家的回合
	eng.startPlayerTurn()
}

// ============================================================
// 玩家回合：完全对齐 noname phase()
//   phaseBefore → phaseBeforeStart → phaseBeforeEnd → [翻面]
//     → phaseBeginStart → phaseBegin → [阶段循环] → phaseEnd → phaseAfter
// ============================================================

// startPlayerTurn 开始当前玩家的完整回合
func (eng *Engine) startPlayerTurn() {
	current := eng.CurrentPlayer()
	if current == nil {
		return
	}

	log.Printf("[GameFlow:TurnStart] player=%s seat=%d round=%d", current.Name, current.Seat, eng.RoundNumber)

	// === step 0: phaseBefore (回合开始前) ===
	eng.FireEvent(eng.NewEvent(EventTurnBefore).SetTarget(current))

	// === step 2: phaseBeforeStart (回合开始后②) ===
	eng.FireEvent(eng.NewEvent(EventTurnBeforeStart).SetTarget(current))

	// === step 3: phaseBeforeEnd (回合开始后④) ===
	eng.FireEvent(eng.NewEvent(EventTurnBeforeEnd).SetTarget(current))

	// === step 4: 翻面检测 ===
	// 对齐 noname: if (player.isTurnedOver()) { player.turnOver(); event.cancel(); }
	if current.TurnedOver {
		log.Printf("[GameFlow:TurnOver] player=%s is turned over, skipping turn", current.Name)
		current.TurnedOver = false // 翻回正面
		current.PhaseSkipped = true

		// 翻面跳过整个回合 → 直接跳到 phaseAfter
		eng.FireEvent(eng.NewEvent(EventTurnAfter).SetTarget(current))
		eng.endPlayerTurn()
		return
	}

	// === step 6: phaseBeginStart (回合开始后⑦) ===
	eng.FireEvent(eng.NewEvent(EventTurnBeginStart).SetTarget(current))

	// === step 7: phaseBegin (回合开始后⑨) ===
	eng.FireEvent(eng.NewEvent(EventTurnBegin).SetTarget(current))

	// 重置回合内状态
	current.ClearRoundState()
	current.PhaseSkipped = false

	// === step 8-10: 阶段循环 ===
	eng.phaseLoop()
}

// phaseLoop 阶段循环：遍历六个阶段，逐个执行
// 对齐 noname step 8-10
func (eng *Engine) phaseLoop() {
	current := eng.CurrentPlayer()
	if current == nil {
		return
	}

	phases := AllPhases()

	for _, phase := range phases {
		// === trigger phaseChange (阶段切换事件) ===
		eng.FireEvent(eng.NewEvent(EventPhaseChange).
			SetData("phase", phase.String()).
			SetData("prev_phase", eng.Phase.String()))

		// === 执行当前阶段 ===
		eng.executePhase(phase)

		// 如果玩家在阶段执行中死亡，终止后续阶段
		if !current.IsAlive() {
			log.Printf("[GameFlow:PhaseAbort] player=%s died during phase=%s", current.Name, phase.String())
			break
		}
	}

	// === step 11: phaseEnd (回合结束) ===
	eng.FireEvent(eng.NewEvent(EventTurnEnd).SetTarget(current))

	// === step 12: phaseAfter (回合结束后) ===
	eng.FireEvent(eng.NewEvent(EventTurnAfter).SetTarget(current))

	// === step 13: 清理 ===
	eng.endPlayerTurn()
}

// ============================================================
// 阶段执行：对齐 noname 各阶段的 Begin/Content/End 子步骤
// 参考 noname 的 phaseZhunbei/phaseJudge/phaseDraw/phaseUse/phaseDiscard/phaseJieshu
// ============================================================

// executePhase 执行单个阶段
func (eng *Engine) executePhase(phase GamePhase) {
	current := eng.CurrentPlayer()
	if current == nil || !current.IsAlive() {
		return
	}

	eng.Phase = phase
	eng.PhaseStep = StepBegin

	log.Printf("[GameFlow:EnterPhase] player=%s phase=%s", current.Name, phase.String())

	// === 检查 skipList ===
	// 对齐 noname: 每个阶段函数内第一步检查 skipList
	if eng.isPhaseSkipped(current.Seat, phase) {
		log.Printf("[GameFlow:PhaseSkipped] player=%s phase=%s (in skipList)", current.Name, phase.String())
		// 只触发阶段结束事件，但不执行内容
		eng.FireEvent(eng.NewEvent(EventPhaseEnd).
			SetData("phase", phase.String()).
			SetData("skipped", true))
		return
	}

	// === 阶段 Begin 事件 ===
	eng.FireEvent(eng.NewEvent(EventPhaseBegin).
		SetData("phase", phase.String()).
		SetData("player", current.Name))

	// === 阶段 Content ===
	eng.PhaseStep = StepProcess
	eng.executePhaseContent(phase)

	// === 阶段 End 事件 ===
	eng.PhaseStep = StepEnd
	eng.FireEvent(eng.NewEvent(EventPhaseEnd).
		SetData("phase", phase.String()).
		SetData("player", current.Name))
}

// executePhaseContent 执行各阶段具体内容
func (eng *Engine) executePhaseContent(phase GamePhase) {
	current := eng.CurrentPlayer()
	if current == nil {
		return
	}

	switch phase {
	case PhasePrepare:
		// 准备阶段：触发觉醒技、判定等
		// noname L3886-3889: phaseZhunbei → event.trigger(event.name)
		// 注意: EventPhaseBegin 已在 executePhase 中触发，此处不重复触发
		log.Printf("[GameFlow:PhasePrepare] player=%s", current.Name)

	case PhaseJudge:
		// 判定阶段：依次处理判定区中的延时锦囊
		// noname L3890-3943: phaseJudge → step 0 check cards → step 1-3 judge each
		eng.processJudgeCards(current)

	case PhaseDraw:
		// 摸牌阶段 — 严格对齐 noname phaseDraw L3948-3976
		// step 0: event.trigger("phaseDrawBegin1")
		eng.FireEvent(eng.NewEvent(EventDrawBegin1).SetTarget(current))
		// step 1: event.trigger("phaseDrawBegin2")
		eng.FireEvent(eng.NewEvent(EventDrawBegin2).SetTarget(current))
		// step 2: draw cards
		cards := eng.DrawCards(DrawPerTurn)
		for _, c := range cards {
			current.AddCard(c)
		}
		log.Printf("[GameFlow:PhaseDraw] player=%s drew=%d cards total_hand=%d", current.Name, len(cards), len(current.HandCards))

		// step 3: event.cards = result
		eng.FireEvent(eng.NewEvent(EventDrawCard).
			SetCards(cards).
			SetData("count", len(cards)))

	case PhasePlay:
		// 出牌阶段 — 对齐 noname phaseUse L3977-4024
		// step 1: phaseUseBefore → step 2: phaseUseBegin → step 3-4: chooseToUse 循环 → step 5-6: End/After
		eng.PlayPhaseDone = false
		log.Printf("[GameFlow:PhasePlay] player=%s entering play phase", current.Name)

		// noname step 1-2
		eng.FireEvent(eng.NewEvent(EventPhaseUseBefore).SetTarget(current))
		eng.FireEvent(eng.NewEvent(EventPhaseUseBegin).SetTarget(current))

		// noname step 3-4: chooseToUse() 循环
		// 人类玩家: 循环等待出牌，直到点"结束回合"
		// AI 玩家: _system_ai_play 触发器在 EventPhaseBegin Content 阶段执行
		if !eng.IsAIControlled {
			for !eng.PlayPhaseDone {
				eng.SetPrompt(current.ID, "play_card",
					fmt.Sprintf("出牌阶段，请选择卡牌使用（手牌%d张）", len(current.HandCards)),
					0, len(current.HandCards))
				resp := eng.WaitForPrompt()
				eng.ClearPrompt()
				if resp.Cancel {
					eng.PlayPhaseDone = true
					log.Printf("[GameFlow:PhasePlay] player=%s ended play phase", current.Name)
				}
				// 卡牌使用由 session.PlayCard 在 prompt 响应前调用
			}
		}

		// noname step 5-6
		eng.FireEvent(eng.NewEvent(EventPhaseUseEnd).SetTarget(current))
		eng.FireEvent(eng.NewEvent(EventPhaseUseAfter).SetTarget(current))

	case PhaseDiscard:
		// 弃牌阶段 — noname L4025-4042
		// step 0: event.trigger("phaseDiscard")
		eng.FireEvent(eng.NewEvent(EventPhaseDiscard).SetTarget(current))
		maxCards := current.HP
		// 血裔等技能手牌上限修正
		if v, ok := current.Marks["血裔"]; ok {
			maxCards += v
		}
		excess := len(current.HandCards) - maxCards
		if excess > 0 {
			log.Printf("[GameFlow:PhaseDiscard] player=%s needs_discard=%d hand=%d hp=%d",
				current.Name, excess, len(current.HandCards), current.HP)

			// noname L4025-4042: player.chooseToDiscard(num, true)
			cards := eng.ChooseToDiscard(current, excess, fmt.Sprintf("手牌上限%d，请弃置%d张牌", maxCards, excess))
			for _, c := range cards {
				log.Printf("[GameFlow:PhaseDiscard] player=%s discarded=%s", current.Name, c.Name)
			}
		}

	case PhaseEnd:
		// 结束阶段
		// noname: phaseJieshu → 触发技能（如闭月摸牌）
		log.Printf("[GameFlow:PhaseEnd] player=%s", current.Name)
	}
}

// ============================================================
// 回合结束 + 下一玩家切换
// 对齐 noname step 12-13 + phaseLoop step 2-3
// ============================================================

// endPlayerTurn 结束当前玩家回合，切换到下一个存活玩家
func (eng *Engine) endPlayerTurn() {
	current := eng.CurrentPlayer()
	if current != nil {
		// 清除跳过列表（对齐 noname: 回合结束时清理 skipList）
		delete(eng.SkipList, current.Seat)
		log.Printf("[GameFlow:TurnEnd] player=%s", current.Name)
	}

	// === trigger phaseOver ===
	eng.FireEvent(eng.NewEvent(EventPhaseOver))

	// === 找下一个存活玩家 ===
	nextIdx := eng.findNextAlivePlayer(eng.CurrentTurn)
	eng.CurrentTurn = nextIdx

	// 检查轮数
	if eng.CurrentTurn == 0 {
		eng.RoundNumber++
		log.Printf("[GameFlow:NewRound] round=%d", eng.RoundNumber)
		eng.FireEvent(eng.NewEvent(EventRoundStart))
	}

	// 检查游戏是否结束
	eng.checkAndHandleGameOver()

	// 如果游戏未结束，开始下一个玩家的回合
	if !eng.Over {
		eng.startPlayerTurn()
	}
}

// findNextAlivePlayer 找到下一个存活玩家（逆时针）
func (eng *Engine) findNextAlivePlayer(from int) int {
	total := len(eng.Players)
	for i := 1; i <= total; i++ {
		idx := (from + i) % total
		if eng.Players[idx].IsAlive() {
			return idx
		}
	}
	return 0
}

// ============================================================
// 判定系统
// 对齐 noname phaseJudge + 各延时锦囊判定逻辑
// ============================================================

// processJudgeCards 处理判定区中的延时锦囊
// 对齐 noname: 按后进先出顺序，每张牌进行判定
func (eng *Engine) processJudgeCards(player *Player) {
	if len(player.JudgeArea) == 0 {
		return
	}
	log.Printf("[GameFlow:ProcessJudge] player=%s judge_cards=%d", player.Name, len(player.JudgeArea))

	// 新的判定区（处理后的剩余）
	newJudgeArea := make([]*CardInstance, 0)

	// 后进先出：最后放置的先判定
	for i := len(player.JudgeArea) - 1; i >= 0; i-- {
		card := player.JudgeArea[i]
		keep := eng.processSingleJudge(player, card)
		if keep {
			newJudgeArea = append(newJudgeArea, card)
		}
	}

	player.JudgeArea = newJudgeArea
}

// processSingleJudge 处理单张延时锦囊的判定
// 返回 true 表示牌需要保留在判定区（如闪电未命中传递给下家）
func (eng *Engine) processSingleJudge(player *Player, card *CardInstance) bool {
	// 摸一张判定牌
	judgeCard := eng.DrawCard()
	if judgeCard == nil {
		return false
	}

	log.Printf("[判定] %s 的 %s 判定结果为 %s", player.Name, card.Name, judgeCard.String())

	judgeEvent := eng.NewEvent(EventJudgeStart).
		SetTarget(player).
		SetCard(card).
		SetData("judge_card", judgeCard.String()).
		SetData("judge_suit", int(judgeCard.Suit)).
		SetData("judge_number", judgeCard.Number)
	eng.FireEvent(judgeEvent)

	if judgeEvent.Cancelled {
		if card.Name == "闪电" {
			nextPlayer := eng.nextAlivePlayer(player)
			if nextPlayer != nil && nextPlayer != player {
				nextPlayer.JudgeArea = append(nextPlayer.JudgeArea, card)
				eng.AddLog("闪电判定被取消，传递给 %s", nextPlayer.Name)
			} else {
				eng.DiscardPile = append(eng.DiscardPile, card)
			}
		} else {
			eng.DiscardPile = append(eng.DiscardPile, card)
		}
		eng.DiscardPile = append(eng.DiscardPile, judgeCard)
		return false
	}

	finalSuit := CardSuit(judgeCard.Suit)
	finalNumber := judgeCard.Number
	if v, ok := judgeEvent.Data["judge_suit"]; ok { finalSuit = CardSuit(v.(int)) }
	if v, ok := judgeEvent.Data["judge_number"]; ok { finalNumber = v.(int) }

	keep := false

	switch card.Name {
	case "乐不思蜀":
		if finalSuit != SuitHeart {
			eng.AddLog("乐不思蜀判定为 %s，%s 跳过出牌阶段", judgeCard.Suit.String(), player.Name)
			eng.SkipPhase(player.Seat, PhasePlay)
		} else {
			eng.AddLog("乐不思蜀判定为红桃，%s 正常出牌", player.Name)
		}

	case "兵粮寸断":
		if finalSuit != SuitClub {
			eng.AddLog("兵粮寸断判定为 %s，%s 跳过摸牌阶段", judgeCard.Suit.String(), player.Name)
			eng.SkipPhase(player.Seat, PhaseDraw)
		} else {
			eng.AddLog("兵粮寸断判定为梅花，%s 正常摸牌", player.Name)
		}

	case "闪电":
		// 黑桃2-9 → 受到3点雷属性伤害
		if finalSuit == SuitSpade && finalNumber >= 2 && finalNumber <= 9 {
			log.Printf("[GameFlow:JudgeShanDian] player=%s HIT! thunder damage=3", player.Name)
			eng.ApplyDamage(&Damage{
				From:   nil,
				To:     player,
				Amount: 3,
				Type:   DamageThunder,
			})
		} else {
			// 未命中，传递给下家
			nextPlayer := eng.nextAlivePlayer(player)
			if nextPlayer != nil && nextPlayer != player {
				nextPlayer.JudgeArea = append(nextPlayer.JudgeArea, card)
				log.Printf("[GameFlow:JudgeShanDian] missed, passed to player=%s", nextPlayer.Name)
			} else {
				eng.DiscardPile = append(eng.DiscardPile, card)
			}
			keep = true // 闪电传递给下家，不从判定区移除
		}
	}

	// 判定牌进入弃牌堆
	eng.DiscardPile = append(eng.DiscardPile, judgeCard)
	// 移除判定区牌（闪电由 keep 控制）
	if !keep {
		eng.DiscardPile = append(eng.DiscardPile, card)
	}

	// noname L9561: trigger("judgeFixing") — 判定修正后事件（鬼才等改判技能最终修正）
	eng.FireEvent(eng.NewEvent(EventJudgeFixing).
		SetTarget(player).
		SetCard(card).
		SetData("judge_card", judgeCard.String()).
		SetData("final_suit", int(finalSuit)).
		SetData("final_number", finalNumber))

	// 触发判定结果事件（After 阶段）
	eng.FireEvent(eng.NewEvent(EventJudgeResult).
		SetTarget(player).
		SetCard(card).
		SetData("judge_card", judgeCard.String()).
		SetData("final_suit", int(finalSuit)).
		SetData("final_number", finalNumber))

	return keep
}

// ============================================================
// SkipList 跳过机制
// 对齐 noname: player.skipList 在阶段检查
// ============================================================

// SkipPhase 标记跳过玩家的某个阶段
func (eng *Engine) SkipPhase(seat int, phase GamePhase) {
	if eng.SkipList[seat] == nil {
		eng.SkipList[seat] = make([]GamePhase, 0)
	}
	eng.SkipList[seat] = append(eng.SkipList[seat], phase)
	log.Printf("[GameFlow:SkipPhase] seat=%d phase=%s", seat, phase.String())
}

// isPhaseSkipped 检查阶段是否被跳过
func (eng *Engine) isPhaseSkipped(seat int, phase GamePhase) bool {
	for _, p := range eng.SkipList[seat] {
		if p == phase {
			return true
		}
	}
	return false
}

// ============================================================
// 游戏结束检查
// ============================================================

// checkAndHandleGameOver 检查游戏是否结束
func (eng *Engine) checkAndHandleGameOver() {
	gameOver, winner := eng.CheckWinCondition()
	if gameOver {
		eng.Over = true
		eng.Winner = winner
		log.Printf("[GameFlow:GameOver] winner=%s", winner)
		eng.FireEvent(eng.NewEvent(EventGameOver).SetData("winner", winner))
	}
}

// ============================================================
// Prompt 交互系统
// ============================================================

// SetPrompt 设置待处理的交互请求
func (eng *Engine) SetPrompt(playerID int, promptType string, message string, minCount, maxCount int) {
	options := make([]interface{}, 0)
	p := eng.FindPlayerByID(playerID)
	if p == nil {
		return
	}

	switch promptType {
	case "discard":
		for _, c := range p.HandCards {
			options = append(options, map[string]interface{}{
				"id":     c.ID,
				"name":   c.Name,
				"suit":   c.Suit.String(),
				"number": c.Number,
			})
		}
		sort.Slice(options, func(i, j int) bool {
			a := options[i].(map[string]interface{})
			b := options[j].(map[string]interface{})
			return a["id"].(int) < b["id"].(int)
		})
	case "play_card":
		// 填充可选牌列表 + 可选目标列表
		// 对齐 noname: chooseToUse → game.check() 遍历手牌/目标
		cardOptions := make([]interface{}, 0)
		for _, c := range p.HandCards {
			needsTarget := true
			// 通过 CardExtGetter 接口判断牌是否需要目标
			if getter, ok := eng.CardGetter.(CardExtGetter); ok {
				if info := getter.GetCardExtInfo(c.Name); info != nil && !info.NeedsTarget {
					needsTarget = false
				}
			}
			cardOptions = append(cardOptions, map[string]interface{}{
				"id":           c.ID,
				"name":         c.Name,
				"suit":         c.Suit.String(),
				"number":       c.Number,
				"needs_target": needsTarget,
			})
		}
		sort.Slice(cardOptions, func(i, j int) bool {
			a := cardOptions[i].(map[string]interface{})
			b := cardOptions[j].(map[string]interface{})
			return a["id"].(int) < b["id"].(int)
		})

		targetOptions := make([]interface{}, 0)
		for _, t := range eng.Players {
			if t.ID != playerID && t.Alive {
				targetOptions = append(targetOptions, map[string]interface{}{
					"id":   t.ID,
					"name": t.Name,
					"seat": t.Seat,
				})
			}
		}

		options = append(options, map[string]interface{}{
			"cards":   cardOptions,
			"targets": targetOptions,
		})
	case "choose_target":
	}

	eng.PendingPrompt = &Prompt{
		Type:     promptType,
		PlayerID: playerID,
		Options:  options,
		MinCount: minCount,
		MaxCount: maxCount,
		Message:  message,
	}
}

// ClearPrompt 清除待处理的交互请求
func (eng *Engine) ClearPrompt() {
	eng.PendingPrompt = nil
}

// nextAlivePlayer 获取下一个存活玩家（座位号递增）
func (eng *Engine) nextAlivePlayer(current *Player) *Player {
	nextSeat := (current.Seat + 1) % len(eng.Players)
	for i := 0; i < len(eng.Players); i++ {
		p := eng.PlayerBySeat((nextSeat + i) % len(eng.Players))
		if p != nil && p.IsAlive() {
			return p
		}
	}
	return nil
}

// ============================================================
// 身份分配
// ============================================================

// AssignRoles 分配身份/队伍（按模式）
func (eng *Engine) AssignRoles() {
	switch eng.Mode {
	case "1v1": eng.assign1v1()
	case "2v2": eng.assign2v2()
	default: eng.assignIdentity()
	}
}

func (eng *Engine) assign1v1() {
	for _, p := range eng.Players {
		p.Role = RoleZhuGong
		p.MaxHP = 4; p.HP = 4
	}
	if len(eng.Players) > 1 {
		eng.Players[0].MaxHP = 5; eng.Players[0].HP = 5
	}
	log.Printf("[GameFlow:AssignRole] mode=1v1 players=%d", len(eng.Players))
}

func (eng *Engine) assign2v2() {
	for _, p := range eng.Players {
		if p.Seat%2 == 0 { p.Role = RoleZhongChen } else { p.Role = RoleFanZei }
		p.MaxHP = 4; p.HP = 4
	}
	log.Printf("[GameFlow:AssignRole] mode=2v2 players=%d", len(eng.Players))
}

func (eng *Engine) assignIdentity() {
	n := len(eng.Players)
	if n < 2 { return }
	roles := []Role{RoleZhuGong}
	zhongCount, fanCount, neiCount := 2, 4, 1
	if n < 8 { zhongCount = 1; fanCount = n - 3; neiCount = 1 }
	for i := 0; i < zhongCount; i++ { roles = append(roles, RoleZhongChen) }
	for i := 0; i < fanCount; i++ { roles = append(roles, RoleFanZei) }
	for i := 0; i < neiCount; i++ { roles = append(roles, RoleNeiJian) }
	rand.Shuffle(len(roles), func(i, j int) { roles[i], roles[j] = roles[j], roles[i] })
	for i, p := range eng.Players {
		if i < len(roles) {
			p.Role = roles[i]
			if p.Role == RoleZhuGong { p.MaxHP = 5; p.HP = 5 }
			log.Printf("[GameFlow:AssignRole] player=%s role=%s", p.Name, p.Role.String())
		}
	}
}
