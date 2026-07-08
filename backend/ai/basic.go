package ai

import "aiKill/backend/engine"

// ============================================================
// AI 玩家 — 只决策不出手
// 所有实际卡牌结算由 session 通过 card Effect 执行
// ============================================================

// AIAction AI 的行动描述
type AIAction struct {
	Type     string  // "sha", "trick", "equip", "tao", "jiu", "end"
	CardID   int     // 要使用的卡牌 ID
	TargetID int     // 目标玩家 ID
}

// AIPlayer AI 玩家
type AIPlayer struct {
	ID   int
	Name string
}

// NewAIPlayer 创建 AI 玩家
func NewAIPlayer(id int, name string) *AIPlayer {
	return &AIPlayer{ID: id, Name: name}
}

// PlayPhase AI 出牌阶段决策 — 返回行动列表
func (ai *AIPlayer) PlayPhase(eng *engine.Engine, player *engine.Player) []AIAction {
	actions := make([]AIAction, 0)

	cards := sortCardsByPriority(player, eng)
	for _, card := range cards {
		if player.HP <= 0 || !player.IsAlive() {
			break
		}

		var action *AIAction
		switch card.Def.Subtype {
		case engine.SubtypeSha:
			action = ai.decideSha(eng, player, card)
		case engine.SubtypeTao:
			action = ai.decideTao(eng, player, card)
		case engine.SubtypeJiu:
			action = ai.decideJiu(eng, player, card)
		default:
			if card.Def.Type == engine.TypeTrick {
				action = ai.decideTrick(eng, player, card)
			} else if card.Def.Type == engine.TypeEquip {
				action = ai.decideEquip(eng, player, card)
			}
		}

		if action != nil {
			actions = append(actions, *action)
		}
	}

	return actions
}

// sortCardsByPriority 按优先级排序手牌
func sortCardsByPriority(player *engine.Player, eng *engine.Engine) []*engine.CardInstance {
	result := make([]*engine.CardInstance, len(player.HandCards))
	copy(result, player.HandCards)
	priority := map[engine.CardSubtype]int{
		engine.SubtypeTao:           5,
		engine.SubtypeJiu:           4,
		engine.SubtypeWeapon:        3,
		engine.SubtypeArmor:         3,
		engine.SubtypePlusHorse:     3,
		engine.SubtypeMinusHorse:    3,
		engine.SubtypeTreasure:      3,
		engine.SubtypeTrickInstant:  2,
		engine.SubtypeTrickDelayed:  2,
		engine.SubtypeSha:           1,
		engine.SubtypeShan:          0,
	}
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if priority[result[i].Def.Subtype] < priority[result[j].Def.Subtype] {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

// decideSha 决定是否使用杀
func (ai *AIPlayer) decideSha(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) *AIAction {
	canUse := true
	if player.EquipWeapon != nil && player.EquipWeapon.Name == "诸葛连弩" {
		canUse = true
	} else if player.ShaUsed && player.ShaUsedCount > 0 {
		canUse = false
	}
	if !canUse {
		return nil
	}

	target := findEnemyInRange(eng, player)
	if target == nil {
		return nil
	}

	return &AIAction{Type: "sha", CardID: card.ID, TargetID: target.ID}
}

// decideTao 决定是否使用桃
func (ai *AIPlayer) decideTao(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) *AIAction {
	if !player.IsWounded() {
		return nil
	}
	if player.HP <= 1 || player.HP < player.MaxHP-1 {
		return &AIAction{Type: "tao", CardID: card.ID, TargetID: player.ID}
	}
	return nil
}

// decideJiu 决定是否使用酒
func (ai *AIPlayer) decideJiu(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) *AIAction {
	if player.JiuUsed {
		return nil
	}
	// 有杀且攻击范围内有敌人时才用酒
	hasSha := false
	for _, c := range player.HandCards {
		if c.Def.Subtype == engine.SubtypeSha && c.ID != card.ID {
			hasSha = true; break
		}
	}
	if !hasSha {
		return nil
	}
	target := findEnemyInRange(eng, player)
	if target == nil {
		return nil
	}
	return &AIAction{Type: "jiu", CardID: card.ID, TargetID: player.ID}
}

// decideEquip 决定是否装备
func (ai *AIPlayer) decideEquip(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) *AIAction {
	// 检查是否已装备同类型
	switch card.Def.Subtype {
	case engine.SubtypeWeapon:
		if player.EquipWeapon != nil {
			return nil
		}
	case engine.SubtypeArmor:
		if player.EquipArmor != nil {
			return nil
		}
	case engine.SubtypePlusHorse:
		if player.EquipPlusHorse != nil {
			return nil
		}
	case engine.SubtypeMinusHorse:
		if player.EquipMinusHorse != nil {
			return nil
		}
	}
	return &AIAction{Type: "equip", CardID: card.ID, TargetID: player.ID}
}

// decideTrick 决定是否使用锦囊牌
func (ai *AIPlayer) decideTrick(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) *AIAction {
	switch card.Name {
	case "无中生有", "桃园结义", "五谷丰登":
		return &AIAction{Type: "trick", CardID: card.ID, TargetID: player.ID}

	case "南蛮入侵", "万箭齐发":
		target := findEnemy(eng, player)
		if target != nil {
			return &AIAction{Type: "trick", CardID: card.ID, TargetID: target.ID}
		}

	case "决斗":
		target := findEnemy(eng, player)
		if target != nil {
			shaCount := 0
			for _, c := range player.HandCards {
				if c.Def.Subtype == engine.SubtypeSha && c.ID != card.ID {
					shaCount++
				}
			}
			if shaCount < 1 && player.HP <= 2 {
				return nil
			}
			return &AIAction{Type: "trick", CardID: card.ID, TargetID: target.ID}
		}

	case "顺手牵羊":
		target := findEnemyInDistance(eng, player, 1)
		if target != nil {
			return &AIAction{Type: "trick", CardID: card.ID, TargetID: target.ID}
		}

	case "过河拆桥", "借刀杀人":
		target := findEnemy(eng, player)
		if target != nil {
			return &AIAction{Type: "trick", CardID: card.ID, TargetID: target.ID}
		}

	case "乐不思蜀", "兵粮寸断":
		target := findEnemy(eng, player)
		if target != nil {
			return &AIAction{Type: "trick", CardID: card.ID, TargetID: target.ID}
		}

	case "闪电":
		if !player.HasJudgeCard("闪电") {
			return &AIAction{Type: "trick", CardID: card.ID, TargetID: player.ID}
		}
	}

	return nil
}

// ============================================================
// 目标选择辅助
// ============================================================

func findEnemyInRange(eng *engine.Engine, player *engine.Player) *engine.Player {
	for _, p := range eng.Players {
		if p.IsAlive() && p != player && player.InAttackRange(p, eng.Players) {
			if !isSameCamp(player, p) {
				return p
			}
		}
	}
	for _, p := range eng.Players {
		if p.IsAlive() && p != player && player.InAttackRange(p, eng.Players) {
			return p
		}
	}
	return nil
}

func findEnemy(eng *engine.Engine, player *engine.Player) *engine.Player {
	for _, p := range eng.Players {
		if p.IsAlive() && p != player && !isSameCamp(player, p) {
			return p
		}
	}
	for _, p := range eng.Players {
		if p.IsAlive() && p != player {
			return p
		}
	}
	return nil
}

func findEnemyInDistance(eng *engine.Engine, player *engine.Player, maxDist int) *engine.Player {
	for _, p := range eng.Players {
		if p.IsAlive() && p != player {
			dist := player.DistanceTo(p, eng.Players)
			if dist <= maxDist && !isSameCamp(player, p) {
				return p
			}
		}
	}
	return nil
}

func isSameCamp(a, b *engine.Player) bool {
	if a.Role == b.Role {
		return true
	}
	return false
}
