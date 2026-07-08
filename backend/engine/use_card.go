package engine

import "log"

// ============================================================
// UseCardToTarget — 通用卡牌目标结算（对齐 noname useCard step 6-12）
//
// noname 模型:
//   useCard step 6 → useCardToPlayer (每个目标 Before 触发)
//   useCard step 7 → useCardToTarget (每个目标 After 触发)
//   useCard step 9 → useCardToPlayered (每个目标 响应后触发)
//   useCard step 12 → card.content (卡牌效果执行)
//
// 每个目标独立结算，装备技能（八卦阵/仁王盾）通过监听 useCardToPlayer 触发。
// 人类玩家通过 Prompt 选择是否响应（出闪/出杀）。
//
// UseCardToTarget 接收一个 respondFn，用于判断目标是否响应成功。
// respondFn 返回 true 表示响应成功（如出闪挡住了杀），false 表示未响应。
// ============================================================

// UseCardConfig 卡牌使用配置
type UseCardConfig struct {
	Source   *Player
	Targets  []*Player
	Card     *CardInstance
	CardName string // 卡牌名（用于事件数据）

	// 目标需要响应什么（如 "闪"、"杀"）
	RespondPrompt string // 提示文本，如 "请打出一张闪响应杀"
	RespondFilter func(player *Player) bool // 检查玩家是否有可响应的牌

	// 目标响应成功后的回调
	OnResponded func(target *Player, event *GameEvent)
	// 目标未响应后的回调
	OnNotResponded func(target *Player, event *GameEvent)

	// 是否为 AOE（南蛮/万箭/桃园），需要从使用者开始逆时针结算
	AOE bool
	// 是否反向结算（南蛮/万箭）
	ReverseOrder bool

	// 是否能被无懈可击抵消（单体锦囊）
	CanBeNegated bool
	// 无懈可击抵消后的回调
	OnNegated func(event *GameEvent)

	// 卡牌实际效果（对所有目标执行，在每个目标独立结算后）
	ContentFn func(event *GameEvent)
}

// ExecuteUseCard 执行卡牌使用（对齐 noname useCard 事件链）
// 返回是否被无懈可击抵消了
func (eng *Engine) ExecuteUseCard(config *UseCardConfig) bool {
	if config.Source == nil || config.Card == nil {
		return false
	}

	targets := config.Targets
	if len(targets) == 0 {
		return false
	}

	// === 无懈可击检查（仅单体锦囊） ===
	if config.CanBeNegated && len(targets) == 1 {
		if eng.CheckWuxie(config.Source, targets, config.Card) {
			if config.OnNegated != nil {
				// 创建被抵消事件
				negatedEvent := eng.NewEvent(EventNeutralized).
					SetSource(config.Source).
					SetCard(config.Card).
					SetTargets(targets)
				config.OnNegated(negatedEvent)
			}
			return true
		}
	}

	// === 按座位排序（AOE 从使用者开始逆时针） ===
	orderedTargets := make([]*Player, len(targets))
	copy(orderedTargets, targets)

	// === 每个目标独立结算 ===
	for _, target := range orderedTargets {
		if !target.IsAlive() {
			continue
		}

		// noname step 6: useCardToPlayer — Before 阶段（装备技能触发）
		toPlayerEvent := eng.NewEvent(EventUseCardToPlayer).
			SetSource(config.Source).
			SetTarget(target).
			SetCard(config.Card).
			SetData("card_name", config.CardName)
		eng.FireEvent(toPlayerEvent)

		if toPlayerEvent.Cancelled {
			continue // 目标被保护（如仁王盾）
		}

		// 目标响应阶段
		responded := false

		// 如果目标需要响应（出闪/出杀等）
		if config.RespondFilter != nil && config.RespondFilter(target) {
			if eng.IsAIControlled {
				// AI 自动响应：直接检查手牌
				responded = eng.aiAutoRespond(target, config)
			} else {
				// 人类玩家：通过 Prompt 等待
				responded = eng.humanRespond(target, config)
			}
		}

		respondEvent := eng.NewEvent(EventUseCard).
			SetSource(config.Source).
			SetTarget(target).
			SetCard(config.Card).
			SetData("card_name", config.CardName).
			SetData("responded", responded)

		if responded {
			if config.OnResponded != nil {
				config.OnResponded(target, respondEvent)
			}
		} else {
			if config.OnNotResponded != nil {
				config.OnNotResponded(target, respondEvent)
			}
		}

		// noname step 9: useCardToPlayered — After 阶段（装备技能后续触发）
		eng.FireEvent(eng.NewEvent(EventUseCardToPlayered).
			SetSource(config.Source).
			SetTarget(target).
			SetCard(config.Card).
			SetData("card_name", config.CardName).
			SetData("responded", responded))
	}

	return false
}

// CheckWuxie 检查是否有玩家使用无懈可击抵消（公开方法）
// 对齐 noname: trigger.neutralize() → trigger("eventNeutralized") → chooseToUse(wuxie) 链
//
// noname 流程:
//   1. 锦囊使用 → 创建 chooseToUse(wuxie) 事件压栈
//   2. 有人打无懈 → trigger.neutralize() → 再创建 chooseToUse(wuxie) 事件（反无懈）
//   3. 事件栈 LIFO: 奇数层抵消、偶数层生效
//
// Go 实现: 同步递归 + 事件触发
//   - AI: 自动遍历玩家判断是否出无懈
//   - 人类: 通过 WaitForPrompt（前端对接后启用）
func (eng *Engine) CheckWuxie(source *Player, targets []*Player, card *CardInstance) bool {
	return eng.checkWuxieRecursive(source, targets, card, source, 0)
}

// checkWuxieRecursive 无懈链递归
// depth: 0=抵消锦囊, 1=反无懈第一层, 2=反无懈第二层...
// 奇数层(depth%2==0) → 想抵消锦囊的人
// 偶数层(depth%2==1) → 想保护锦囊的人（反无懈）
func (eng *Engine) checkWuxieRecursive(negatorSource *Player, targets []*Player, card *CardInstance, originalSource *Player, depth int) bool {
	if depth > 10 {
		return false // 防止无限递归
	}

	for _, p := range eng.Players {
		if !p.IsAlive() || p == negatorSource {
			continue
		}

		// 判断是否愿意出无懈
		wants := false
		if depth == 0 {
			// 抵消锦囊：自己是目标 或 队友被敌方陷害
			wants = eng.wouldNegateTrick(p, negatorSource, targets, card)
		} else {
			// 反无懈：和原始锦囊使用者同阵营 → 帮他保护锦囊
			wants = eng.isSameCamp(p, originalSource)
		}
		if !wants {
			continue
		}

		// 寻找无懈可击
		for _, c := range p.HandCards {
			if c.Def.Name == "无懈可击" {
				p.RemoveCard(c.ID)
				eng.DiscardCard(c)
				eng.AddLog("[无懈] %s 打出 %s", p.Name, c.String())

				// noname: trigger("eventNeutralized") — 其他人可以反无懈
				neutralizedEvent := eng.NewEvent(EventNeutralized).
					SetSource(p).SetCard(c).
					SetData("negated_card", card.Name).SetData("depth", depth)
				eng.FireEvent(neutralizedEvent)

				// 递归检查反无懈
				cancelled := eng.checkWuxieRecursive(p, nil, nil, originalSource, depth+1)
				if cancelled {
					eng.AddLog("[无懈] %s 的无懈被反抵消", p.Name)
					continue // 这张无懈被反了，继续找下一张
				}

				if depth == 0 {
					eng.AddLog("[无懈] %s 抵消了 %s 的 %s", p.Name, negatorSource.Name, card.Name)
				} else {
					eng.AddLog("[无懈] %s 反抵消了 %s 的无懈", p.Name, negatorSource.Name)
				}
				return true
			}
		}
	}
	return false
}

// wouldNegateTrick 判断玩家是否愿意无懈一个锦囊
func (eng *Engine) wouldNegateTrick(player, source *Player, targets []*Player, card *CardInstance) bool {
	for _, t := range targets {
		if t == player {
			return true // 自己是被害目标
		}
	}
	if card.Name == "南蛮入侵" || card.Name == "万箭齐发" {
		return !eng.isSameCamp(player, source)
	}
	for _, t := range targets {
		if eng.isSameCamp(player, t) && !eng.isSameCamp(player, source) {
			return true // 队友被敌方陷害
		}
	}
	return false
}

func (eng *Engine) isSameCamp(a, b *Player) bool {
	if a.Role == b.Role {
		return true
	}
	if a.Role == RoleZhuGong && b.Role == RoleZhongChen {
		return true
	}
	if a.Role == RoleZhongChen && b.Role == RoleZhuGong {
		return true
	}
	if a.Role == RoleFanZei && b.Role == RoleFanZei {
		return true
	}
	return false
}

// aiAutoRespond AI 自动响应（出闪/出杀）
func (eng *Engine) aiAutoRespond(target *Player, config *UseCardConfig) bool {
	if config.RespondFilter == nil || !config.RespondFilter(target) {
		return false
	}
	// 遍历手牌找匹配的牌
	for _, hc := range target.HandCards {
		if eng.isRespondCard(hc, config) {
			target.RemoveCard(hc.ID)
			eng.DiscardCard(hc)
			log.Printf("[AIRespond] %s responded to %s with %s%s%d", target.Name, config.CardName, hc.Suit, hc.Name, hc.Number)
			return true
		}
	}
	// 丈八蛇矛: 2张手牌当杀
	if config.CardName == "南蛮入侵" && target.Marks["zhangba"] > 0 && len(target.HandCards) >= 2 {
		for i := 0; i < 2; i++ {
			c := target.HandCards[len(target.HandCards)-1]
			target.RemoveCard(c.ID)
			eng.DiscardCard(c)
		}
		log.Printf("[AIRespond] %s responded to 南蛮 with 丈八蛇矛(2 cards)", target.Name)
		return true
	}
	return false
}

// isRespondCard 判断一张牌是否可用于响应
func (eng *Engine) isRespondCard(card *CardInstance, config *UseCardConfig) bool {
	if config.CardName == "杀" {
		return card.Def.Subtype == SubtypeShan
	}
	if config.CardName == "南蛮入侵" {
		return card.Def.Subtype == SubtypeSha
	}
	if config.CardName == "万箭齐发" {
		return card.Def.Subtype == SubtypeShan
	}
	return false
}

// humanRespond 人类玩家响应（通过 Prompt）
func (eng *Engine) humanRespond(target *Player, config *UseCardConfig) bool {
	// 设置 prompt 等待人类选择
	promptType := "respond"
	eng.SetPrompt(target.ID, promptType, config.RespondPrompt, 0, 1)
	resp := eng.WaitForPrompt()
	eng.ClearPrompt()

	if resp.Cancel || len(resp.CardIDs) == 0 {
		return false
	}

	// 移除响应的牌
	for _, cid := range resp.CardIDs {
		card := target.RemoveCard(cid)
		if card != nil {
			eng.DiscardCard(card)
		}
	}
	return true
}
