package engine

import "fmt"

// ============================================================
// 卡牌数据定义
// 参考 noname card/standard.js 和 library/element/card.js
// ============================================================

// CardType 卡牌大类
type CardType int

const (
	TypeBasic  CardType = iota // 基本牌
	TypeTrick                  // 锦囊牌
	TypeEquip                  // 装备牌
)

func (t CardType) String() string {
	switch t {
	case TypeBasic:
		return "基本牌"
	case TypeTrick:
		return "锦囊牌"
	case TypeEquip:
		return "装备牌"
	}
	return "未知"
}

// CardSubtype 卡牌子类型
type CardSubtype string

const (
	// 基本牌
	SubtypeSha  CardSubtype = "sha"  // 杀
	SubtypeShan CardSubtype = "shan" // 闪
	SubtypeTao  CardSubtype = "tao"  // 桃
	SubtypeJiu  CardSubtype = "jiu"  // 酒

	// 锦囊牌 - 非延时
	SubtypeTrickInstant CardSubtype = "instant" // 非延时锦囊

	// 锦囊牌 - 延时
	SubtypeTrickDelayed CardSubtype = "delayed" // 延时锦囊

	// 装备牌
	SubtypeWeapon    CardSubtype = "weapon"     // 武器
	SubtypeArmor     CardSubtype = "armor"      // 防具
	SubtypePlusHorse  CardSubtype = "plus_horse"  // +1马
	SubtypeMinusHorse CardSubtype = "minus_horse" // -1马
	SubtypeTreasure  CardSubtype = "treasure"   // 宝物
)

// CardSuit 花色
type CardSuit int

const (
	SuitSpade   CardSuit = iota // ♠ 黑桃
	SuitHeart                    // ♥ 红桃
	SuitClub                     // ♣ 梅花
	SuitDiamond                  // ♦ 方块
	SuitNone                     // 无花色
)

func (s CardSuit) String() string {
	switch s {
	case SuitSpade:
		return "♠"
	case SuitHeart:
		return "♥"
	case SuitClub:
		return "♣"
	case SuitDiamond:
		return "♦"
	case SuitNone:
		return ""
	}
	return "?"
}

func (s CardSuit) Color() string {
	switch s {
	case SuitSpade, SuitClub:
		return "black"
	case SuitHeart, SuitDiamond:
		return "red"
	}
	return "none"
}

// CardDef 卡牌定义（模板）
type CardDef struct {
	Name        string      `json:"name"`         // 牌名
	Type        CardType    `json:"type"`          // 大类
	Subtype     CardSubtype `json:"subtype"`       // 子类型
	Description string      `json:"description"`   // 描述

	AttackRange int `json:"attack_range"` // 攻击范围（仅武器）

	// 使用条件
	IsDelayedTrick bool `json:"is_delayed_trick"` // 是否为延时锦囊

	// 每回合限制
	OncePerRound bool `json:"once_per_round"` // 每回合限一次

	// 是否需要对其他目标使用（不能对自己使用）
	NeedsOtherTarget bool `json:"needs_other_target"`
}

// CardInstance 卡牌实例（牌堆中的一张具体牌）
type CardInstance struct {
	ID     int      `json:"id"`
	Def    *CardDef `json:"-"`
	Name   string   `json:"name"`
	Type   CardType `json:"type"`
	Suit   CardSuit `json:"suit"`
	Number int      `json:"number"` // 点数 1-13
}

func (c *CardInstance) String() string {
	return fmt.Sprintf("%s%d%s", c.Suit.String(), c.Number, c.Name)
}

// IsRed 是否为红色牌
func (c *CardInstance) IsRed() bool {
	return c.Suit.Color() == "red"
}

// IsBlack 是否为黑色牌
func (c *CardInstance) IsBlack() bool {
	return c.Suit.Color() == "black"
}
