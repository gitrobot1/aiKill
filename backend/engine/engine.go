package engine

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"sort"
)

// ============================================================
// 游戏引擎主结构体
// 封装所有游戏状态，不依赖任何 UI/网络层
// ============================================================

// CardGetter 卡牌注册表接口（由 card 包实现）
type CardGetter interface {
	Get(name string) *CardDef
}

// CardExtInfo 卡牌扩展信息（用于判断可选性）
type CardExtInfo struct {
	MinTargets    int
	NeedsTarget   bool // 是否需要选目标
}

// CardExtGetter 卡牌扩展信息接口（可选，由 card.Registry 实现）
type CardExtGetter interface {
	GetCardExtInfo(name string) *CardExtInfo
}

// SkillTriggerRegistrar 技能注册接口（由 skill 包实现）
type SkillTriggerRegistrar interface {
	RegisterAllTriggers(eng *Engine, player *Player)
}

// Engine 游戏引擎
type Engine struct {
	// 玩家
	Players []*Player `json:"players"`

	// 游戏进程
	CurrentTurn int       `json:"current_turn"` // 当前玩家索引
	Phase       GamePhase `json:"phase"`         // 当前阶段
	PhaseStep   PhaseStep `json:"phase_step"`    // 阶段子步骤
	RoundNumber int       `json:"round_number"`  // 当前轮数

	// 牌堆
	DrawPile    []*CardInstance `json:"-"` // 摸牌堆
	DiscardPile []*CardInstance `json:"-"` // 弃牌堆

	// 注册表（通过接口引用，避免循环依赖）
	CardGetter  CardGetter              `json:"-"`
	SkillReg    SkillTriggerRegistrar   `json:"-"`

	// 跳过列表：map[playerSeat][]GamePhase
	SkipList map[int][]GamePhase `json:"skip_list"`

	// 事件触发器
	Triggers []*Trigger `json:"-"`

	// 事件栈（用于嵌套事件处理，预分配容量避免 realloc）
	eventStack []*EventFrame `json:"-"`

	// 游戏模式
	Mode string `json:"mode"` // "identity8" | "identity5" | "1v1" | "2v2"

	// 游戏状态
	Started   bool              `json:"started"`
	Over      bool              `json:"over"`
	Winner    string             `json:"winner"`
	GameLog   []GameLogEntry    `json:"game_log"`

	// 出牌阶段标记
	PlayPhaseDone bool `json:"play_phase_done"`

	// 当前待处理的交互请求（前端需要响应）
	PendingPrompt *Prompt `json:"pending_prompt"`

	// 玩家交互响应通道（用于阻塞等待玩家操作）
	promptResponse chan *PromptResponse `json:"-"`

	// 是否由 AI 控制当前玩家（游戏循环中判断）
	IsAIControlled bool `json:"-"`
}

// PromptResponse 玩家对 prompt 的响应
type PromptResponse struct {
	PlayerID int
	Type     string // "play_card", "discard", "respond"
	CardIDs  []int
	TargetID int    // 单个目标
	TargetIDs []int // 多个目标
	SkillName string
	Cancel    bool
}

// RespondToPrompt 响应提示（供外部调用）
func (eng *Engine) RespondToPrompt(resp *PromptResponse) {
	if eng.promptResponse != nil {
		eng.promptResponse <- resp
	}
}

// PendingPromptPlayer 返回当前正在等待响应的玩家 ID（-1 表示无）
func (eng *Engine) PendingPromptPlayer() int {
	if eng.PendingPrompt != nil {
		return eng.PendingPrompt.PlayerID
	}
	return -1
}

// WaitForPrompt 等待玩家响应（阻塞直到收到响应）
func (eng *Engine) WaitForPrompt() *PromptResponse {
	eng.promptResponse = make(chan *PromptResponse, 1)
	resp := <-eng.promptResponse
	eng.promptResponse = nil
	return resp
}

// Prompt 待处理的玩家交互请求
type Prompt struct {
	Type     string        `json:"type"`     // "play_card", "choose_target", "discard", "respond"
	PlayerID int           `json:"player_id"`
	Options  []interface{} `json:"options"`   // 可选操作
	MinCount int           `json:"min_count"` // 最少选择数
	MaxCount int           `json:"max_count"` // 最多选择数
	Message  string        `json:"message"`   // 提示信息
}

// NewEngine 创建游戏引擎
func NewEngine(cardGetter CardGetter, skillReg SkillTriggerRegistrar) *Engine {
	return &Engine{
		Players:       make([]*Player, 0),
		CurrentTurn:   -1,
		Phase:         PhaseNone,
		PhaseStep:     StepBegin,
		RoundNumber:   1,
		DrawPile:      make([]*CardInstance, 0),
		DiscardPile:   make([]*CardInstance, 0),
		CardGetter:    cardGetter,
		SkillReg:      skillReg,
		SkipList:      make(map[int][]GamePhase),
		Triggers:      make([]*Trigger, 0),
		eventStack:    make([]*EventFrame, 0, 8), // 预分配避免 realloc
		GameLog:       make([]GameLogEntry, 0),
	}
}

// AddPlayer 添加玩家
func (eng *Engine) AddPlayer(player *Player) {
	eng.Players = append(eng.Players, player)
	log.Printf("[Engine:AddPlayer] name=%s seat=%d total=%d", player.Name, player.Seat, len(eng.Players))
}

// CurrentPlayer 获取当前玩家
func (eng *Engine) CurrentPlayer() *Player {
	if eng.CurrentTurn < 0 || eng.CurrentTurn >= len(eng.Players) {
		return nil
	}
	return eng.Players[eng.CurrentTurn]
}

// AlivePlayers 获取所有存活玩家
func (eng *Engine) AlivePlayers() []*Player {
	result := make([]*Player, 0)
	for _, p := range eng.Players {
		if p.IsAlive() {
			result = append(result, p)
		}
	}
	return result
}

// FindPlayerByName 根据名称查找玩家
func (eng *Engine) FindPlayerByName(name string) *Player {
	for _, p := range eng.Players {
		if p.Name == name {
			return p
		}
	}
	return nil
}

// FindPlayerByID 根据 ID 查找玩家
func (eng *Engine) FindPlayerByID(id int) *Player {
	for _, p := range eng.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// PlayerBySeat 根据座位号查找玩家
func (eng *Engine) PlayerBySeat(seat int) *Player {
	for _, p := range eng.Players {
		if p.Seat == seat {
			return p
		}
	}
	return nil
}

// BuildDeck 构建标准牌堆
// 严格对齐 noname card/standard.js list (L4162-4273)
func (eng *Engine) BuildDeck() {
	eng.DrawPile = make([]*CardInstance, 0)
	cardID := 1

	// addCard 添加一张牌 [suit, number, name]
	addCard := func(suit CardSuit, number int, name string) {
		cardDef := eng.CardGetter.Get(name)
		if cardDef == nil {
			log.Printf("[Engine:BuildDeck] WARNING: card not found name=%s", name)
			return
		}
		eng.DrawPile = append(eng.DrawPile, &CardInstance{
			ID:     cardID,
			Def:    cardDef,
			Name:   name,
			Type:   cardDef.Type,
			Suit:   suit,
			Number: number,
		})
		cardID++
	}

	// === 杀 (30张) noname L4163-4192 ===
	addCard(SuitSpade, 7, "杀")   // ♠7
	addCard(SuitSpade, 8, "杀")   // ♠8
	addCard(SuitSpade, 8, "杀")   // ♠8
	addCard(SuitSpade, 9, "杀")   // ♠9
	addCard(SuitSpade, 9, "杀")   // ♠9
	addCard(SuitSpade, 10, "杀")  // ♠10
	addCard(SuitSpade, 10, "杀")  // ♠10
	addCard(SuitClub, 2, "杀")    // ♣2
	addCard(SuitClub, 3, "杀")    // ♣3
	addCard(SuitClub, 4, "杀")    // ♣4
	addCard(SuitClub, 5, "杀")    // ♣5
	addCard(SuitClub, 6, "杀")    // ♣6
	addCard(SuitClub, 7, "杀")    // ♣7
	addCard(SuitClub, 8, "杀")    // ♣8
	addCard(SuitClub, 8, "杀")    // ♣8
	addCard(SuitClub, 9, "杀")    // ♣9
	addCard(SuitClub, 9, "杀")    // ♣9
	addCard(SuitClub, 10, "杀")   // ♣10
	addCard(SuitClub, 10, "杀")   // ♣10
	addCard(SuitClub, 11, "杀")   // ♣J
	addCard(SuitClub, 11, "杀")   // ♣J
	addCard(SuitHeart, 10, "杀")  // ♥10
	addCard(SuitHeart, 10, "杀")  // ♥10
	addCard(SuitHeart, 11, "杀")  // ♥J
	addCard(SuitDiamond, 6, "杀") // ♦6
	addCard(SuitDiamond, 7, "杀") // ♦7
	addCard(SuitDiamond, 8, "杀") // ♦8
	addCard(SuitDiamond, 9, "杀") // ♦9
	addCard(SuitDiamond, 10, "杀")// ♦10
	addCard(SuitDiamond, 13, "杀")// ♦K

	// === 闪 (15张) noname L4193-4207 ===
	addCard(SuitHeart, 2, "闪")    // ♥2
	addCard(SuitHeart, 2, "闪")    // ♥2
	addCard(SuitHeart, 13, "闪")   // ♥K
	addCard(SuitDiamond, 2, "闪")  // ♦2
	addCard(SuitDiamond, 2, "闪")  // ♦2
	addCard(SuitDiamond, 3, "闪")  // ♦3
	addCard(SuitDiamond, 4, "闪")  // ♦4
	addCard(SuitDiamond, 5, "闪")  // ♦5
	addCard(SuitDiamond, 6, "闪")  // ♦6
	addCard(SuitDiamond, 7, "闪")  // ♦7
	addCard(SuitDiamond, 8, "闪")  // ♦8
	addCard(SuitDiamond, 9, "闪")  // ♦9
	addCard(SuitDiamond, 10, "闪") // ♦10
	addCard(SuitDiamond, 11, "闪") // ♦J
	addCard(SuitDiamond, 11, "闪") // ♦J

	// === 桃 (8张) noname L4208-4215 ===
	addCard(SuitHeart, 3, "桃")    // ♥3
	addCard(SuitHeart, 4, "桃")    // ♥4
	addCard(SuitHeart, 6, "桃")    // ♥6
	addCard(SuitHeart, 7, "桃")    // ♥7
	addCard(SuitHeart, 8, "桃")    // ♥8
	addCard(SuitHeart, 9, "桃")    // ♥9
	addCard(SuitHeart, 12, "桃")   // ♥Q
	addCard(SuitDiamond, 12, "桃") // ♦Q

	// === 酒 (3张) — noname standard.js 中无酒，在 extra.js 中，但 noname standard 牌堆 list 中也无酒 ===
	// noname 标准牌堆无酒，酒在军争扩展(extra.js)。aiKill 保留3张酒以支持基本玩法。
	addCard(SuitSpade, 3, "酒")
	addCard(SuitHeart, 9, "酒")
	addCard(SuitClub, 3, "酒")

	// === 防具 (3张) noname L4217-4218, L4270 ===
	addCard(SuitSpade, 2, "八卦阵")  // ♠2
	addCard(SuitClub, 2, "八卦阵")   // ♣2
	addCard(SuitClub, 2, "仁王盾")   // ♣2

	// === +1马 (4张) noname L4219-4222 ===
	addCard(SuitSpade, 5, "绝影")      // ♠5
	addCard(SuitClub, 5, "的卢")       // ♣5
	addCard(SuitHeart, 13, "爪黄飞电")  // ♥K
	addCard(SuitDiamond, 13, "骅骝")   // ♦K

	// === -1马 (3张) noname L4223-4224 + 赤兔 ♥5 ===
	addCard(SuitHeart, 5, "赤兔")   // ♥5
	addCard(SuitSpade, 13, "大宛")  // ♠K
	addCard(SuitDiamond, 13, "紫骍") // ♦K

	// === 武器 (10张) noname L4225-4233 ===
	addCard(SuitClub, 1, "诸葛连弩")    // ♣A
	addCard(SuitDiamond, 1, "诸葛连弩") // ♦A
	addCard(SuitSpade, 2, "雌雄双股剑") // ♠2
	addCard(SuitSpade, 6, "青釭剑")     // ♠6
	addCard(SuitSpade, 5, "青龙偃月刀") // ♠5
	addCard(SuitSpade, 12, "丈八蛇矛")  // ♠Q
	addCard(SuitDiamond, 5, "贯石斧")   // ♦5
	addCard(SuitDiamond, 12, "方天画戟") // ♦Q
	addCard(SuitHeart, 5, "麒麟弓")     // ♥5
	addCard(SuitSpade, 2, "寒冰剑")     // ♠2

	// === 锦囊牌 (34张) noname L4235-4273 ===

	// 五谷丰登 2张 L4235-4236
	addCard(SuitHeart, 3, "五谷丰登")
	addCard(SuitHeart, 4, "五谷丰登")

	// 桃园结义 1张 L4237
	addCard(SuitHeart, 1, "桃园结义")

	// 南蛮入侵 3张 L4238-4240
	addCard(SuitSpade, 7, "南蛮入侵")
	addCard(SuitSpade, 13, "南蛮入侵")
	addCard(SuitClub, 7, "南蛮入侵")

	// 万箭齐发 1张 L4241
	addCard(SuitHeart, 1, "万箭齐发")

	// 决斗 3张 L4242-4244
	addCard(SuitSpade, 1, "决斗")
	addCard(SuitClub, 1, "决斗")
	addCard(SuitDiamond, 1, "决斗")

	// 无中生有 4张 L4245-4248
	addCard(SuitHeart, 7, "无中生有")
	addCard(SuitHeart, 8, "无中生有")
	addCard(SuitHeart, 9, "无中生有")
	addCard(SuitHeart, 11, "无中生有")

	// 顺手牵羊 5张 L4249-4253
	addCard(SuitSpade, 3, "顺手牵羊")
	addCard(SuitSpade, 4, "顺手牵羊")
	addCard(SuitSpade, 11, "顺手牵羊")
	addCard(SuitDiamond, 3, "顺手牵羊")
	addCard(SuitDiamond, 4, "顺手牵羊")

	// 过河拆桥 6张 L4254-4259
	addCard(SuitSpade, 3, "过河拆桥")
	addCard(SuitSpade, 4, "过河拆桥")
	addCard(SuitSpade, 12, "过河拆桥")
	addCard(SuitClub, 3, "过河拆桥")
	addCard(SuitClub, 4, "过河拆桥")
	addCard(SuitHeart, 12, "过河拆桥")

	// 借刀杀人 2张 L4260-4261
	addCard(SuitClub, 12, "借刀杀人")
	addCard(SuitClub, 13, "借刀杀人")

	// 无懈可击 3张 L4262-4264 (+ ♦12 L4272)
	addCard(SuitSpade, 11, "无懈可击")
	addCard(SuitClub, 12, "无懈可击")
	addCard(SuitClub, 13, "无懈可击")
	addCard(SuitDiamond, 12, "无懈可击")

	// 乐不思蜀 3张 L4265-4267
	addCard(SuitSpade, 6, "乐不思蜀")
	addCard(SuitClub, 6, "乐不思蜀")
	addCard(SuitHeart, 6, "乐不思蜀")

	// 兵粮寸断 2张 — noname extra.js L1193-1194
	addCard(SuitSpade, 10, "兵粮寸断")
	addCard(SuitClub, 4, "兵粮寸断")

	// 闪电 2张 L4268, L4271
	addCard(SuitSpade, 1, "闪电")
	addCard(SuitHeart, 12, "闪电")

	// 铁索连环 6张 — noname extra.js L1184-1189
	addCard(SuitSpade, 11, "铁索连环")
	addCard(SuitSpade, 12, "铁索连环")
	addCard(SuitClub, 10, "铁索连环")
	addCard(SuitClub, 11, "铁索连环")
	addCard(SuitClub, 12, "铁索连环")
	addCard(SuitClub, 13, "铁索连环")

	log.Printf("[Engine:BuildDeck] total_cards=%d", len(eng.DrawPile))
}

// ShuffleDeck 洗牌
func (eng *Engine) ShuffleDeck() {
	rand.Shuffle(len(eng.DrawPile), func(i, j int) {
		eng.DrawPile[i], eng.DrawPile[j] = eng.DrawPile[j], eng.DrawPile[i]
	})
	log.Printf("[Engine:ShuffleDeck] shuffled")
}

// DrawCard 从牌堆摸一张牌
func (eng *Engine) DrawCard() *CardInstance {
	if len(eng.DrawPile) == 0 {
		// 洗入弃牌堆
		if len(eng.DiscardPile) == 0 {
			log.Printf("[Engine:DrawCard] both piles empty, no cards to draw")
			return nil
		}
		log.Printf("[Engine:DrawCard] reshuffling discard pile size=%d", len(eng.DiscardPile))
		eng.DrawPile = append(eng.DrawPile, eng.DiscardPile...)
		eng.DiscardPile = nil
		eng.ShuffleDeck()
	}

	card := eng.DrawPile[len(eng.DrawPile)-1]
	eng.DrawPile = eng.DrawPile[:len(eng.DrawPile)-1]
	return card
}

// DrawCards 摸多张牌
func (eng *Engine) DrawCards(count int) []*CardInstance {
	cards := make([]*CardInstance, 0, count)
	for i := 0; i < count; i++ {
		c := eng.DrawCard()
		if c == nil {
			break
		}
		cards = append(cards, c)
	}
	return cards
}

// DiscardCard 弃牌（放入弃牌堆）
func (eng *Engine) DiscardCard(card *CardInstance) {
	eng.DiscardPile = append(eng.DiscardPile, card)
}

// MoveToDiscardPile 将牌移入弃牌堆（多张）
func (eng *Engine) MoveToDiscardPile(cards []*CardInstance) {
	eng.DiscardPile = append(eng.DiscardPile, cards...)
}

// CheckWinCondition 检查胜利条件（按模式）
func (eng *Engine) CheckWinCondition() (gameOver bool, winner string) {
	switch eng.Mode {
	case "1v1":
		return eng.checkWin1v1()
	case "2v2":
		return eng.checkWin2v2()
	default:
		return eng.checkWinIdentity()
	}
}

func (eng *Engine) checkWin1v1() (bool, string) {
	alive := 0
	for _, p := range eng.Players {
		if p.IsAlive() { alive++ }
	}
	if alive <= 0 { return true, "无人生还" }
	if alive == 1 {
		for _, p := range eng.Players {
			if p.IsAlive() { return true, p.Name }
		}
	}
	return false, ""
}

func (eng *Engine) checkWin2v2() (bool, string) {
	teamA := 0
	teamB := 0
	for _, p := range eng.Players {
		if !p.IsAlive() { continue }
		if p.Seat%2 == 0 { teamA++ } else { teamB++ }
	}
	if teamA == 0 { return true, "B队" }
	if teamB == 0 { return true, "A队" }
	return false, ""
}

func (eng *Engine) checkWinIdentity() (bool, string) {
	fanzeiAlive := 0
	zhongchenAlive := 0
	neijianAlive := 0
	zhugongAlive := false

	for _, p := range eng.Players {
		if !p.IsAlive() { continue }
		switch p.Role {
		case RoleZhuGong: zhugongAlive = true
		case RoleZhongChen: zhongchenAlive++
		case RoleFanZei: fanzeiAlive++
		case RoleNeiJian: neijianAlive++
		}
	}
	if !zhugongAlive {
		if fanzeiAlive == 0 && zhongchenAlive == 0 && neijianAlive > 0 { return true, "内奸" }
		return true, "反贼"
	}
	if fanzeiAlive == 0 && neijianAlive == 0 { return true, "主公/忠臣" }
	return false, ""
}

// ToStateSnapshot 获取当前游戏状态快照（发送给前端）
func (eng *Engine) ToStateSnapshot() GameStateSnapshot {
	snapshot := GameStateSnapshot{
		Players:     make([]PlayerSnapshot, 0, len(eng.Players)),
		Phase:       eng.Phase.String(),
		PhaseStep:   int(eng.PhaseStep),
		RoundNumber: eng.RoundNumber,
		TurnSeat:    -1,
		DrawCount:   len(eng.DrawPile),
		DiscardCount: len(eng.DiscardPile),
		Over:        eng.Over,
		Winner:      eng.Winner,
	}

	if cp := eng.CurrentPlayer(); cp != nil {
		snapshot.TurnSeat = cp.Seat
	}

	for _, p := range eng.Players {
		ps := PlayerSnapshot{
			ID:         p.ID,
			Name:       p.Name,
			Seat:       p.Seat,
			HP:         p.HP,
			MaxHP:      p.MaxHP,
			Alive:      p.Alive,
			HandCount:  len(p.HandCards),
			Chained:    p.Chained,
			TurnedOver: p.TurnedOver,
		}

		// 装备信息
		if p.EquipWeapon != nil {
			ps.EquipWeapon = p.EquipWeapon.Name
		}
		if p.EquipArmor != nil {
			ps.EquipArmor = p.EquipArmor.Name
		}
		if p.EquipPlusHorse != nil {
			ps.EquipPlusHorse = p.EquipPlusHorse.Name
		}
		if p.EquipMinusHorse != nil {
			ps.EquipMinusHorse = p.EquipMinusHorse.Name
		}
		if p.EquipTreasure != nil {
			ps.EquipTreasure = p.EquipTreasure.Name
		}

		// 判定区
		ps.JudgeCards = make([]string, 0)
		for _, c := range p.JudgeArea {
			ps.JudgeCards = append(ps.JudgeCards, c.Name)
		}

		// 手牌详情（只发给自己的客户端）
		// 由 network 层决定是否发送

		snapshot.Players = append(snapshot.Players, ps)
	}

	// 日志
	snapshot.GameLog = make([]string, 0)
	for _, entry := range eng.GameLog {
		snapshot.GameLog = append(snapshot.GameLog, fmt.Sprintf(entry.Format, entry.Args...))
	}

	return snapshot
}

// GetPlayerHandCards 获取指定玩家的手牌详情
func (eng *Engine) GetPlayerHandCards(playerID int) []CardInstanceInfo {
	p := eng.FindPlayerByID(playerID)
	if p == nil {
		return nil
	}
	result := make([]CardInstanceInfo, 0, len(p.HandCards))
	for _, c := range p.HandCards {
		result = append(result, CardInstanceInfo{
			ID:     c.ID,
			Name:   c.Name,
			Suit:   c.Suit.String(),
			Number: c.Number,
			Type:   int(c.Type),
		})
	}
	// 按 ID 排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

// ============================================================
// 状态快照类型（发送给前端的 JSON 结构）
// ============================================================

// GameStateSnapshot 游戏状态快照
type GameStateSnapshot struct {
	Players      []PlayerSnapshot `json:"players"`
	Phase        string           `json:"phase"`
	PhaseStep    int              `json:"phase_step"`
	RoundNumber  int              `json:"round_number"`
	TurnSeat     int              `json:"turn_seat"`
	DrawCount    int              `json:"draw_count"`
	DiscardCount int              `json:"discard_count"`
	Over         bool             `json:"over"`
	Winner       string           `json:"winner"`
	GameLog      []string         `json:"game_log"`
}

// PlayerSnapshot 玩家状态快照
type PlayerSnapshot struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Seat       int      `json:"seat"`
	HP         int      `json:"hp"`
	MaxHP      int      `json:"max_hp"`
	Alive      bool     `json:"alive"`
	HandCount  int      `json:"hand_count"`
	Chained    bool     `json:"chained"`
	TurnedOver bool     `json:"turned_over"`

	EquipWeapon    string   `json:"equip_weapon"`
	EquipArmor     string   `json:"equip_armor"`
	EquipPlusHorse  string   `json:"equip_plus_horse"`
	EquipMinusHorse string   `json:"equip_minus_horse"`
	EquipTreasure  string   `json:"equip_treasure"`

	JudgeCards []string `json:"judge_cards"`
}

// CardInstanceInfo 卡牌实例信息（前端展示用）
type CardInstanceInfo struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Suit   string `json:"suit"`
	Number int    `json:"number"`
	Type   int    `json:"type"`
}

// ============================================================
// 网络 IO 基础类型（避免循环依赖）
// ============================================================

// ServerMessage 服务端发往客户端的消息
type ServerMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data,omitempty"`
}

// PlayerConn 玩家 WebSocket 连接接口
type PlayerConn struct {
	PlayerID int
	RoomID   string
	Conn     interface{} // 实际是 *gorilla/websocket.Conn
	Send     chan []byte
}

// SendMsg 向客户端发送消息
func (pc *PlayerConn) SendMsg(msg ServerMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case pc.Send <- data:
	default:
	}
}

// SendStateSync 发送状态同步
func (pc *PlayerConn) SendStateSync(state interface{}) {
	pc.SendMsg(ServerMessage{Type: "state_sync", Data: state})
}

// SendPrompt 发送交互提示
func (pc *PlayerConn) SendPrompt(prompt interface{}) {
	pc.SendMsg(ServerMessage{Type: "prompt", Data: prompt})
}

// SendEvent 发送游戏事件
func (pc *PlayerConn) SendEvent(event interface{}) {
	pc.SendMsg(ServerMessage{Type: "event", Data: event})
}

// SendError 发送错误消息
func (pc *PlayerConn) SendError(message string) {
	pc.SendMsg(ServerMessage{
		Type: "error",
		Data: map[string]string{"message": message},
	})
}

// IsAlive 判断是否存活（用于 JSON 序列化）
func (p *Player) IsAliveForJSON() bool {
	return p.Alive
}
