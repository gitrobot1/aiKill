package card

import (
	"aiKill/backend/engine"
	"log"
)

// ============================================================
// 锦囊牌定义 — 全面对齐 noname card/standard.js
// 新增: 无懈可击响应、AOE 选择响应、顺手过河选择区域
// ============================================================

func (r *Registry) registerTricks() {
	// === 顺手牵羊 ===
	// noname L1832: range global:1, player.gainPlayerCard("hej", target)
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "顺手牵羊", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "对距离1以内的其他角色使用，获得其一张牌。", NeedsOtherTarget: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			result := make([]*engine.Player, 0)
			for _, p := range eng.Players {
				if p.IsAlive() && p != player {
					dist := player.DistanceTo(p, eng.Players)
					if dist <= 1 {
						result = append(result, p)
					}
				}
			}
			return result
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				gained := eng.ChooseToGain(source, target, "hej")
				if gained != nil {
					eng.AddLog("%s 使用顺手牵羊，获得了 %s 的 %s", source.Name, target.Name, gained.Name)
				}
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 过河拆桥 ===
	// noname L2086: chooseControl("手牌区","装备区") → chooseToDiscard
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "过河拆桥", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "对一名其他角色使用，弃置其一张牌。", NeedsOtherTarget: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return alivePlayersExcept(eng, player)
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				hasHand := len(target.HandCards) > 0
				hasEquip := target.EquipWeapon != nil || target.EquipArmor != nil || target.EquipPlusHorse != nil || target.EquipMinusHorse != nil

				pos := "he"
				if hasHand && hasEquip {
					choice := eng.ChooseControl(source, "手牌区", "装备区", "选择弃置"+target.Name+"哪个区域的牌")
					if choice == 0 { pos = "h" } else { pos = "e" }
				} else if hasHand { pos = "h" } else if hasEquip { pos = "e" }

				if pos == "h" && len(target.HandCards) > 0 {
					cards := eng.ChooseToDiscard(target, 1, "弃置"+target.Name+"的一张手牌")
					if len(cards) > 0 {
						eng.AddLog("%s 使用过河拆桥，弃置了 %s 的 %s", source.Name, target.Name, cards[0].Name)
					}
				} else if pos == "e" {
					var discarded string
					if target.EquipWeapon != nil { discarded = target.EquipWeapon.Name; eng.DiscardCard(target.EquipWeapon); target.EquipWeapon = nil
					} else if target.EquipArmor != nil { discarded = target.EquipArmor.Name; eng.DiscardCard(target.EquipArmor); target.EquipArmor = nil
					} else if target.EquipMinusHorse != nil { discarded = target.EquipMinusHorse.Name; eng.DiscardCard(target.EquipMinusHorse); target.EquipMinusHorse = nil
					} else if target.EquipPlusHorse != nil { discarded = target.EquipPlusHorse.Name; eng.DiscardCard(target.EquipPlusHorse); target.EquipPlusHorse = nil }
					if discarded != "" {
						eng.AddLog("%s 使用过河拆桥，弃置了 %s 的 %s", source.Name, target.Name, discarded)
					}
				}
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 无中生有 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "无中生有", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "出牌阶段对自己使用，摸两张牌。",
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			cards := eng.DrawCards(2)
			for _, c := range cards {
				source.AddCard(c)
			}
			log.Printf("[Card:WuZhongShengYou] player=%s drew=%d", source.Name, len(cards))
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 五谷丰登 ===
	// noname L856: 亮出X牌 → 从使用者开始逆时针依次选一张
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "五谷丰登", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "从牌堆亮出X张牌（X=存活角色数），每名角色依次获得其中一张。",
		},
		MinTargets: 0, MaxTargets: 0, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			alive := eng.AlivePlayers()
			revealedCards := eng.DrawCards(len(alive))
			log.Printf("[Card:WuGuFengDeng] revealed=%d cards", len(revealedCards))

			// noname L946-1064: contentBefore 亮牌 → content 每人 chooseButton 选一张
			startIdx := 0
			for i, p := range alive {
				if p == source { startIdx = i; break }
			}
			remaining := make([]*engine.CardInstance, len(revealedCards))
			copy(remaining, revealedCards)

			for i := 0; i < len(alive) && len(remaining) > 0; i++ {
				p := alive[(startIdx+i)%len(alive)]
				chosen := eng.ChooseButton(p, remaining, "五谷丰登：选择一张牌")
				if chosen != nil {
					for j, rc := range remaining {
						if rc.ID == chosen.ID {
							remaining = append(remaining[:j], remaining[j+1:]...)
							break
						}
					}
					p.AddCard(chosen)
					log.Printf("[Card:WuGuFengDeng] player=%s chose=%s", p.Name, chosen.Name)
				}
			}
			if len(remaining) > 0 {
				eng.MoveToDiscardPile(remaining)
			}
			log.Printf("[Card:WuGuFengDeng] done, firing EventUseCard")
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(alive).SetCard(card)
			eng.FireEvent(useEvent)
			log.Printf("[Card:WuGuFengDeng] EventUseCard fired, returning")
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 桃园结义 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "桃园结义", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "所有角色各回复1点体力。",
		},
		MinTargets: 0, MaxTargets: 0, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, p := range eng.Players {
				if p.IsAlive() {
					eng.RecoverHP(p, 1)
				}
			}
			log.Printf("[Card:TaoYuanJieYi] all players recover 1 HP")
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 南蛮入侵 (noname L1133-1260) ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "南蛮入侵", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "所有其他角色需打出一张杀，否则受到1点伤害。", NeedsOtherTarget: true,
		},
		MinTargets: 0, MaxTargets: 0, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			eng.AddLog("%s 使用了南蛮入侵", source.Name)
			for i := 1; i < len(eng.Players); i++ {
				p := eng.Players[(source.Seat+i)%len(eng.Players)]
				if !p.IsAlive() || p == source { continue }
				responded := eng.ChooseToRespond(&engine.RespondConfig{
					Target: p, RespondCardName: "杀", RespondSubtype: engine.SubtypeSha,
					Prompt: "请打出一张杀响应南蛮入侵", RequiredCount: 1,
					AIShouldRespond: func(t *engine.Player) bool { return t.Role != source.Role },
					OnResponded: func(cards []*engine.CardInstance) {
						eng.AddLog("%s 打出杀响应南蛮入侵", p.Name)
					},
					OnFailed: func() {
						hpBefore := p.HP
						eng.ApplyDamage(&engine.Damage{From: source, To: p, Amount: 1, Type: engine.DamageNormal, Card: card})
						eng.AddLog("%s 未出杀响应南蛮入侵，受到1点伤害，HP %d→%d", p.Name, hpBefore, p.HP)
					},
				})
				_ = responded
			}
			eng.FireEvent(eng.NewEvent(engine.EventUseCard).SetSource(source).SetCard(card))
			return nil
		},
	})

	// === 万箭齐发 (noname L1261-1600) ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "万箭齐发", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "所有其他角色需打出一张闪，否则受到1点伤害。",
		},
		MinTargets: 0, MaxTargets: 0, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			eng.AddLog("%s 使用了万箭齐发", source.Name)
			for i := 1; i < len(eng.Players); i++ {
				p := eng.Players[(source.Seat+i)%len(eng.Players)]
				if !p.IsAlive() || p == source { continue }
				responded := eng.ChooseToRespond(&engine.RespondConfig{
					Target: p, RespondCardName: "闪", RespondSubtype: engine.SubtypeShan,
					Prompt: "请打出一张闪响应万箭齐发", RequiredCount: 1,
					AIShouldRespond: func(t *engine.Player) bool { return t.Role != source.Role },
					OnResponded: func(cards []*engine.CardInstance) {
						eng.AddLog("%s 打出闪响应万箭齐发", p.Name)
					},
					OnFailed: func() {
						hpBefore := p.HP
						eng.ApplyDamage(&engine.Damage{From: source, To: p, Amount: 1, Type: engine.DamageNormal, Card: card})
						eng.AddLog("%s 未出闪响应万箭齐发，受到1点伤害，HP %d→%d", p.Name, hpBefore, p.HP)
					},
				})
				_ = responded
			}
			eng.FireEvent(eng.NewEvent(engine.EventUseCard).SetSource(source).SetCard(card))
			return nil
		},
	})

	// === 决斗 ===
	// noname L1656: 目标先出杀，轮流，无法出者受伤
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "决斗", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "对一名其他角色使用，由其开始轮流打出一张杀，无法打出者受到1点伤害。",
			NeedsOtherTarget: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return alivePlayersExcept(eng, player)
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				eng.AddLog("%s 对 %s 使用了决斗", source.Name, target.Name)
				loser := r.resolveDuel(eng, target, source)
				if loser != nil {
					hpBefore := loser.HP
					eng.ApplyDamage(&engine.Damage{
						From: source, To: loser, Amount: 1, Type: engine.DamageNormal, Card: card,
					})
					eng.AddLog("决斗中 %s 无法出杀，受到1点伤害，HP %d→%d", loser.Name, hpBefore, loser.HP)
				}
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 借刀杀人 (noname L2340-2460) ===
	// complexSelect: 两个目标 — 被借刀者 + 出杀目标
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "借刀杀人", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "对一名装备武器且有攻击范围的其他角色使用，令其对另一名角色使用杀，否则将其武器交给你。",
			NeedsOtherTarget: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			// noname L2359-2367: filterTarget — 被借刀者必须有武器，攻击范围内有合法杀目标
			result := make([]*engine.Player, 0)
			for _, p := range eng.Players {
				if p.IsAlive() && p != player && p.EquipWeapon != nil {
					for _, other := range eng.Players {
						if other.IsAlive() && other != p && p.InAttackRange(other, eng.Players) {
							result = append(result, p)
							break
						}
					}
				}
			}
			return result
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				// noname L2373-2397: content step 0-1
				// step 0: target.chooseToUse — 选择出杀给 addedTarget 或不出（交武器）
				// 先选第二目标（出杀对象）
				addedTarget := r.selectJieDaoTarget(eng, source, target)
				if addedTarget == nil {
					// 无法选目标，直接交武器
					if target.EquipWeapon != nil {
						weapon := target.EquipWeapon
						target.EquipWeapon = nil
						source.AddCard(weapon)
						log.Printf("[Card:JieDaoShaRen] player=%s gave weapon %s to %s (no valid target)", target.Name, weapon.Name, source.Name)
					}
					continue
				}

				// noname: target.chooseToUse("对X使用一张杀，或令Y获得你的武器牌")
				// addCount: false — 借刀出的杀不消耗次数
				responded := eng.ChooseToRespond(&engine.RespondConfig{
					Target:          target,
					RespondCardName: "杀",
					RespondSubtype:  engine.SubtypeSha,
					Prompt:          "对" + addedTarget.Name + "使用一张杀，或令" + source.Name + "获得你的武器牌",
					RequiredCount:   1,
					AIShouldRespond: func(t *engine.Player) bool {
						// AI: 有杀就出，没有就交武器
						for _, c := range t.HandCards {
							if c.Def.Subtype == engine.SubtypeSha {
								return true
							}
						}
						return false
					},
					OnResponded: func(cards []*engine.CardInstance) {
						// noname: 出杀给 addedTarget，不消耗次数
						eng.FireEvent(eng.NewEvent("shaHit").SetSource(target).SetTarget(addedTarget))
						eng.ApplyDamage(&engine.Damage{
							From: target, To: addedTarget, Amount: 1,
							Type: engine.DamageNormal, Card: card,
						})
						eng.AddLog("[借刀] %s 对 %s 使用了杀", target.Name, addedTarget.Name)
					},
					OnFailed: func() {
						// noname L2394-2396: 不出杀 → 武器交给使用者
						if target.EquipWeapon != nil {
							weapon := target.EquipWeapon
							target.EquipWeapon = nil
							source.AddCard(weapon)
							eng.AddLog("[借刀] %s 将武器 %s 交给了 %s", target.Name, weapon.Name, source.Name)
						}
					},
				})
				_ = responded
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 铁索连环 (noname extra.js L327-389) ===
	// selectTarget: [1,2] — 至多两个目标
	// content: target.link() — 横置目标
	// recastable: true — 可重铸
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "铁索连环", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "出牌阶段，对至多两名角色使用。目标角色横置。（可重铸）",
		},
		MinTargets: 1, MaxTargets: 2, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			// noname: 铁索连环可以对包括自己在内的任意存活角色使用
			return eng.AlivePlayers()
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				// noname: target.link() — 横置
				target.Chained = !target.Chained
				if target.Chained {
					eng.AddLog("[铁索] %s 被横置", target.Name)
				} else {
					eng.AddLog("[铁索] %s 被重置", target.Name)
				}
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 无懈可击 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "无懈可击", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickInstant,
			Description: "抵消一张锦囊牌的效果。",
		},
		MinTargets: -1, MaxTargets: -1,
		CanUse: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) bool {
			// 无懈可击不能主动使用，只能响应锦囊牌
			return false
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			return nil
		},
	})

	// === 乐不思蜀 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "乐不思蜀", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickDelayed,
			Description: "出牌阶段对其他角色使用，将其置于目标判定区。不为红桃则跳过出牌阶段。",
			IsDelayedTrick: true, NeedsOtherTarget: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			result := make([]*engine.Player, 0)
			for _, p := range eng.Players {
				if p.IsAlive() && p != player && !p.HasJudgeCard("乐不思蜀") {
					result = append(result, p)
				}
			}
			return result
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				target.JudgeArea = append(target.JudgeArea, card)
				log.Printf("[Card:LeBuSiShu] placed on player=%s", target.Name)
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 兵粮寸断 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "兵粮寸断", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickDelayed,
			Description: "对距离1以内其他角色使用，不为梅花则跳过摸牌阶段。",
			IsDelayedTrick: true, NeedsOtherTarget: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			result := make([]*engine.Player, 0)
			for _, p := range eng.Players {
				if p.IsAlive() && p != player && !p.HasJudgeCard("兵粮寸断") {
					if player.DistanceTo(p, eng.Players) <= 1 {
						result = append(result, p)
					}
				}
			}
			return result
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				target.JudgeArea = append(target.JudgeArea, card)
				log.Printf("[Card:BingLiangCunDuan] placed on player=%s", target.Name)
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})

	// === 闪电 ===
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name: "闪电", Type: engine.TypeTrick, Subtype: engine.SubtypeTrickDelayed,
			Description: "出牌阶段对自己使用，黑桃2-9受到3点雷伤害，否则移给下家。",
			IsDelayedTrick: true,
		},
		MinTargets: 1, MaxTargets: 1, CanBeNegated: true,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			if player.HasJudgeCard("闪电") {
				return nil
			}
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			if r.checkWuxie(eng, source, targets, card) { return nil }
			for _, target := range targets {
				target.JudgeArea = append(target.JudgeArea, card)
				log.Printf("[Card:ShanDian] placed on player=%s", target.Name)
			}
			useEvent := eng.NewEvent(engine.EventUseCard).SetSource(source).SetTargets(targets).SetCard(card)
			eng.FireEvent(useEvent)
			return []*engine.GameEvent{useEvent}
		},
	})
}

// selectJieDaoTarget 借刀杀人选择第二目标（出杀对象）
// noname L2369-2372: filterAddedTarget
func (r *Registry) selectJieDaoTarget(eng *engine.Engine, source *engine.Player, target *engine.Player) *engine.Player {
	// noname: target != preTarget && preTarget.inRange(target)
	// AI: 选攻击范围内最弱的敌方
	for _, p := range eng.Players {
		if p.IsAlive() && p != target && target.InAttackRange(p, eng.Players) {
			// 优先敌方
			if p.Role != target.Role && p.Role != engine.RoleZhuGong {
				return p
			}
		}
	}
	// 没有敌方，选任意存活玩家
	for _, p := range eng.Players {
		if p.IsAlive() && p != target && target.InAttackRange(p, eng.Players) {
			return p
		}
	}
	return nil
}

// resolveDuel 决斗结算 — noname L1665-1743: target先出杀，轮流，无法出者受伤
func (r *Registry) resolveDuel(eng *engine.Engine, target, source *engine.Player) *engine.Player {
	// noname step 0: event.turn = target, event.shaReq 初始化
	current, other := target, source
	for {
		// noname step 1: event.trigger("juedou")
		eng.FireEvent(eng.NewEvent("juedou").SetSource(source).SetTarget(current))

		// noname step 2: event.turn.chooseToRespond({name:"sha"})
		responded := eng.ChooseToRespond(&engine.RespondConfig{
			Target:          current,
			RespondCardName: "杀",
			RespondSubtype:  engine.SubtypeSha,
			Prompt:          "请打出一张杀响应决斗",
			RequiredCount:   1,
			AIShouldRespond: func(t *engine.Player) bool {
				// noname L1686-1705: AI 判断
				return true // AI 总是尝试出杀
			},
		})
		if !responded {
			return current
		}
		// noname step 3: 轮流
		current, other = other, current
	}
}
