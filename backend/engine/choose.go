package engine

import "log"

// ============================================================
// 通用选择器 — 对齐 noname 的 chooseToDiscard / chooseToGain / chooseControl
//
// noname 中这些选择器都是通过事件栈 + game.pause/game.resume 实现的。
// Go 中通过 Prompt + WaitForPrompt 实现相同语义。
// ============================================================

// ChooseToDiscard 选择弃牌
// 对齐 noname: player.chooseToDiscard(num, forced) → content.js L6433
// AI: 按价值排序弃最无用的
// 人类: WaitForPrompt
func (eng *Engine) ChooseToDiscard(target *Player, count int, prompt string) []*CardInstance {
	if count <= 0 || len(target.HandCards) == 0 {
		return nil
	}

	// AI 或持锁期间自动选择
	if eng.IsAIControlled || eng.PendingPrompt != nil {
		return eng.aiChooseToDiscard(target, count)
	}

	// 人类通过 Prompt
	options := make([]interface{}, 0)
	for _, c := range target.HandCards {
		options = append(options, map[string]interface{}{
			"id":     c.ID,
			"name":   c.Name,
			"suit":   c.Suit.String(),
			"number": c.Number,
		})
	}

	eng.PendingPrompt = &Prompt{
		Type:     "discard",
		PlayerID: target.ID,
		Options:  options,
		MinCount: count,
		MaxCount: count,
		Message:  prompt,
	}

	resp := eng.WaitForPrompt()
	eng.ClearPrompt()

	if resp.Cancel || len(resp.CardIDs) == 0 {
		// 强制弃牌时，随机弃
		return eng.aiChooseToDiscard(target, count)
	}

	cards := make([]*CardInstance, 0)
	for _, cid := range resp.CardIDs {
		card := target.RemoveCard(cid)
		if card != nil {
			eng.DiscardCard(card)
			cards = append(cards, card)
		}
	}
	return cards
}

// aiChooseToDiscard AI 自动弃牌：按价值排序，弃最无用的
func (eng *Engine) aiChooseToDiscard(target *Player, count int) []*CardInstance {
	cards := make([]*CardInstance, 0)
	for i := 0; i < count && len(target.HandCards) > 0; i++ {
		// 简单策略：弃最后一张（优先级最低的）
		idx := len(target.HandCards) - 1
		card := target.RemoveCard(target.HandCards[idx].ID)
		eng.DiscardCard(card)
		cards = append(cards, card)
	}
	log.Printf("[ChooseToDiscard:AI] %s discarded %d cards", target.Name, len(cards))
	return cards
}

// ChooseControl 二选一控制选择
// 对齐 noname: player.chooseControl("手牌区", "装备区")
// 返回选择的选项索引（0 或 1）
func (eng *Engine) ChooseControl(target *Player, option1, option2 string, prompt string) int {
	if eng.IsAIControlled || eng.PendingPrompt != nil {
		// AI 或持锁期间：选第一个（手牌区）
		return 0
	}

	options := []interface{}{
		map[string]string{"label": option1},
		map[string]string{"label": option2},
	}

	eng.PendingPrompt = &Prompt{
		Type:     "choose_control",
		PlayerID: target.ID,
		Options:  options,
		MinCount: 1,
		MaxCount: 1,
		Message:  prompt,
	}

	resp := eng.WaitForPrompt()
	eng.ClearPrompt()

	if resp.Cancel || len(resp.CardIDs) == 0 {
		return 0 // 默认选第一个
	}
	return resp.CardIDs[0] // cardIDs 作为选项索引复用
}

// ChooseToGain 从目标获得一张牌
// 对齐 noname: player.gainPlayerCard(pos, target, true) → content.js L5385
// AI: 按价值选最优的（手牌 > 装备 > 判定区）
// 人类: WaitForPrompt
func (eng *Engine) ChooseToGain(gainer *Player, target *Player, pos string) *CardInstance {
	if target == nil || !target.IsAlive() {
		return nil
	}

	// AI 或持锁期间自动选择
	if eng.IsAIControlled || eng.PendingPrompt != nil {
		return eng.aiChooseToGain(gainer, target, pos)
	}

	// 收集可选牌
	options := make([]interface{}, 0)
	if pos == "h" || pos == "he" || pos == "hej" {
		for _, c := range target.HandCards {
			options = append(options, map[string]interface{}{
				"id": c.ID, "name": c.Name, "suit": c.Suit.String(), "number": c.Number, "pos": "h",
			})
		}
	}
	if pos == "e" || pos == "he" || pos == "hej" {
		if target.EquipWeapon != nil {
			options = append(options, map[string]interface{}{"id": target.EquipWeapon.ID, "name": target.EquipWeapon.Name, "suit": target.EquipWeapon.Suit.String(), "number": target.EquipWeapon.Number, "pos": "e"})
		}
		if target.EquipArmor != nil {
			options = append(options, map[string]interface{}{"id": target.EquipArmor.ID, "name": target.EquipArmor.Name, "suit": target.EquipArmor.Suit.String(), "number": target.EquipArmor.Number, "pos": "e"})
		}
		if target.EquipPlusHorse != nil {
			options = append(options, map[string]interface{}{"id": target.EquipPlusHorse.ID, "name": target.EquipPlusHorse.Name, "suit": target.EquipPlusHorse.Suit.String(), "number": target.EquipPlusHorse.Number, "pos": "e"})
		}
		if target.EquipMinusHorse != nil {
			options = append(options, map[string]interface{}{"id": target.EquipMinusHorse.ID, "name": target.EquipMinusHorse.Name, "suit": target.EquipMinusHorse.Suit.String(), "number": target.EquipMinusHorse.Number, "pos": "e"})
		}
	}

	if len(options) == 0 {
		return nil
	}

	eng.PendingPrompt = &Prompt{
		Type:     "gain",
		PlayerID: gainer.ID,
		Options:  options,
		MinCount: 1,
		MaxCount: 1,
		Message:  "选择从" + target.Name + "获得一张牌",
	}

	resp := eng.WaitForPrompt()
	eng.ClearPrompt()

	if resp.Cancel || len(resp.CardIDs) == 0 {
		return eng.aiChooseToGain(gainer, target, pos)
	}

	cardID := resp.CardIDs[0]
	return eng.gainCardFromTarget(gainer, target, cardID)
}

// aiChooseToGain AI 选择获得牌：优先手牌，其次装备
func (eng *Engine) aiChooseToGain(gainer *Player, target *Player, pos string) *CardInstance {
	// 优先手牌
	if (pos == "h" || pos == "he" || pos == "hej") && len(target.HandCards) > 0 {
		idx := len(target.HandCards) - 1
		card := target.RemoveCard(target.HandCards[idx].ID)
		gainer.AddCard(card)
		log.Printf("[ChooseToGain:AI] %s gained %s from %s's hand", gainer.Name, card.Name, target.Name)
		return card
	}
	// 其次装备
	if (pos == "e" || pos == "he" || pos == "hej") {
		if target.EquipWeapon != nil {
			card := target.EquipWeapon
			target.EquipWeapon = nil
			gainer.AddCard(card)
			return card
		}
		if target.EquipArmor != nil {
			card := target.EquipArmor
			target.EquipArmor = nil
			gainer.AddCard(card)
			return card
		}
		if target.EquipMinusHorse != nil {
			card := target.EquipMinusHorse
			target.EquipMinusHorse = nil
			gainer.AddCard(card)
			return card
		}
		if target.EquipPlusHorse != nil {
			card := target.EquipPlusHorse
			target.EquipPlusHorse = nil
			gainer.AddCard(card)
			return card
		}
	}
	return nil
}

// ChooseButton 从多张亮出的牌中选择一张
// 对齐 noname: target.chooseButton(true) → content.js
// AI: 按价值选
// 人类: WaitForPrompt
func (eng *Engine) ChooseButton(player *Player, cards []*CardInstance, prompt string) *CardInstance {
	if len(cards) == 0 {
		return nil
	}

	// AI 或 非人类玩家：自动选择
	// 注意：此函数在 session.PlayCard 持锁时被调用，不能 WaitForPrompt（会死锁）
	if eng.IsAIControlled || player.ID != eng.PendingPromptPlayer() {
		return eng.aiChooseButton(player, cards)
	}

	// 只有当前正在等待的人类玩家才走交互流程
	options := make([]interface{}, 0)
	for _, c := range cards {
		options = append(options, map[string]interface{}{
			"id": c.ID, "name": c.Name, "suit": c.Suit.String(), "number": c.Number,
		})
	}

	eng.PendingPrompt = &Prompt{
		Type:     "choose_button",
		PlayerID: player.ID,
		Options:  options,
		MinCount: 1,
		MaxCount: 1,
		Message:  prompt,
	}

	resp := eng.WaitForPrompt()
	eng.ClearPrompt()

	if resp.Cancel || len(resp.CardIDs) == 0 {
		return eng.aiChooseButton(player, cards)
	}

	for _, c := range cards {
		if c.ID == resp.CardIDs[0] {
			return c
		}
	}
	return eng.aiChooseButton(player, cards)
}

// aiChooseButton AI 选牌：优先桃/无中/顺手/过河/装备
func (eng *Engine) aiChooseButton(player *Player, cards []*CardInstance) *CardInstance {
	if len(cards) == 0 {
		return nil
	}
	// 简单策略：选第一张（后续可优化按价值排序）
	return cards[0]
}

// gainCardFromTarget 从目标身上获取指定 ID 的牌
func (eng *Engine) gainCardFromTarget(gainer *Player, target *Player, cardID int) *CardInstance {
	// 检查手牌
	for _, c := range target.HandCards {
		if c.ID == cardID {
			target.RemoveCard(c.ID)
			gainer.AddCard(c)
			return c
		}
	}
	// 检查装备
	if target.EquipWeapon != nil && target.EquipWeapon.ID == cardID {
		card := target.EquipWeapon
		target.EquipWeapon = nil
		gainer.AddCard(card)
		return card
	}
	if target.EquipArmor != nil && target.EquipArmor.ID == cardID {
		card := target.EquipArmor
		target.EquipArmor = nil
		gainer.AddCard(card)
		return card
	}
	if target.EquipPlusHorse != nil && target.EquipPlusHorse.ID == cardID {
		card := target.EquipPlusHorse
		target.EquipPlusHorse = nil
		gainer.AddCard(card)
		return card
	}
	if target.EquipMinusHorse != nil && target.EquipMinusHorse.ID == cardID {
		card := target.EquipMinusHorse
		target.EquipMinusHorse = nil
		gainer.AddCard(card)
		return card
	}
	return nil
}
