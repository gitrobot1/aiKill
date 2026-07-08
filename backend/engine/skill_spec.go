package engine

import (
	"log"
	"math/rand"
)

// ============================================================
// 数据驱动技能系统 (SkillSpec)
// AI 只需要照着 noname skill.js 的字段填表，不需要写 Go 逻辑代码
//
// 使用方式：
//   spec := SkillSpec{
//       Name: "刚烈", Trigger: EventDamageEnd, Timing: TriggerPhaseBefore,
//       Filter: "source != nil && source != self",
//       Steps: []SkillStep{
//           {Action: "judge"},
//           {Action: "unless", Cond: "judgeSuit == heart", ElseSteps: []SkillStep{
//               {Action: "choose_one", Target: "source", Options: []SkillOption{
//                   {Label: "弃2张牌", Effect: "discard:2"},
//                   {Label: "受到1点伤害", Effect: "damage:1"},
//               }},
//           }},
//       },
//   }
//   eng.RegisterSkillSpec(player, spec)  // 自动注册为 Trigger
// ============================================================

// SkillSpec 技能数据描述（AI 填这个就行）
type SkillSpec struct {
	Name        string         // 技能名
	Description string         // 技能描述
	Trigger     EventType      // 触发事件
	Timing      TriggerPhase   // 触发阶段：Before/Content/After
	Forced      bool           // 锁定技
	Limited     bool           // 限定技
	Priority    int            // 优先级（数字越大越先执行）
	Filter      string         // 条件表达式（见下方表达式语法）
	Steps       []SkillStep    // 执行步骤
}

// SkillStep 技能执行步骤
type SkillStep struct {
	Action   string       `json:"action"`   // 步骤类型
	Cond     string       `json:"cond"`     // 条件
	Target   string       `json:"target"`   // 目标: "self" | "source" | "target" | "all"
	ElseSteps []SkillStep `json:"else_steps,omitempty"` // 否则执行的步骤
	ThenSteps []SkillStep `json:"then_steps,omitempty"` // 条件成立时执行的步骤

	// 数值参数
	Amount int `json:"amount,omitempty"` // 数量参数
}

// SkillOption 选择分支
type SkillOption struct {
	Label  string `json:"label"`
	Effect string `json:"effect"` // "discard:2" | "damage:1" | "draw:1" | "recover:1" | "nothing"
}

// ============================================================
// 技能操作类型常量 — 直接抄 noname 的技能命名
// ============================================================
const (
	ActionJudge     = "judge"      // 判定
	ActionDraw      = "draw"       // 摸牌
	ActionDiscard   = "discard"    // 弃牌
	ActionDamage    = "damage"     // 造成伤害
	ActionRecover   = "recover"    // 回复体力
	ActionGainCard  = "gain_card"  // 获得牌
	ActionCancel    = "cancel"     // 取消事件
	ActionChooseOne = "choose_one" // 多选一
	ActionUnless    = "unless"     // 除非...否则
	ActionIf        = "if"         // 条件分支
	ActionSkipPhase = "skip_phase" // 跳过阶段
)

// RegisterSkillSpec 从数据描述注册技能
func (eng *Engine) RegisterSkillSpec(player *Player, spec *SkillSpec) {
	t := &Trigger{
		Name:     spec.Name,
		Event:    spec.Trigger,
		Phase:    spec.Timing,
		Forced:   spec.Forced,
		Priority: spec.Priority,
		Filter: func(e *GameEvent) bool {
			return evalSimpleExpr(spec.Filter, e, player)
		},
		Execute: func(e *GameEvent) TriggerResult {
			eng.executeSkillSteps(spec.Steps, e, player, spec.Name)
			return TriggerContinue
		},
	}
	eng.RegisterTrigger(t)
}

// executeSkillSteps 执行技能步骤序列（递归）
func (eng *Engine) executeSkillSteps(steps []SkillStep, event *GameEvent, player *Player, skillName string) {
	for i, step := range steps {
		_ = i
		if !execSkillStep(eng, step, event, player, skillName) {
			break
		}
	}
}

// execSkillStep 执行单个步骤
func execSkillStep(eng *Engine, step SkillStep, event *GameEvent, player *Player, skillName string) bool {
	// 先评估条件
	if step.Cond != "" {
		condOk := evalSimpleExpr(step.Cond, event, player)
		if condOk && len(step.ThenSteps) > 0 {
			eng.executeSkillSteps(step.ThenSteps, event, player, skillName)
			return true
		}
		if !condOk && len(step.ElseSteps) > 0 {
			eng.executeSkillSteps(step.ElseSteps, event, player, skillName)
			return true
		}
		if !condOk {
			return true // 条件不满足，跳过此步骤
		}
	}

	target := resolveTarget(step.Target, event, player)
	if target == nil {
		target = player
	}

	switch step.Action {
	case ActionDraw:
		count := step.Amount
		if count == 0 {
			count = 1
		}
		cards := eng.DrawCards(count)
		for _, c := range cards {
			target.AddCard(c)
		}
		log.Printf("[Skill:%s] player=%s draw=%d", skillName, target.Name, count)

	case ActionDiscard:
		count := step.Amount
		if count == 0 {
			count = 1
		}
		for i := 0; i < count && len(target.HandCards) > 0; i++ {
			idx := rand.Intn(len(target.HandCards))
			card := target.RemoveCard(target.HandCards[idx].ID)
			eng.DiscardCard(card)
		}
		log.Printf("[Skill:%s] player=%s discarded=%d", skillName, target.Name, count)

	case ActionDamage:
		amount := step.Amount
		if amount == 0 {
			amount = 1
		}
		eng.ApplyDamage(&Damage{
			From:   player,
			To:     target,
			Amount: amount,
			Type:   DamageNormal,
		})
		log.Printf("[Skill:%s] player=%s damaged target=%s amount=%d", skillName, player.Name, target.Name, amount)

	case ActionRecover:
		eng.RecoverHP(target, 1)
		log.Printf("[Skill:%s] player=%s recovered hp=%d", skillName, target.Name, target.HP)

	case ActionGainCard:
		if len(target.HandCards) > 0 {
			idx := rand.Intn(len(target.HandCards))
			card := target.RemoveCard(target.HandCards[idx].ID)
			player.AddCard(card)
			log.Printf("[Skill:%s] player=%s gained %s from %s", skillName, player.Name, card.Name, target.Name)
		}

	case ActionCancel:
		event.Cancelled = true
		log.Printf("[Skill:%s] event cancelled", skillName)
		return false

	case ActionJudge:
		judgeCard := eng.DrawCard()
		if judgeCard == nil {
			return true
		}
		judgeEvent := eng.NewEvent(EventJudgeStart).
			SetTarget(player).
			SetData("judge_suit", int(judgeCard.Suit)).
			SetData("judge_number", judgeCard.Number).
			SetData("skill_name", skillName)
		eng.PushEvent(judgeEvent)
		eng.DiscardPile = append(eng.DiscardPile, judgeCard)
		// 判定结果已存于 Data["judge_suit"] 中，后续条件可以访问
		log.Printf("[Skill:%s] judged suit=%s number=%d", skillName, judgeCard.Suit.String(), judgeCard.Number)

	case ActionSkipPhase:
		phaseName := ""
		switch step.Target {
		case "play":
			eng.SkipPhase(player.Seat, PhasePlay)
			phaseName = "出牌阶段"
		case "draw":
			eng.SkipPhase(player.Seat, PhaseDraw)
			phaseName = "摸牌阶段"
		case "discard":
			eng.SkipPhase(player.Seat, PhaseDiscard)
			phaseName = "弃牌阶段"
		}
		log.Printf("[Skill:%s] player=%s skip phase=%s", skillName, player.Name, phaseName)

	case ActionChooseOne:
		// 简化：AI 自动选择最优选项
		// 未来集成 WaitForPrompt 支持人类玩家选择
		if len(step.ThenSteps) > 0 {
			eng.executeSkillSteps(step.ThenSteps, event, player, skillName)
		}

	case ActionUnless:
		// 条件在此处被内联为 then/else
		if len(step.ThenSteps) > 0 {
			eng.executeSkillSteps(step.ThenSteps, event, player, skillName)
		}

	case ActionIf:
		return true

	case "set_mark":
		// 设置标记，用于血裔等技能的 passive 效果
		markName := skillName
		player.Marks[markName] = step.Amount
		log.Printf("[Skill-Spec:SetMark] player=%s mark=%s value=%d", player.Name, markName, step.Amount)
	}

	return true
}

// resolveTarget 解析目标字符串
func resolveTarget(targetStr string, event *GameEvent, player *Player) *Player {
	switch targetStr {
	case "self":
		return player
	case "source":
		return event.Source
	case "target":
		if len(event.Targets) > 0 {
			return event.Targets[0]
		}
	case "all":
		return nil // all targets handled separately
	}
	return nil
}

// ============================================================
// 简单条件表达式求值
// 支持: "source!=nil", "source!=self", "card==sha",
//        "card_suit!=heart", "judgeSuit==heart", "hp>0"
// ============================================================
func evalSimpleExpr(expr string, event *GameEvent, player *Player) bool {
	if expr == "" {
		return true
	}

	switch expr {
	case "source!=nil", "source != nil":
		return event.Source != nil
	case "source!=self", "source != self":
		return event.Source != nil && event.Source != player
	case "source==self":
		return event.Source == player
	case "card==sha", "card == sha":
		return event.Card != nil && event.Card.Def.Subtype == SubtypeSha
	case "card==shan", "card == shan":
		return event.Card != nil && event.Card.Def.Subtype == SubtypeShan
	case "hp>0":
		return player.HP > 0
	case "hp<=0":
		return player.HP <= 0
	case "wounded":
		return player.IsWounded()
	case "chained":
		return player.Chained
	case "card_is_red":
		return event.Card != nil && event.Card.IsRed()
	case "card_is_black":
		return event.Card != nil && event.Card.IsBlack()
	case "card_suit!=heart", "card_suit != heart", "judgeSuit != heart":
		suit, _ := getJudgeSuit(event)
		return suit != SuitHeart
	case "card_suit==heart", "card_suit == heart", "judgeSuit == heart":
		suit, _ := getJudgeSuit(event)
		return suit == SuitHeart
	case "card_suit!=club", "card_suit != club", "judgeSuit != club":
		suit, _ := getJudgeSuit(event)
		return suit != SuitClub
	case "card_suit==club", "card_suit == club", "judgeSuit == club":
		suit, _ := getJudgeSuit(event)
		return suit == SuitClub
	case "card_suit==spade", "card_suit == spade", "judgeSuit == spade":
		suit, _ := getJudgeSuit(event)
		return suit == SuitSpade
	case "card_suit==diamond", "card_suit == diamond", "judgeSuit == diamond":
		suit, _ := getJudgeSuit(event)
		return suit == SuitDiamond
	case "judge_2_9":
		_, num := getJudgeSuit(event)
		return num >= 2 && num <= 9
	case "has_hand":
		return len(player.HandCards) > 0
	case "target_has_hand":
		if len(event.Targets) > 0 {
			return len(event.Targets[0].HandCards) > 0
		}
		return false
	case "is_chained":
		if len(event.Targets) > 0 {
			return event.Targets[0].Chained
		}
		return false
	case "phase==jieshu":
		phase, _ := event.Data["phase"].(string)
		return phase == "结束阶段"
	case "phase==discard":
		phase, _ := event.Data["phase"].(string)
		return phase == "弃牌阶段"
	case "phase==draw":
		phase, _ := event.Data["phase"].(string)
		return phase == "摸牌阶段"
	case "phase==play":
		phase, _ := event.Data["phase"].(string)
		return phase == "出牌阶段"
	case "true":
		return true
	default:
		log.Printf("[SkillSpec:Expr] unknown expr=%s", expr)
		return true
	}
}

func getJudgeSuit(event *GameEvent) (CardSuit, int) {
	suit := SuitNone
	num := 0
	if v, ok := event.Data["judge_suit"]; ok {
		if s, ok := v.(int); ok {
			suit = CardSuit(s)
		}
	}
	if v, ok := event.Data["judge_number"]; ok {
		if n, ok := v.(int); ok {
			num = n
		}
	}
	return suit, num
}
