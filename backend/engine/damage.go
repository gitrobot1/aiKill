package engine

import "log"

// ============================================================
// 距离与攻击范围计算
// 参考 noname library/element/player.js getDistance 方法
// ============================================================

// DistanceTo 计算从当前玩家到目标玩家的距离
func (p *Player) DistanceTo(target *Player, allPlayers []*Player) int {
	if p == target {
		return 0
	}

	seatDist := seatDistance(p.Seat, target.Seat, len(allPlayers))

	// 目标有 +1马：距离+1
	if target.EquipPlusHorse != nil {
		seatDist++
	}

	// 自己有 -1马：距离-1（最小为1）
	if p.EquipMinusHorse != nil {
		seatDist--
		if seatDist < 1 {
			seatDist = 1
		}
	}

	return seatDist
}

// seatDistance 计算两个座位号之间的环形距离（取较近的方向）
func seatDistance(a, b, total int) int {
	fwd := (b - a + total) % total
	rev := (a - b + total) % total
	if fwd < rev {
		return fwd
	}
	return rev
}

// InAttackRange 判断目标是否在攻击范围内
func (p *Player) InAttackRange(target *Player, allPlayers []*Player) bool {
	dist := p.DistanceTo(target, allPlayers)
	return dist <= p.AttackRange()
}

// CanTarget 判断是否能以目标为牌的目标
func (p *Player) CanTarget(target *Player, card *CardInstance) bool {
	if card.Def.NeedsOtherTarget && p == target {
		return false
	}
	return true
}

// ============================================================
// 伤害系统
// 对齐 noname: trigger("damageBefore") → applyDamage → trigger("damageAfter")
// ============================================================

// DamageType 伤害类型
type DamageType int

const (
	DamageNormal  DamageType = iota // 普通伤害
	DamageFire                       // 火属性伤害
	DamageThunder                    // 雷属性伤害
)

func (d DamageType) String() string {
	switch d {
	case DamageNormal:
		return "普通"
	case DamageFire:
		return "火属性"
	case DamageThunder:
		return "雷属性"
	}
	return "未知"
}

// Damage 伤害数据
type Damage struct {
	From   *Player       `json:"from"`
	To     *Player       `json:"to"`
	Amount int           `json:"amount"`
	Type   DamageType    `json:"type"`
	Card   *CardInstance `json:"-"`
}

// ApplyDamage 应用伤害到目标玩家
// 对齐 noname: trigger(damageBefore) → HP -= amount → trigger(damageAfter) → 濒死检测
func (eng *Engine) ApplyDamage(damage *Damage) []*GameEvent {
	events := make([]*GameEvent, 0)

	if !damage.To.IsAlive() {
		return events
	}

	// === 铁索传导（在 damageBefore 之前触发） ===
	if (damage.Type == DamageFire || damage.Type == DamageThunder) && damage.To.Chained {
		events = append(events, eng.propagateChainDamage(damage)...)
	}

	// noname: damageBegin1 → damageBegin2 → damageBegin3 → damageBegin4 → damageBefore
	// 对齐 noname damage 事件链，供装备技能分阶段触发

	// damageBegin1 (古锭刀 guding_skill: 目标无手牌伤害+1)
	eng.fireDamageBegin(EventDamageBegin1, damage)
	// damageBegin2 (寒冰剑 hanbing_skill: 防止伤害改为弃牌)
	eng.fireDamageBegin(EventDamageBegin2, damage)
	// damageBegin3 (藤甲 tengjia2: 火伤+1)
	eng.fireDamageBegin(EventDamageBegin3, damage)
	// damageBegin4 (白银狮子 baiyin_skill: 伤害>1减为1)
	eng.fireDamageBegin(EventDamageBegin4, damage)

	// === Before 阶段：damageBefore ===
	beforeEvent := eng.NewEvent(EventDamageBefore).
		SetSource(damage.From).
		SetTarget(damage.To).
		SetCard(damage.Card).
		SetData("amount", damage.Amount).
		SetData("type", int(damage.Type))
	if damage.Card != nil {
		beforeEvent.SetData("card_name", damage.Card.Name)
		beforeEvent.SetData("card_suit", int(damage.Card.Suit))
	}
	eng.FireEvent(beforeEvent)
	events = append(events, beforeEvent)

	if beforeEvent.Cancelled {
		log.Printf("[Damage:BeforeCancelled] target=%s damage cancelled by trigger", damage.To.Name)
		return events
	}

	// === Content: 扣减体力 ===
	damage.To.HP -= damage.Amount
	log.Printf("[Damage:Apply] from=%s to=%s amount=%d type=%s hp=%d/%d",
		eng.safePlayerName(damage.From), damage.To.Name, damage.Amount,
		damage.Type.String(), damage.To.HP, damage.To.MaxHP)

	eng.AddLog("[伤害] %s受到%s %d点%s伤害 (HP: %d/%d)",
		damage.To.Name, eng.safePlayerName(damage.From), damage.Amount,
		damage.Type.String(), damage.To.HP, damage.To.MaxHP)

	// === End 阶段：damageEnd (damageAfter) ===
	endEvent := eng.NewEvent(EventDamageEnd).
		SetSource(damage.From).
		SetTarget(damage.To).
		SetCard(damage.Card).
		SetData("amount", damage.Amount).
		SetData("type", int(damage.Type))
	eng.FireEvent(endEvent)
	events = append(events, endEvent)

	// === 濒死检测 ===
	if damage.To.HP <= 0 {
		events = append(events, eng.handleDying(damage.To)...)
	}

	return events
}

// fireDamageBegin 触发伤害开始子阶段事件 (noname damageBegin1-4)
func (eng *Engine) fireDamageBegin(eventType EventType, damage *Damage) {
	event := eng.NewEvent(eventType).
		SetSource(damage.From).
		SetTarget(damage.To).
		SetCard(damage.Card).
		SetData("amount", damage.Amount).
		SetData("type", int(damage.Type)).
		SetData("num", damage.Amount) // noname: trigger.num 用于伤害增减
	if damage.Card != nil {
		event.SetData("card_name", damage.Card.Name)
	}
	eng.FireEvent(event)
	// noname: 技能可能修改 trigger.num（伤害值），需要同步回 damage.Amount
	if v, ok := event.Data["num"]; ok {
		if newNum, ok := v.(int); ok {
			damage.Amount = newNum
		}
	}
}

// safePlayerName 安全获取玩家名
func (eng *Engine) safePlayerName(p *Player) string {
	if p == nil {
		return "无来源"
	}
	return p.Name
}

// propagateChainDamage 铁索连环传导伤害
func (eng *Engine) propagateChainDamage(damage *Damage) []*GameEvent {
	events := make([]*GameEvent, 0)

	for _, p := range eng.Players {
		if p == damage.To || !p.Chained || !p.IsAlive() {
			continue
		}
		log.Printf("[ChainDamage:Propagate] from=%s to=%s amount=%d type=%s",
			damage.To.Name, p.Name, damage.Amount, damage.Type.String())

		chainDamage := &Damage{
			From:   damage.From,
			To:     p,
			Amount: damage.Amount,
			Type:   damage.Type,
			Card:   damage.Card,
		}

		subEvents := eng.ApplyDamage(chainDamage)
		events = append(events, subEvents...)
	}

	// 传导完成后，重置所有铁索
	for _, p := range eng.Players {
		p.Chained = false
	}

	return events
}

// ============================================================
// 濒死求桃系统
// 对齐 noname: player.dying() → 濒死事件 → 求桃循环 → 死亡结算
//
// noname dying 流程：
//   1. trigger("dying")                — 进入濒死状态
//   2. trigger("dyingBefore")          — 濒死结算前
//   3. if HP <= 0: trigger("askForPeach") — 求桃（当前回合开始逆时针，每人可以出桃）
//   4. if 无人出桃: trigger("dye")     — 死亡
//   5. trigger("dieAfter")             — 死亡后结算（弃牌/奖惩）
// ============================================================

// handleDying 处理濒死状态
func (eng *Engine) handleDying(target *Player) []*GameEvent {
	events := make([]*GameEvent, 0)

	log.Printf("[Dying:Start] player=%s hp=%d", target.Name, target.HP)

	// === step 1: trigger("dying") ===
	dyingEvent := eng.NewEvent(EventDying).SetTarget(target)
	eng.FireEvent(dyingEvent)
	events = append(events, dyingEvent)

	// 检查是否有技能在 dying event 中救了（如不屈）
	if target.HP > 0 {
		log.Printf("[Dying:Saved] player=%s saved during dying event hp=%d", target.Name, target.HP)
		return events
	}

	// === step 2: 求桃 ===
	// 从当前玩家开始，逆时针依次询问
	saved := eng.askForPeach(target)

	if saved {
		log.Printf("[Dying:Saved] player=%s saved by peach hp=%d", target.Name, target.HP)
		return events
	}

	// === step 3: 死亡 ===
	target.Alive = false
	target.Chained = false // noname: player.removeLink()
	target.TurnedOver = false

	// noname: 弃置所有牌（手牌+装备+判定区）
	for _, c := range target.HandCards {
		eng.DiscardPile = append(eng.DiscardPile, c)
	}
	target.HandCards = target.HandCards[:0]
	if target.EquipWeapon != nil {
		eng.DiscardPile = append(eng.DiscardPile, target.EquipWeapon)
		target.EquipWeapon = nil
	}
	if target.EquipArmor != nil {
		eng.DiscardPile = append(eng.DiscardPile, target.EquipArmor)
		target.EquipArmor = nil
	}
	if target.EquipPlusHorse != nil {
		eng.DiscardPile = append(eng.DiscardPile, target.EquipPlusHorse)
		target.EquipPlusHorse = nil
	}
	if target.EquipMinusHorse != nil {
		eng.DiscardPile = append(eng.DiscardPile, target.EquipMinusHorse)
		target.EquipMinusHorse = nil
	}
	for _, c := range target.JudgeArea {
		eng.DiscardPile = append(eng.DiscardPile, c)
	}
	target.JudgeArea = target.JudgeArea[:0]

	// noname: clear marks
	target.Marks = make(map[string]int)

	log.Printf("[Death:Trigger] player=%s is dead role=%s", target.Name, target.Role.String())
	eng.AddLog("[阵亡] %s (%s) 阵亡，弃置所有牌", target.Name, target.Role.String())

	// 触发死亡事件
	deathEvent := eng.NewEvent(EventDeath).SetTarget(target)
	eng.FireEvent(deathEvent)
	events = append(events, deathEvent)

	// === 奖惩结算 ===
	eng.handleDeathReward(target)
	events = append(events, deathEvent)

	return events
}

// askForPeach 求桃循环
// 对齐 noname: 从当前回合玩家开始，逆时针依次询问，每人可以使用桃
func (eng *Engine) askForPeach(target *Player) bool {
	// 简化处理：AI 玩家自动判断是否出桃救队友
	isAIPrompt := true // 标记这是濒死求桃

	// 从当前回合玩家开始
	startIdx := eng.CurrentTurn
	total := len(eng.Players)

	for i := 0; i < total; i++ {
		idx := (startIdx + i) % total
		p := eng.Players[idx]

		if !p.IsAlive() || p == target {
			continue
		}

		// 判断是否愿意救
		shouldSave := eng.shouldSavePlayer(p, target)

		if shouldSave {
			// 寻找桃或酒（noname: 桃 savable=true, 酒 savable=true）
			hasSaving := false
			savingCard := (*CardInstance)(nil)
			for _, c := range p.HandCards {
				if c.Def.Subtype == SubtypeTao {
					p.RemoveCard(c.ID)
					eng.DiscardCard(c)
					hasSaving = true
					savingCard = c
					break
				}
			}
			// 酒救急（只能用酒救自己）
			if !hasSaving && p == target {
				for _, c := range p.HandCards {
					if c.Def.Subtype == SubtypeJiu {
						p.RemoveCard(c.ID)
						eng.DiscardCard(c)
						hasSaving = true
						savingCard = c
						break
					}
				}
			}
			if hasSaving && savingCard != nil {
				log.Printf("[Dying:Saved] player=%s saved target=%s with %s", p.Name, target.Name, savingCard.Name)
				eng.AddLog("[求桃] %s 使用 %s 救活了 %s", p.Name, savingCard.String(), target.Name)
				eng.RecoverHP(target, 1)
				if target.HP > 0 {
					_ = isAIPrompt
					return true
				}
			}
		}
	}

	return false
}

// shouldSavePlayer 判断是否应该救这个玩家
func (eng *Engine) shouldSavePlayer(saver, target *Player) bool {
	// 自己 → 一定救
	if saver == target {
		return true
	}

	// 队友互救
	switch saver.Role {
	case RoleZhuGong:
		return target.Role == RoleZhongChen // 主公救忠臣
	case RoleZhongChen:
		return target.Role == RoleZhuGong // 忠臣救主公
	case RoleFanZei:
		return target.Role == RoleFanZei // 反贼互救
	case RoleNeiJian:
		// 内奸看情况，可能救主公
		return target.Role == RoleZhuGong && len(eng.AlivePlayers()) <= 3
	}
	return false
}

// handleDeathReward 死亡奖惩结算
// 对齐 noname: 反贼死亡 → 杀死者摸三张牌；忠臣死亡 → 主公弃所有牌
func (eng *Engine) handleDeathReward(dead *Player) {
	switch dead.Role {
	case RoleFanZei:
		// 反贼死亡：找出杀死他的人，摸三张牌
		// 简化：让主公摸三张
		for _, p := range eng.Players {
			if p.Role == RoleZhuGong && p.IsAlive() {
				cards := eng.DrawCards(3)
				for _, c := range cards {
					p.AddCard(c)
				}
				log.Printf("[DeathReward:Fanzei] zhugong=%s draws 3 cards for killing fanzei=%s", p.Name, dead.Name)
				eng.AddLog("[奖惩] 反贼%s阵亡，主公%s摸3张牌", dead.Name, p.Name)
				break
			}
		}

	case RoleZhongChen:
		// 忠臣死亡：主公弃所有牌
		for _, p := range eng.Players {
			if p.Role == RoleZhuGong && p.IsAlive() {
				for _, c := range p.HandCards {
					eng.DiscardCard(c)
				}
				p.HandCards = p.HandCards[:0]
				log.Printf("[DeathReward:Zhongchen] zhugong=%s discards all cards", p.Name)
				eng.AddLog("[奖惩] 忠臣%s阵亡，主公%s弃置所有牌", dead.Name, p.Name)
				break
			}
		}

	case RoleZhuGong:
		// 主公死亡 → 游戏结束，已在 CheckWinCondition 中处理
		eng.AddLog("[阵亡] 主公%s阵亡，游戏结束", dead.Name)
	}
}

// ============================================================
// 回复系统
// ============================================================

// RecoverHP 回复体力
// 对齐 noname: recover 触发 recover 事件
func (eng *Engine) RecoverHP(player *Player, amount int) {
	if !player.IsAlive() {
		return
	}

	oldHP := player.HP
	player.HP += amount
	if player.HP > player.MaxHP {
		player.HP = player.MaxHP
	}
	actual := player.HP - oldHP

	log.Printf("[Recover:Apply] player=%s amount=%d hp=%d/%d",
		player.Name, actual, player.HP, player.MaxHP)

	event := eng.NewEvent(EventRecover).
		SetTarget(player).
		SetData("amount", actual)
	eng.FireEvent(event)
}
