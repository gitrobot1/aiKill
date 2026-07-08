package engine

import (
	"log"
	"math/rand"
)

// ============================================================
// 玩家数据模型
// 参考 noname library/element/player.js
// ============================================================

// Role 身份
type Role int

const (
	RoleZhuGong Role = iota // 主公
	RoleZhongChen           // 忠臣
	RoleFanZei              // 反贼
	RoleNeiJian             // 内奸
)

func (r Role) String() string {
	switch r {
	case RoleZhuGong:
		return "主公"
	case RoleZhongChen:
		return "忠臣"
	case RoleFanZei:
		return "反贼"
	case RoleNeiJian:
		return "内奸"
	default:
		return "未知"
	}
}

// Gender 性别
type Gender int

const (
	GenderMale   Gender = iota
	GenderFemale
)

func (g Gender) String() string {
	if g == GenderFemale {
		return "女"
	}
	return "男"
}

// Player 玩家数据模型（纯数据结构，无渲染逻辑）
type Player struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Seat     int    `json:"seat"` // 座位号 0-7
	Role     Role   `json:"role"`
	Gender   Gender `json:"gender"`

	HP    int `json:"hp"`
	MaxHP int `json:"max_hp"`

	// 手牌
	HandCards []*CardInstance `json:"hand_cards"`

	// 装备区
	EquipWeapon   *CardInstance `json:"equip_weapon"`
	EquipArmor    *CardInstance `json:"equip_armor"`
	EquipPlusHorse  *CardInstance `json:"equip_plus_horse"`
	EquipMinusHorse *CardInstance `json:"equip_minus_horse"`
	EquipTreasure *CardInstance `json:"equip_treasure"`

	// 判定区（延时锦囊：乐不思蜀/兵粮寸断/闪电）
	JudgeArea []*CardInstance `json:"judge_area"`

	// 武将技能列表
	Skills []string `json:"skills"`

	// 状态标记
	Alive        bool `json:"alive"`
	TurnedOver   bool `json:"turned_over"`   // 翻面（跳过下回合）
	PhaseSkipped bool `json:"phase_skipped"` // 翻面导致跳过回合标记
	Chained      bool `json:"chained"`       // 铁索连环状态

	// 每回合限制
	ShaUsed       bool `json:"sha_used"`        // 本回合是否已使用杀（默认每回合一次）
	ShaUsedCount  int  `json:"sha_used_count"`  // 本回合使用杀的次数
	JiuUsed       bool `json:"jiu_used"`        // 本回合是否使用过酒

	// 标记（用于技能状态）
	Marks map[string]int `json:"marks"`
}

// NewPlayer 创建新玩家
func NewPlayer(id int, name string, seat int) *Player {
	gender := GenderMale
	if rand.Intn(2) == 0 {
		gender = GenderFemale
	}
	return &Player{
		ID:        id,
		Name:      name,
		Seat:      seat,
		Gender:    gender,
		HP:        4,
		MaxHP:     4,
		HandCards: make([]*CardInstance, 0),
		JudgeArea: make([]*CardInstance, 0),
		Skills:    make([]string, 0),
		Alive:     true,
		Marks:     make(map[string]int),
	}
}

// IsAlive 是否存活
func (p *Player) IsAlive() bool {
	return p.Alive && p.HP > 0
}

// IsWounded 是否受伤
func (p *Player) IsWounded() bool {
	return p.HP < p.MaxHP
}

// IsDying 是否濒死 (noname: player.isDying())
func (p *Player) IsDying() bool {
	return p.Alive && p.HP <= 0
}

// HandCount 手牌数量
func (p *Player) HandCount() int {
	return len(p.HandCards)
}

// AttackRange 攻击范围（基础1 + 武器修正）
func (p *Player) AttackRange() int {
	r := 1
	if p.EquipWeapon != nil && p.EquipWeapon.Def != nil {
		r = p.EquipWeapon.Def.AttackRange
	}
	return r
}

// HasSkill 是否拥有指定技能
func (p *Player) HasSkill(name string) bool {
	for _, s := range p.Skills {
		if s == name {
			return true
		}
	}
	return false
}

// AddCard 添加手牌
func (p *Player) AddCard(card *CardInstance) {
	p.HandCards = append(p.HandCards, card)
}

// RemoveCard 移除手牌
func (p *Player) RemoveCard(cardID int) *CardInstance {
	for i, c := range p.HandCards {
		if c.ID == cardID {
			p.HandCards = append(p.HandCards[:i], p.HandCards[i+1:]...)
			return c
		}
	}
	log.Printf("[Player:RemoveCard] card not found, cardID=%d handCount=%d", cardID, len(p.HandCards))
	for _, c := range p.HandCards {
		log.Printf("[Player:RemoveCard]   hand: id=%d name=%s", c.ID, c.Name)
	}
	return nil
}

// EquipCard 装备牌
func (p *Player) EquipCard(card *CardInstance) {
	switch card.Def.Subtype {
	case SubtypeWeapon:
		if p.EquipWeapon != nil {
			p.HandCards = append(p.HandCards, p.EquipWeapon)
		}
		p.EquipWeapon = card
	case SubtypeArmor:
		if p.EquipArmor != nil {
			p.HandCards = append(p.HandCards, p.EquipArmor)
		}
		p.EquipArmor = card
	case SubtypePlusHorse:
		if p.EquipPlusHorse != nil {
			p.HandCards = append(p.HandCards, p.EquipPlusHorse)
		}
		p.EquipPlusHorse = card
	case SubtypeMinusHorse:
		if p.EquipMinusHorse != nil {
			p.HandCards = append(p.HandCards, p.EquipMinusHorse)
		}
		p.EquipMinusHorse = card
	case SubtypeTreasure:
		if p.EquipTreasure != nil {
			p.HandCards = append(p.HandCards, p.EquipTreasure)
		}
		p.EquipTreasure = card
	}
}

// ClearRoundState 重置回合内状态
func (p *Player) ClearRoundState() {
	p.ShaUsed = false
	p.ShaUsedCount = 0
	p.JiuUsed = false
}

// HasJudgeCard 判定区是否有指定类型的延时锦囊
func (p *Player) HasJudgeCard(cardName string) bool {
	for _, c := range p.JudgeArea {
		if c.Def.Name == cardName {
			return true
		}
	}
	return false
}

// RemoveJudgeCard 移除判定区中指定名称的牌
func (p *Player) RemoveJudgeCard(cardName string) *CardInstance {
	for i, c := range p.JudgeArea {
		if c.Def.Name == cardName {
			p.JudgeArea = append(p.JudgeArea[:i], p.JudgeArea[i+1:]...)
			return c
		}
	}
	return nil
}
