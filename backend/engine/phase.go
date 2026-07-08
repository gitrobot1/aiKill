package engine

// ============================================================
// 游戏阶段定义
// 参考 noname library/element/content.js phaseLoop
// ============================================================

// GamePhase 游戏阶段
type GamePhase int

const (
	PhaseNone       GamePhase = iota
	PhasePrepare              // 准备阶段
	PhaseJudge                // 判定阶段
	PhaseDraw                 // 摸牌阶段
	PhasePlay                 // 出牌阶段
	PhaseDiscard              // 弃牌阶段
	PhaseEnd                  // 结束阶段
)

func (p GamePhase) String() string {
	switch p {
	case PhasePrepare:
		return "准备阶段"
	case PhaseJudge:
		return "判定阶段"
	case PhaseDraw:
		return "摸牌阶段"
	case PhasePlay:
		return "出牌阶段"
	case PhaseDiscard:
		return "弃牌阶段"
	case PhaseEnd:
		return "结束阶段"
	default:
		return "无阶段"
	}
}

// PhaseStep 阶段子步骤（参考 noname 的 Begin/Content/End 模式）
type PhaseStep int

const (
	StepBegin   PhaseStep = iota // 阶段开始时
	StepProcess                  // 阶段进行中
	StepEnd                      // 阶段结束时
)

// phaseOrder 阶段顺序
var phaseOrder = []GamePhase{
	PhasePrepare,
	PhaseJudge,
	PhaseDraw,
	PhasePlay,
	PhaseDiscard,
	PhaseEnd,
}

// NextPhase 获取下一个阶段
func NextPhase(current GamePhase) GamePhase {
	for i, p := range phaseOrder {
		if p == current && i+1 < len(phaseOrder) {
			return phaseOrder[i+1]
		}
	}
	return PhaseNone
}

// AllPhases 返回所有阶段列表
func AllPhases() []GamePhase {
	return phaseOrder
}

// ============================================================
// 事件类型定义
// 参考 noname GameEvent 生命周期
// ============================================================

// EventType 游戏事件类型
type EventType string

const (
	// === 阶段事件 ===
	EventPhaseBegin  EventType = "phaseBegin"  // 阶段开始时（对应 noname phaseZhunbei/phaseJudge 等）
	EventPhaseEnd    EventType = "phaseEnd"    // 阶段结束时（对应 noname phaseZhunbeiEnd 等）
	EventPhaseChange EventType = "phaseChange" // 阶段切换时（对应 noname phaseChange）

	// === 出牌阶段子事件 (noname phaseUse) ===
	EventPhaseUseBefore EventType = "phaseUseBefore" // 出牌阶段开始前 (noname step 1)
	EventPhaseUseBegin  EventType = "phaseUseBegin"  // 出牌阶段开始后 (noname step 2)
	EventPhaseUseEnd    EventType = "phaseUseEnd"    // 出牌阶段结束 (noname step 5)
	EventPhaseUseAfter  EventType = "phaseUseAfter"  // 出牌阶段结束后 (noname step 6)

	// === 回合事件（对齐 noname phase() 各步骤） ===
	EventRoundStart       EventType = "roundStart"       // 新一轮开始
	EventTurnBefore       EventType = "turnBefore"       // step 0: 回合开始前
	EventTurnBeforeStart  EventType = "turnBeforeStart"  // step 2: 回合开始后②
	EventTurnBeforeEnd    EventType = "turnBeforeEnd"    // step 3: 回合开始后④
	EventTurnBeginStart   EventType = "turnBeginStart"   // step 6: 回合开始后⑦
	EventTurnBegin        EventType = "turnBegin"        // step 7: 回合开始后⑨
	EventTurnEnd          EventType = "turnEnd"          // step 11: 回合结束
	EventTurnAfter        EventType = "turnAfter"        // step 12: 回合结束后
	EventPhaseOver        EventType = "phaseOver"        // 玩家回合间切换

	// === 卡牌事件 (noname useCard step 0-12) ===
	EventUseCard0          EventType = "useCard0"          // 卡牌使用时 (noname L7237)
	EventUseCard1          EventType = "useCard1"          // 卡牌使用后① (noname L7307)
	EventUseCard2          EventType = "useCard2"          // 卡牌使用后② (noname L7311)
	EventUseCard           EventType = "useCard"           // 卡牌使用完毕 (noname L7313)
	EventUseCardToPlayer   EventType = "useCardToPlayer"   // 卡牌对单个目标生效前 (noname step 6)
	EventUseCardToTarget   EventType = "useCardToTarget"   // 卡牌指定目标后 (noname step 7)
	EventUseCardToBefore   EventType = "useCardToBefore"   // 卡牌对目标生效前拦截 (藤甲 noname L873)
	EventUseCardToPlayered EventType = "useCardToPlayered" // 卡牌对目标生效后 (noname step 9)
	EventUseCardToTargeted EventType = "useCardToTargeted" // 卡牌目标结算完毕 (noname step 10)
	EventUseCardEnd        EventType = "useCardEnd"        // 卡牌使用完全结束
	EventRespondCard       EventType = "respondCard"       // 响应牌（出闪、出无懈可击等）

	// === 无懈可击事件 (noname eventNeutralized) ===
	EventNeutralized EventType = "eventNeutralized" // 事件被中和（无懈可击抵消）

	// === 伤害事件 (noname damageBegin1-4 + damageBefore + damageEnd) ===
	EventDamageBegin1  EventType = "damageBegin1"  // 伤害开始① (古锭刀)
	EventDamageBegin2  EventType = "damageBegin2"  // 伤害开始② (寒冰剑)
	EventDamageBegin3  EventType = "damageBegin3"  // 伤害开始③ (藤甲火伤+1)
	EventDamageBegin4  EventType = "damageBegin4"  // 伤害开始④ (白银狮子)
	EventDamageBefore  EventType = "damageBefore"  // 伤害前
	EventDamage        EventType = "damage"        // 伤害
	EventDamageEnd     EventType = "damageEnd"     // 伤害后

	// === 回复事件 ===
	EventRecover        EventType = "recover"         // 回复体力

	// === 死亡/濒死事件 ===
	EventDying          EventType = "dying"           // 进入濒死状态
	EventAskForPeach    EventType = "askForPeach"     // 濒死求桃
	EventDeath          EventType = "death"           // 角色死亡

	// === 判定事件 ===
	EventJudgeStart     EventType = "judgeStart"     // 判定开始
	EventJudgeFixing    EventType = "judgeFixing"    // 判定修正后 (noname judgeFixing L9561)
	EventJudgeResult    EventType = "judgeResult"    // 判定结束

	// === 摸牌阶段事件 ===
	EventDrawCard       EventType = "drawCard"        // 摸牌
	EventDrawBegin1     EventType = "phaseDrawBegin1" // 摸牌阶段开始前① (noname phaseDraw step 0)
	EventDrawBegin2     EventType = "phaseDrawBegin2" // 摸牌阶段开始前② (noname phaseDraw step 1)

	// === 弃牌阶段事件 ===
	EventPhaseDiscard   EventType = "phaseDiscard"    // 弃牌阶段开始 (noname L4029)
	EventDiscardCard    EventType = "discardCard"     // 弃牌

	// === 装备事件 ===
	EventEquipCard      EventType = "equipCard"       // 装备牌

	// === 铁索事件 ===
	EventChainDamage    EventType = "chainDamage"     // 铁索传导伤害

	// === 游戏事件 ===
	EventGameOver       EventType = "gameOver"        // 游戏结束
	EventChooseGeneral  EventType = "chooseGeneral"   // 选将
)
