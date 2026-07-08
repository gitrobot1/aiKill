package card

import (
	"aiKill/backend/engine"
	"log"
)

// ============================================================
// 基本牌定义：杀、闪、桃、酒
// 参考 noname card/standard.js basic cards
// ============================================================

func (r *Registry) registerBasic() {
	// === 杀 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:             "杀",
			Type:             engine.TypeBasic,
			Subtype:          engine.SubtypeSha,
			Description:      "对攻击范围内一名其他角色造成1点伤害。每回合限一次。",
			NeedsOtherTarget: true,
			OncePerRound:     true,
		},
		MinTargets: 1,
		MaxTargets: 1,
		CanUse: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) bool {
			// 诸葛连弩: 无视使用次数限制
			if player.EquipWeapon != nil && player.EquipWeapon.Name == "诸葛连弩" {
				return true
			}
			if player.ShaUsed && player.ShaUsedCount > 0 {
				return false
			}
			return true
		},
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return filterInRange(eng, player)
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.ShaUsed = true
			source.ShaUsedCount++

			eng.FireEvent(eng.NewEvent(engine.EventUseCard0).SetSource(source).SetCard(card))
			eng.FireEvent(eng.NewEvent(engine.EventUseCard1).SetSource(source).SetCard(card))
			eng.FireEvent(eng.NewEvent(engine.EventUseCard2).SetSource(source).SetCard(card))

			damageAmount := 1
			if source.Marks["jiu"] > 0 {
				damageAmount += source.Marks["jiu"]
				source.Marks["jiu"] = 0
				eng.AddLog("%s 酒杀 %s，伤害+1", source.Name, targets[0].Name)
			}

			for _, target := range targets {
				eng.AddLog("%s 对 %s 使用了杀", source.Name, target.Name)
				toPlayerEvent := eng.NewEvent(engine.EventUseCardToPlayer).
					SetSource(source).SetTarget(target).SetCard(card).
					SetData("card_name", card.Name).SetData("card_suit", int(card.Suit))
				eng.FireEvent(toPlayerEvent)
				if toPlayerEvent.Cancelled {
					eng.AddLog("%s 的杀被 %s 的装备技能抵消", source.Name, target.Name)
					continue
				}

				responded := eng.ChooseToRespond(&engine.RespondConfig{
					Target:          target,
					RespondCardName: "闪",
					RespondSubtype:  engine.SubtypeShan,
					Prompt:          "请使用一张闪响应杀",
					RequiredCount:   1,
					AIShouldRespond: func(t *engine.Player) bool {
						if damageAmount <= 0 { return false }
						if t.Role != source.Role { return true }
						if damageAmount >= t.HP { return true }
						return false
					},
					OnResponded: func(cards []*engine.CardInstance) {
						eng.FireEvent(eng.NewEvent("shaMiss").SetSource(source).SetTarget(target).SetCard(card))
						eng.AddLog("%s 打出闪，%s 的杀被抵消", target.Name, source.Name)
					},
					OnFailed: func() {
						eng.FireEvent(eng.NewEvent("shaHit").SetSource(source).SetTarget(target).SetCard(card))
						hpBefore := target.HP
						eng.ApplyDamage(&engine.Damage{
							From: source, To: target, Amount: damageAmount,
							Type: engine.DamageNormal, Card: card,
						})
						eng.AddLog("%s 受到 %d 点伤害，HP %d→%d", target.Name, damageAmount, hpBefore, target.HP)
					},
				})
				_ = responded

				eng.FireEvent(eng.NewEvent(engine.EventUseCardToPlayered).
					SetSource(source).SetTarget(target).SetCard(card).
					SetData("card_name", card.Name).SetData("responded", responded))
			}
			return nil
		},
	})

	// === 闪 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "闪",
			Type:        engine.TypeBasic,
			Subtype:     engine.SubtypeShan,
			Description: "抵消一张杀的效果。",
		},
		MinTargets:   -1,
		MaxTargets:   -1,
		CanBeNegated: false,
		CanUse: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) bool {
			// 闪不能主动使用，只能响应杀/万箭
			return false
		},
	})

	// === 桃 (noname L498-663) ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "桃",
			Type:        engine.TypeBasic,
			Subtype:     engine.SubtypeTao,
			Description: "出牌阶段对自己使用，回复1点体力。濒死时对自己或他人使用，回复1点体力。",
		},
		MinTargets: 1,
		MaxTargets: 1,
		CanUse: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) bool {
			// noname: enable → player.hp < player.maxHp
			return player.IsWounded()
		},
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			if player.IsWounded() {
				return []*engine.Player{player}
			}
			return nil
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			for _, target := range targets {
				eng.RecoverHP(target, 1)
				log.Printf("[Card:Tao] target=%s hp=%d/%d", target.Name, target.HP, target.MaxHP)
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 酒 (noname extra.js L47-126) ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "酒",
			Type:        engine.TypeBasic,
			Subtype:     engine.SubtypeJiu,
			Description: "出牌阶段对自己使用，本回合下一张杀的伤害+1。濒死时对自己使用，回复1点体力。",
			OncePerRound: true,
		},
		MinTargets: 1,
		MaxTargets: 1,
		CanUse: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) bool {
			// 濒死时总是可用
			if player.IsDying() {
				return true
			}
			// 出牌阶段：已用过酒就不能再用
			if player.JiuUsed {
				return false
			}
			return true
		},
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			// noname: 濒死时回复体力
			if source.IsDying() {
				eng.RecoverHP(source, 1)
				log.Printf("[Card:Jiu] player=%s used jiu to recover from dying, hp=%d", source.Name, source.HP)
			} else {
				// 出牌阶段: 下张杀伤害+1
				if !source.JiuUsed {
					source.JiuUsed = true
					source.Marks["jiu"] = 1
					log.Printf("[Card:Jiu] player=%s next_sha_damage+1", source.Name)
				}
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})
}
