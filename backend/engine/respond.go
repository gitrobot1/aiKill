package engine

import "log"

// ============================================================
// ChooseToRespond — 目标选择是否响应出牌
// 对齐 noname: content.js chooseToRespond L4322-4409
//
// noname 流程:
//   step 0: 检查 event.responded / autochoose
//   step 1: 人类 → game.pause + dialog; AI → ai.basic.chooseCard
//   step 2: 结果判断
//
// 在 Go 中，通过 Event ContentFn + PushEvent 实现相同语义:
//   创建一个 respond 事件，Content 阶段:
//     AI: 自动从手牌选
//     人类: WaitForPrompt
//   事件 OnComplete: 判断结果
// ============================================================

// RespondConfig 响应配置
type RespondConfig struct {
	// 谁在响应
	Target *Player
	// 响应什么牌（"闪"、"杀"）
	RespondCardName string
	// 响应子类型（SubtypeShan / SubtypeSha）
	RespondSubtype CardSubtype
	// 提示文本
	Prompt string
	// 需要多少张（如 shaRequired > 1）
	RequiredCount int
	// 是否跳过响应（directHit）
	SkipRespond bool
	// AI 判断是否应该响应（noname useShan）
	AIShouldRespond func(target *Player) bool
	// 响应成功回调
	OnResponded func(cards []*CardInstance)
	// 响应失败回调（未出牌）
	OnFailed func()
}

// ChooseToRespond 执行目标响应流程
// 返回 true 表示响应成功（出了牌）
func (eng *Engine) ChooseToRespond(config *RespondConfig) bool {
	if config.Target == nil || !config.Target.IsAlive() {
		return false
	}

	// 检查是否有可响应的牌
	hasRespond := false
	for _, c := range config.Target.HandCards {
		if c.Def.Subtype == config.RespondSubtype {
			hasRespond = true
			break
		}
	}
	// 丈八蛇矛: 2张手牌当杀（仅杀响应）
	if !hasRespond && config.RespondSubtype == SubtypeSha && config.Target.Marks["zhangba"] > 0 && len(config.Target.HandCards) >= 2 {
		hasRespond = true
	}

	if config.SkipRespond || !hasRespond {
		if config.OnFailed != nil {
			config.OnFailed()
		}
		return false
	}

	// 如果当前在 session.PlayCard 持锁期间（有 pending prompt 且正在等待），
	// 或者目标本身就是 AI，则用 AI 逻辑自动响应。
	// 否则走人类交互流程。
	if eng.IsAIControlled || eng.PendingPrompt != nil {
		return eng.aiRespond(config)
	}

	// 人类响应：通过 Prompt
	return eng.humanRespondPrompt(config)
}

// aiRespond AI 自动选择是否出牌响应
func (eng *Engine) aiRespond(config *RespondConfig) bool {
	// AI 判断是否应该出牌（noname useShan 逻辑）
	if config.AIShouldRespond != nil && !config.AIShouldRespond(config.Target) {
		if config.OnFailed != nil {
			config.OnFailed()
		}
		return false
	}

	// 出牌
	cards := make([]*CardInstance, 0)
	needed := config.RequiredCount
	if needed <= 0 {
		needed = 1
	}

	for _, c := range config.Target.HandCards {
		if len(cards) >= needed {
			break
		}
		if c.Def.Subtype == config.RespondSubtype {
			config.Target.RemoveCard(c.ID)
			eng.DiscardCard(c)
			cards = append(cards, c)
		}
	}

	// 丈八蛇矛补足
	if len(cards) < needed && config.RespondSubtype == SubtypeSha && config.Target.Marks["zhangba"] > 0 && len(config.Target.HandCards) >= 2 {
		for len(cards) < needed && len(config.Target.HandCards) >= 2 {
			for i := 0; i < 2 && len(cards) < needed; i++ {
				c := config.Target.HandCards[len(config.Target.HandCards)-1]
				config.Target.RemoveCard(c.ID)
				eng.DiscardCard(c)
			}
			cards = append(cards, nil) // 丈八不计入实际牌
		}
	}

	if len(cards) > 0 {
		if config.OnResponded != nil {
			config.OnResponded(cards)
		}
		log.Printf("[Respond:AI] %s responded with %d cards to %s", config.Target.Name, len(cards), config.RespondCardName)
		return true
	}

	if config.OnFailed != nil {
		config.OnFailed()
	}
	return false
}

// humanRespondPrompt 人类玩家通过 Prompt 响应
func (eng *Engine) humanRespondPrompt(config *RespondConfig) bool {
	// 收集可选牌
	options := make([]interface{}, 0)
	for _, c := range config.Target.HandCards {
		if c.Def.Subtype == config.RespondSubtype {
			options = append(options, map[string]interface{}{
				"id":     c.ID,
				"name":   c.Name,
				"suit":   c.Suit.String(),
				"number": c.Number,
			})
		}
	}

	eng.PendingPrompt = &Prompt{
		Type:     "respond",
		PlayerID: config.Target.ID,
		Options:  options,
		MinCount: 0,
		MaxCount: config.RequiredCount,
		Message:  config.Prompt,
	}

	resp := eng.WaitForPrompt()
	eng.ClearPrompt()

	if resp.Cancel || len(resp.CardIDs) == 0 {
		if config.OnFailed != nil {
			config.OnFailed()
		}
		return false
	}

	// 移除响应的牌
	cards := make([]*CardInstance, 0)
	for _, cid := range resp.CardIDs {
		card := config.Target.RemoveCard(cid)
		if card != nil {
			eng.DiscardCard(card)
			cards = append(cards, card)
		}
	}

	if len(cards) > 0 {
		if config.OnResponded != nil {
			config.OnResponded(cards)
		}
		return true
	}

	if config.OnFailed != nil {
		config.OnFailed()
	}
	return false
}
