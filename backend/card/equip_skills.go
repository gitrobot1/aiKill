package card

import (
	"aiKill/backend/engine"
	"log"
	"math/rand"
)

// ============================================================
// 装备技能 — 全面对齐 noname card/standard.js skill 定义
// 在装备牌被装备时注册到 engine，卸下时移除
// ============================================================

// RegisterEquipmentSkills 注册所有装备技能到引擎
func (r *Registry) RegisterEquipmentSkills(eng *engine.Engine, player *engine.Player) {
	// 先清空旧的装备 Trigger（卸下/替换时）
	eng.RemoveTriggersByPrefix("equip_")

	r.registerLiannu(eng, player)
	r.registerQinggang(eng, player)
	r.registerZhangba(eng, player)
	r.registerGuanshi(eng, player)
	r.registerQinglong(eng, player)
	r.registerCixiong(eng, player)
	r.registerHanbing(eng, player)
	r.registerFangtian(eng, player)
	r.registerQilin(eng, player)
	r.registerBagua(eng, player)
	r.registerRenwang(eng, player)
}

// ============================================================
// 诸葛连弩 (noname: zhuge_skill) — 出杀无次数限制
// L2859-2900: mod.cardUsable → sha returns Infinity
// ============================================================
func (r *Registry) registerLiannu(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "诸葛连弩" {
		return
	}
	// 实现方式：在 engine.ShaLimit 中处理（见下方）
	log.Printf("[Equip:LianNu] player=%s unlimited sha enabled", player.Name)
}

// ============================================================
// 青釭剑 (noname: qinggang_skill) — 使用杀无视目标防具
// L2927-2950: trigger player useCardToPlayered(sha) → target addTempSkill qinggang2
// ============================================================
func (r *Registry) registerQinggang(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "青釭剑" {
		return
	}
	// 在伤害计算时，检查来源是否装备青釭剑 → 跳过目标防具判定
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_qinggang_skill",
		Event: engine.EventDamageBefore,
		Phase: engine.TriggerPhaseBefore,
		Forced: true,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source == nil || e.Source != player {
				return false
			}
			cardName, _ := e.Data["card_name"].(string)
			return cardName == "杀"
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			// 标记：目标防具被无视
			e.Data["ignore_armor"] = true
			log.Printf("[Equip:QingGang] player=%s ignores armor on target", player.Name)
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:QingGang] player=%s armor pierce enabled", player.Name)
}

// ============================================================
// 丈八蛇矛 (noname: zhangba_skill) — 两张手牌当杀使用/打出
// L3008-3045: enable chooseToUse/chooseToRespond, viewAs sha, 2 cards
// ============================================================
func (r *Registry) registerZhangba(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "丈八蛇矛" {
		return
	}
	// noname: zhangba_skill → enable chooseToUse/chooseToRespond, viewAs sha, 2 cards
	// 设置标记: 出牌或响应需要杀时，可以用2张手牌当杀
	player.Marks["zhangba"] = 2 // 需要2张牌
	log.Printf("[Equip:ZhangBa] player=%s 2-cards-as-sha enabled", player.Name)
}

// ============================================================
// 贯石斧 (noname: guanshi_skill) — 杀被闪抵消后可弃2牌强制命中
// L3047-3102: trigger player shaMiss → chooseToDiscard 2 cards → 强命
// ============================================================
func (r *Registry) registerGuanshi(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "贯石斧" {
		return
	}
	// 监听 respond 事件：杀被闪挡后 → 弃2牌强制命中
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_guanshi_skill",
		Event: engine.EventUseCard, // ← 监听 respond 事件
		Phase: engine.TriggerPhaseAfter, // ← After 阶段：Content 已检查闪
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source != player {
				return false
			}
			isRespond, _ := e.Data["is_respond_sha"].(bool)
			if !isRespond {
				return false
			}
			blocked, _ := e.Data["blocked"].(bool)
			return blocked && len(player.HandCards) >= 2
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			for i := 0; i < 2; i++ {
				c := player.HandCards[len(player.HandCards)-1]
				player.RemoveCard(c.ID)
				eng.DiscardCard(c)
			}
			e.Data["blocked"] = false // 取消格挡
			log.Printf("[Equip:GuanShi] player=%s discarded 2 cards to force hit", player.Name)
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:GuanShi] player=%s force-hit enabled", player.Name)
}

// ============================================================
// 青龙偃月刀 (noname: qinglong_skill) — 杀被闪抵消后可再使用一张杀
// L2981-3005: trigger useCardToPlayered(sha) → on shaMiss, chooseToUse sha again
// ============================================================
func (r *Registry) registerQinglong(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "青龙偃月刀" {
		return
	}
	// 监听 respond 事件 After：杀被闪挡 → 追加一张杀
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_qinglong_skill",
		Event: engine.EventUseCard, // ← 监听 respond 事件
		Phase: engine.TriggerPhaseAfter,
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source != player {
				return false
			}
			isRespond, _ := e.Data["is_respond_sha"].(bool)
			if !isRespond {
				return false
			}
			blocked, _ := e.Data["blocked"].(bool)
			return blocked
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			for _, c := range player.HandCards {
				if c.Def.Subtype == engine.SubtypeSha {
					player.RemoveCard(c.ID)
					eng.DiscardCard(c)
					e.Data["blocked"] = false
					log.Printf("[Equip:QingLong] player=%s used another sha, breaking block", player.Name)
					return engine.TriggerContinue
				}
			}
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:QingLong] player=%s follow-up-sha enabled", player.Name)
}

// ============================================================
// 雌雄双股剑 (noname: cixiong_skill) — 杀指定异性目标后，可摸1牌或弃其1牌
// L2901-2925: trigger useCardToPlayered(sha, differentSex) → target choose
// ============================================================
func (r *Registry) registerCixiong(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "雌雄双股剑" {
		return
	}
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_cixiong_skill",
		Event: engine.EventUseCard,
		Phase: engine.TriggerPhaseContent,
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source != player || e.Card == nil || e.Card.Def.Subtype != engine.SubtypeSha {
				return false
			}
			if len(e.Targets) == 0 {
				return false
			}
			target := e.Targets[0]
			// 异性判断
			return player.Gender != target.Gender
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			target := e.Targets[0]
			// AI 简化：如果目标是敌人 → 弃其一张牌；否则摸一张牌
			isEnemy := target.Role != player.Role
			if player.Role == engine.RoleNeiJian || target.Role == engine.RoleNeiJian {
				isEnemy = true
			}
			if isEnemy && len(target.HandCards) > 0 {
				idx := rand.Intn(len(target.HandCards))
				card := target.RemoveCard(target.HandCards[idx].ID)
				eng.DiscardCard(card)
				log.Printf("[Equip:CiXiong] player=%s discarded from target=%s", player.Name, target.Name)
			} else {
				cards := eng.DrawCards(1)
				for _, c := range cards {
					player.AddCard(c)
				}
				log.Printf("[Equip:CiXiong] player=%s drew 1 card", player.Name)
			}
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:CiXiong] player=%s gender-weapon enabled", player.Name)
}

// ============================================================
// 寒冰剑 (noname: hanbing_skill) — 杀造成伤害时可防止伤害，改为弃其2张牌
// L2755-2807: trigger source damageBegin2(sha) → prevent damage, target discard 2
// ============================================================
func (r *Registry) registerHanbing(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "寒冰剑" {
		return
	}
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_hanbing_skill",
		Event: engine.EventDamageBefore,
		Phase: engine.TriggerPhaseBefore,
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source != player {
				return false
			}
			cardName, _ := e.Data["card_name"].(string)
			if cardName != "杀" {
				return false
			}
			// 铁索传导伤害时不触发
			chained, _ := e.Data["chained"].(bool)
			if chained {
				return false
			}
			// 目标至少1张牌
			if len(e.Targets) == 0 || len(e.Targets[0].HandCards) == 0 {
				return false
			}
			return true
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			target := e.Targets[0]
			// 防止伤害，改为弃2张牌
			discardCount := 0
			for i := 0; i < 2 && len(target.HandCards) > 0; i++ {
				idx := rand.Intn(len(target.HandCards))
				card := target.RemoveCard(target.HandCards[idx].ID)
				eng.DiscardCard(card)
				discardCount++
			}
			e.Cancelled = true // 防止伤害
			log.Printf("[Equip:HanBing] player=%s prevented damage, discarded %d from target=%s",
				player.Name, discardCount, target.Name)
			return engine.TriggerCancel
		},
	})
	log.Printf("[Equip:HanBing] player=%s freeze-weapon enabled", player.Name)
}

// ============================================================
// 八卦阵 (noname: bagua_skill) — 需要闪时判定，红色视为闪
// L674: skills:["bagua_skill"]
// ============================================================
func (r *Registry) registerBagua(eng *engine.Engine, player *engine.Player) {
	if player.EquipArmor == nil || player.EquipArmor.Name != "八卦阵" {
		return
	}
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_bagua_skill",
		Event: engine.EventUseCard, // ← 监听 useCard 的 respond 阶段，不是 damageBefore
		Phase: engine.TriggerPhaseBefore,
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if len(e.Targets) == 0 || e.Targets[0] != player {
				return false
			}
			isRespond, _ := e.Data["is_respond_sha"].(bool)
			if !isRespond {
				return false
			}
			// 已经在 blocked 状态（已出闪）→ 不需要八卦阵
			blocked, _ := e.Data["blocked"].(bool)
			return !blocked
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			judgeCard := eng.DrawCard()
			if judgeCard == nil {
				return engine.TriggerContinue
			}
			isRed := judgeCard.IsRed()
			eng.DiscardPile = append(eng.DiscardPile, judgeCard)
			if isRed {
				e.Data["blocked"] = true
				log.Printf("[Equip:BaGua] player=%s judged red, treated as shan for respond", player.Name)
			}
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:BaGua] player=%s armor judge enabled", player.Name)
}

// ============================================================
// 仁王盾 (noname: renwang_skill) — 黑色杀对你无效
// L2816-2858: trigger target shaBegin(black sha) → trigger.cancel()
// ============================================================
func (r *Registry) registerRenwang(eng *engine.Engine, player *engine.Player) {
	if player.EquipArmor == nil || player.EquipArmor.Name != "仁王盾" {
		return
	}
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_renwang_skill",
		Event: engine.EventDamageBefore,
		Phase: engine.TriggerPhaseBefore,
		Forced: true,
		Filter: func(e *engine.GameEvent) bool {
			if len(e.Targets) == 0 || e.Targets[0] != player {
				return false
			}
			cardName, _ := e.Data["card_name"].(string)
			if cardName != "杀" {
				return false
			}
			// 检查杀的卡牌花色
			cardSuit, _ := e.Data["card_suit"].(int)
			color := "black"
			if cardSuit == int(engine.SuitHeart) || cardSuit == int(engine.SuitDiamond) {
				color = "red"
			}
			return color == "black"
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			e.Cancelled = true
			log.Printf("[Equip:RenWang] player=%s negated black sha", player.Name)
			return engine.TriggerCancel
		},
	})
	log.Printf("[Equip:RenWang] player=%s black-sha-immunity enabled", player.Name)
}

// ============================================================
// 方天画戟 (noname: fangtian_skill) — 最后一张手牌为杀时可额外选至多两个目标
// L3053-3087: trigger useCard1(sha, last hand card) → extra targets
// ============================================================
func (r *Registry) registerFangtian(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "方天画戟" {
		return
	}
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_fangtian_skill",
		Event: engine.EventUseCard,
		Phase: engine.TriggerPhaseContent,
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source != player || e.Card == nil || e.Card.Def.Subtype != engine.SubtypeSha {
				return false
			}
			// noname: 最后一张手牌（打出后手牌为0）
			return len(player.HandCards) == 0 // 已经打出了（RemoveCard 在 ContentFn 之前）
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			// 额外最多2个目标
			extra := 0
			for _, p := range eng.Players {
				if extra >= 2 {
					break
				}
				if !p.IsAlive() || p == player {
					continue
				}
				alreadyTarget := false
				for _, t := range e.Targets {
					if t == p {
						alreadyTarget = true
						break
					}
				}
				if alreadyTarget {
					continue
				}
				if player.InAttackRange(p, eng.Players) {
					e.Targets = append(e.Targets, p)
					extra++
				}
			}
			if extra > 0 {
				log.Printf("[Equip:FangTian] player=%s added %d extra targets for sha", player.Name, extra)
			}
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:FangTian] player=%s multi-target enabled", player.Name)
}

// ============================================================
// 麒麟弓 (noname: qilin_skill) — 杀造成伤害后可弃置目标一匹马
// L854: skills:["qilin_skill"] + L2810-2815: trigger source damageEnd(sha) → discard horse
// ============================================================
func (r *Registry) registerQilin(eng *engine.Engine, player *engine.Player) {
	if player.EquipWeapon == nil || player.EquipWeapon.Name != "麒麟弓" {
		return
	}
	eng.RegisterTrigger(&engine.Trigger{
		Name:  "equip_qilin_skill",
		Event: engine.EventDamageEnd,
		Phase: engine.TriggerPhaseAfter,
		Forced: false,
		Filter: func(e *engine.GameEvent) bool {
			if e.Source != player {
				return false
			}
			// noname: 杀造成的伤害 → event.card.name == "sha"
			if e.Card == nil || e.Card.Def.Subtype != engine.SubtypeSha {
				return false
			}
			if len(e.Targets) == 0 {
				return false
			}
			target := e.Targets[0]
			// 目标需要有马可弃
			return target.EquipPlusHorse != nil || target.EquipMinusHorse != nil
		},
		Execute: func(e *engine.GameEvent) engine.TriggerResult {
			target := e.Targets[0]
			// 优先弃-1马，再弃+1马
			if target.EquipMinusHorse != nil {
				eng.DiscardCard(target.EquipMinusHorse)
				log.Printf("[Equip:QiLin] player=%s discarded target=%s -1horse=%s",
					player.Name, target.Name, target.EquipMinusHorse.Name)
				target.EquipMinusHorse = nil
			} else if target.EquipPlusHorse != nil {
				eng.DiscardCard(target.EquipPlusHorse)
				log.Printf("[Equip:QiLin] player=%s discarded target=%s +1horse=%s",
					player.Name, target.Name, target.EquipPlusHorse.Name)
				target.EquipPlusHorse = nil
			}
			return engine.TriggerContinue
		},
	})
	log.Printf("[Equip:QiLin] player=%s horse-discard enabled", player.Name)
}
