package card

import (
	"aiKill/backend/engine"
	"log"
	"sort"
)

// ============================================================
// 卡牌注册表
// 使用 engine 包中定义的 CardDef, CardType, CardSubtype 等类型
// 参考 noname card/standard.js
// ============================================================

// CardEffect 卡牌效果执行函数
// engine: 游戏引擎引用
// source: 打出此牌的玩家
// targets: 目标玩家列表
// card: 使用的卡牌实例
// 返回执行的事件列表
type CardEffect func(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) []*engine.GameEvent

// CardDefExt 扩展卡牌定义（包含效果和校验）
type CardDefExt struct {
	engine.CardDef
	// 校验能否使用
	CanUse func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) bool
	// 过滤可选目标（返回可以通过此牌指定的目标列表）
	FilterTargets func(eng *engine.Engine, player *engine.Player, card *engine.CardInstance) []*engine.Player
	// 所需最少目标数（-1表示不需要选目标）
	MinTargets int
	// 所需最多目标数
	MaxTargets int
	// 效果执行
	Effect CardEffect
	// 能否被无懈可击抵消
	CanBeNegated bool
}

// Registry 卡牌注册表
type Registry struct {
	cards map[string]*CardDefExt
}

// NewRegistry 创建卡牌注册表
func NewRegistry() *Registry {
	r := &Registry{
		cards: make(map[string]*CardDefExt),
	}
	r.registerAll()
	return r
}

// Register 注册卡牌定义
func (r *Registry) Register(card *CardDefExt) {
	r.cards[card.Name] = card
	log.Printf("[Card:Register] name=%s type=%d", card.Name, card.Type)
}

// Get 获取卡牌定义
func (r *Registry) Get(name string) *engine.CardDef {
	if c, ok := r.cards[name]; ok {
		return &c.CardDef
	}
	return nil
}

// GetExt 获取扩展定义（包含效果）
func (r *Registry) GetExt(name string) *CardDefExt {
	return r.cards[name]
}

// GetCardExtInfo 获取卡牌扩展信息（实现 engine.CardExtGetter 接口）
func (r *Registry) GetCardExtInfo(name string) *engine.CardExtInfo {
	ext := r.cards[name]
	if ext == nil {
		return nil
	}
	return &engine.CardExtInfo{
		MinTargets:  ext.MinTargets,
		NeedsTarget: ext.MinTargets > 0, // MinTargets>0 表示需要选目标
	}
}

// List 列出所有卡牌名
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.cards))
	for name := range r.cards {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// CanTarget 判断玩家是否可将此牌对目标使用
func (r *Registry) CanTarget(cardName string, eng *engine.Engine, player *engine.Player, target *engine.Player) bool {
	ext := r.GetExt(cardName)
	if ext == nil {
		return false
	}
	if ext.FilterTargets != nil {
		targets := ext.FilterTargets(eng, player, &engine.CardInstance{Def: &ext.CardDef})
		for _, t := range targets {
			if t == target {
				return true
			}
		}
		return false
	}
	return true
}

// GetRegistryForTest 测试辅助：获取全局注册表
var globalTestRegistry *Registry

func GetRegistryForTest() *Registry {
	if globalTestRegistry == nil {
		globalTestRegistry = NewRegistry()
	}
	return globalTestRegistry
}
// checkWuxie 桥接到引擎的无懈检查（实现在 engine/use_card.go）
func (r *Registry) checkWuxie(eng *engine.Engine, source *engine.Player, targets []*engine.Player, card *engine.CardInstance) bool {
	return eng.CheckWuxie(source, targets, card)
}

// consumeShaOrZhangba 使用杀（支持丈八蛇矛2牌当杀）
// 返回 true 表示成功打出了杀
func consumeShaOrZhangba(eng *engine.Engine, player *engine.Player) bool {
	for _, c := range player.HandCards {
		if c.Def.Subtype == engine.SubtypeSha {
			player.RemoveCard(c.ID); eng.DiscardCard(c)
			return true
		}
	}
	// 丈八蛇矛: 2张手牌当杀
	if player.Marks["zhangba"] > 0 && len(player.HandCards) >= 2 {
		for i := 0; i < 2; i++ {
			c := player.HandCards[len(player.HandCards)-1]
			player.RemoveCard(c.ID); eng.DiscardCard(c)
		}
		return true
	}
	return false
}

// ============================================================
// 公共辅助函数
// ============================================================

// isAliveAndNotSelf 检查目标是否存活且不是自己
func isAliveAndNotSelf(target, self *engine.Player) bool {
	return target.IsAlive() && target != self
}

// alivePlayersExcept 返回所有存活玩家（排除指定玩家）
func alivePlayersExcept(eng *engine.Engine, exclude *engine.Player) []*engine.Player {
	result := make([]*engine.Player, 0)
	for _, p := range eng.Players {
		if p.IsAlive() && p != exclude {
			result = append(result, p)
		}
	}
	return result
}

// sortPlayersBySeatDistance 按座位距离排序（从 source 开始逆时针）
func sortPlayersBySeatDistance(eng *engine.Engine, source *engine.Player, targets []*engine.Player) []*engine.Player {
	sort.Slice(targets, func(i, j int) bool {
		di := seatDistAway(source.Seat, targets[i].Seat, len(eng.Players))
		dj := seatDistAway(source.Seat, targets[j].Seat, len(eng.Players))
		return di < dj
	})
	return targets
}

// seatDistAway 计算逆时针距离
func seatDistAway(from, to, total int) int {
	dist := (to - from + total) % total
	if dist == 0 {
		dist = total // 自己就是最后一个
	}
	return dist
}

// filterInRange 过滤在攻击范围内的目标
func filterInRange(eng *engine.Engine, player *engine.Player) []*engine.Player {
	result := make([]*engine.Player, 0)
	for _, p := range eng.Players {
		if p.IsAlive() && p != player && player.InAttackRange(p, eng.Players) {
			result = append(result, p)
		}
	}
	return result
}

// filterInDistance 过滤在距离内的目标
func filterInDistance(eng *engine.Engine, player *engine.Player, maxDist int) []*engine.Player {
	result := make([]*engine.Player, 0)
	for _, p := range eng.Players {
		if p.IsAlive() && p != player {
			dist := player.DistanceTo(p, eng.Players)
			if dist <= maxDist {
				result = append(result, p)
			}
		}
	}
	return result
}
