package card

import (
	"aiKill/backend/engine"
	"log"
)

// ============================================================
// 装备牌定义：武器、防具、马、宝物
// 参考 noname card/standard.js equipment
// ============================================================

func (r *Registry) registerEquip() {
	// === 武器 ===

	// 诸葛连弩（攻击范围1，出牌阶段使用杀的次数无限制）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "诸葛连弩",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围1。出牌阶段你可以使用任意张杀。",
			AttackRange: 1,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s range=%d", source.Name, card.Name, card.Def.AttackRange)
			equipEvent := eng.NewEvent(engine.EventEquipCard).SetSource(source).SetCard(card)
			eng.FireEvent(equipEvent)
			return []*engine.GameEvent{equipEvent}
		},
	})

	// 青釭剑（攻击范围2，使用杀无视目标防具）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "青釭剑",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围2。使用杀指定目标后，无视其防具。",
			AttackRange: 2,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 丈八蛇矛（攻击范围3，可以将两张手牌当杀使用）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "丈八蛇矛",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围3。你可以将两张手牌当一张杀使用。",
			AttackRange: 3,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 贯石斧（攻击范围3，使用杀被闪抵消后可以弃两张牌强制命中）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "贯石斧",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围3。使用杀被闪抵消后可以弃两张牌强制命中。",
			AttackRange: 3,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 青龙偃月刀（攻击范围3，使用杀被闪抵消后可再使用一张杀）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "青龙偃月刀",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围3。使用杀被闪抵消后可再使用一张杀。",
			AttackRange: 3,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 雌雄双股剑（攻击范围2，使用杀指定异性目标后可以摸一张牌或弃其一张牌）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "雌雄双股剑",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围2。使用杀指定异性目标后，可选择弃其一张牌或摸一张牌。",
			AttackRange: 2,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 寒冰剑（攻击范围2，使用杀造成伤害时可改为弃其两张牌）noname L2679
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "寒冰剑",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围2。使用杀造成伤害时可防止此伤害改为弃置其两张牌。",
			AttackRange: 2,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 方天画戟（攻击范围4，最后一张手牌使用杀时可额外选至多两个目标）noname L4139
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "方天画戟",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围4。你使用的杀若是你最后的手牌，你可以额外选择至多两个目标。",
			AttackRange: 4,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// 麒麟弓（攻击范围5，使用杀造成伤害后可弃置目标一匹马）noname L4141
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "麒麟弓",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeWeapon,
			Description: "攻击范围5。当你使用杀对目标角色造成伤害时，你可以弃置其装备区里的一张坐骑牌。",
			AttackRange: 5,
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped weapon=%s", source.Name, card.Name)
			return nil
		},
	})

	// === 防具 ===

	// 八卦阵（当你需要使用/打出闪时，可以判定，结果为红色则视为使用/打出了一张闪）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "八卦阵",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeArmor,
			Description: "当你需要使用/打出一张闪时，可以判定，结果为红色则视为使用/打出了一张闪。",
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped armor=%s", source.Name, card.Name)
			return nil
		},
	})

	// 仁王盾（黑色杀对你无效）
	r.Register(&CardDefExt{
		CardDef: engine.CardDef{
			Name:        "仁王盾",
			Type:        engine.TypeEquip,
			Subtype:     engine.SubtypeArmor,
			Description: "黑色杀对你无效。",
		},
		MinTargets: 1,
		MaxTargets: 1,
		FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
			return []*engine.Player{player}
		},
		Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
			source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
			log.Printf("[Card:Equip] player=%s equipped armor=%s", source.Name, card.Name)
			return nil
		},
	})

	// === 马 ===

	// +1马（防御马）：其他角色计算与你的距离+1
	defHorseNames := []string{"的卢", "绝影", "爪黄飞电", "骅骝"}
	for _, name := range defHorseNames {
		name := name // capture
		r.Register(&CardDefExt{
			CardDef: engine.CardDef{
				Name:        name,
				Type:        engine.TypeEquip,
				Subtype:     engine.SubtypePlusHorse,
				Description: "其他角色计算与你的距离+1。",
			},
			MinTargets: 1,
			MaxTargets: 1,
			FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
				return []*engine.Player{player}
			},
			Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
				source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
				log.Printf("[Card:Equip] player=%s equipped +1 horse=%s", source.Name, card.Name)
				return nil
			},
		})
	}

	// -1马（进攻马）：你计算与其他角色的距离-1
	offHorseNames := []string{"大宛", "紫骍", "赤兔"}
	for _, name := range offHorseNames {
		name := name // capture
		r.Register(&CardDefExt{
			CardDef: engine.CardDef{
				Name:        name,
				Type:        engine.TypeEquip,
				Subtype:     engine.SubtypeMinusHorse,
				Description: "你计算与其他角色的距离-1。",
			},
			MinTargets: 1,
			MaxTargets: 1,
			FilterTargets: func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player {
				return []*engine.Player{player}
			},
			Effect: func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent {
				source.EquipCard(card)
			r.RegisterEquipmentSkills(eng, source)
				log.Printf("[Card:Equip] player=%s equipped -1 horse=%s", source.Name, card.Name)
				return nil
			},
		})
	}
}

// ============================================================
// 注册所有卡牌
// ============================================================

// registerAll 注册所有标准卡牌
func (r *Registry) registerAll() {
	r.registerBasic()
	r.registerTricks()
	r.registerEquip()
	log.Printf("[Card:RegisterAll] total_cards=%d", len(r.cards))
}
