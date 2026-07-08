// Package test 沙盒测试系统
// 可 JSON 序列化的场景配置 + 精确初始化游戏 + 场景存取 API
package test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"aiKill/backend/card"
	"aiKill/backend/engine"
	"aiKill/backend/skill"
)

// ============================================================
// SandboxConfig — 完整 JSON 可序列化场景配置
// ============================================================

type SandboxConfig struct {
	Name    string       `json:"name"`
	Version int          `json:"version"`
	Seats   []SeatConfig `json:"seats"`
}

type SeatConfig struct {
	Seat       int        `json:"seat"`
	Name       string     `json:"name"`
	Character  string     `json:"character"` // 武将名（暂用名称）
	HP         int        `json:"hp"`
	MaxHP      int        `json:"max_hp"`
	Role       string     `json:"role"` // 主公/忠臣/反贼/内奸
	Skills     []string   `json:"skills,omitempty"`
	HandCards  []CardSpec `json:"hand_cards,omitempty"`
	Weapon     *CardSpec  `json:"weapon,omitempty"`
	Armor      *CardSpec  `json:"armor,omitempty"`
	PlusHorse  *CardSpec  `json:"plus_horse,omitempty"`
	MinusHorse *CardSpec  `json:"minus_horse,omitempty"`
	IsAI       bool       `json:"is_ai"`
}

type CardSpec struct {
	Name   string `json:"name"`   // 牌名：杀/闪/桃/酒/诸葛连弩/...
	Suit   string `json:"suit"`   // ♠/♥/♣/♦
	Number int    `json:"number"` // 点数 1-13
}

// ============================================================
// 游戏初始化
// ============================================================

// NewSandboxEngine 根据沙盒配置创建完整游戏引擎
func NewSandboxEngine(cfg SandboxConfig) (*engine.Engine, *card.Registry, *skill.Registry, error) {
	cardReg := card.NewRegistry()
	skillReg := skill.NewRegistry()
	eng := engine.NewEngine(cardReg, skillReg)

	// 创建玩家
	for _, sc := range cfg.Seats {
		name := sc.Name
		if name == "" {
			name = fmt.Sprintf("P%d", sc.Seat+1)
		}
		p := engine.NewPlayer(len(eng.Players)+1, name, sc.Seat)

		if sc.HP > 0 {
			p.HP = sc.HP
		}
		if sc.MaxHP > 0 {
			p.MaxHP = sc.MaxHP
		}

		switch sc.Role {
		case "主公":
			p.Role = engine.RoleZhuGong
		case "忠臣":
			p.Role = engine.RoleZhongChen
		case "反贼":
			p.Role = engine.RoleFanZei
		case "内奸":
			p.Role = engine.RoleNeiJian
		}

		p.Skills = append(p.Skills, sc.Skills...)
		eng.AddPlayer(p)
	}

	// 构建牌堆
	eng.BuildDeck()

	// 从牌堆中扣除指定卡牌
	for _, sc := range cfg.Seats {
		p := eng.FindPlayerByName(sc.Name)
		if p == nil {
			continue
		}

		// 分配手牌
		for _, cs := range sc.HandCards {
			card := findCard(eng, cs.Name, cs.Suit, cs.Number)
			if card != nil {
				p.AddCard(card)
			}
		}

		// 分配装备
		if sc.Weapon != nil {
			card := findCard(eng, sc.Weapon.Name, sc.Weapon.Suit, sc.Weapon.Number)
			if card != nil {
				p.EquipWeapon = card
			}
		}
		if sc.Armor != nil {
			card := findCard(eng, sc.Armor.Name, sc.Armor.Suit, sc.Armor.Number)
			if card != nil {
				p.EquipArmor = card
			}
		}
		if sc.PlusHorse != nil {
			card := findCard(eng, sc.PlusHorse.Name, sc.PlusHorse.Suit, sc.PlusHorse.Number)
			if card != nil {
				p.EquipPlusHorse = card
			}
		}
		if sc.MinusHorse != nil {
			card := findCard(eng, sc.MinusHorse.Name, sc.MinusHorse.Suit, sc.MinusHorse.Number)
			if card != nil {
				p.EquipMinusHorse = card
			}
		}

		// 注册技能触发器
		for _, skillName := range sc.Skills {
			spec := skillReg.Get(skillName)
			if spec != nil {
				eng.RegisterSkillSpec(p, spec)
			}
		}

		// 注册装备技能
		cardReg.RegisterEquipmentSkills(eng, p)
	}

	// 未分配手牌的座位：从牌堆发4张
	for _, p := range eng.Players {
		if len(p.HandCards) == 0 {
			cards := eng.DrawCards(4)
			for _, c := range cards {
				p.AddCard(c)
			}
		}
	}

	eng.Started = true
	return eng, cardReg, skillReg, nil
}

// findCard 从牌堆中找指定卡牌并移除
func findCard(eng *engine.Engine, name, suit string, number int) *engine.CardInstance {
	for i, c := range eng.DrawPile {
		if c.Name == name && (suit == "" || c.Suit.String() == suit) && (number == 0 || c.Number == number) {
			eng.DrawPile = append(eng.DrawPile[:i], eng.DrawPile[i+1:]...)
			return c
		}
	}
	return nil
}

// ============================================================
// 场景序列化与存取
// ============================================================

var defaultScenarioDir = "testdata/scenarios"

// SetScenarioDir 设置场景存储目录
func SetScenarioDir(dir string) {
	defaultScenarioDir = dir
}

// SaveScenario 保存场景到 JSON 文件
func SaveScenario(cfg SandboxConfig) error {
	os.MkdirAll(defaultScenarioDir, 0755)
	cfg.Version = 1
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	filename := filepath.Join(defaultScenarioDir, cfg.Name+".json")
	return os.WriteFile(filename, data, 0644)
}

// LoadScenario 从 JSON 文件加载场景
func LoadScenario(name string) (SandboxConfig, error) {
	filename := filepath.Join(defaultScenarioDir, name+".json")
	data, err := os.ReadFile(filename)
	if err != nil {
		return SandboxConfig{}, err
	}
	var cfg SandboxConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return SandboxConfig{}, err
	}
	return cfg, nil
}

// ListScenarios 列出所有已保存场景
func ListScenarios() []string {
	os.MkdirAll(defaultScenarioDir, 0755)
	entries, err := os.ReadDir(defaultScenarioDir)
	if err != nil {
		return nil
	}
	names := make([]string, 0)
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".json" {
			names = append(names, e.Name()[:len(e.Name())-5])
		}
	}
	sort.Strings(names)
	return names
}

// DeleteScenario 删除场景
func DeleteScenario(name string) error {
	filename := filepath.Join(defaultScenarioDir, name+".json")
	return os.Remove(filename)
}
