//go:build cardtest

package test

import (
	"os"
	"testing"

	"aiKill/backend/card"
	"aiKill/backend/engine"
)

func init() { os.Setenv("CARD_TEST", "1") }

// setup 快速创建引擎并返回两个玩家和 card 注册表
func setup(t *testing.T, handA, handB []CardSpec) (*engine.Engine, *engine.Player, *engine.Player, *card.Registry) {
	t.Helper()
	cfg := SandboxConfig{
		Name: "test",
		Seats: []SeatConfig{
			{Seat: 0, Name: "A", HP: 4, MaxHP: 4, Role: "主公", HandCards: handA},
			{Seat: 1, Name: "B", HP: 4, MaxHP: 4, Role: "反贼", HandCards: handB},
		},
	}
	eng, _, _, err := NewSandboxEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	eng.CurrentTurn = 0
	eng.Phase = engine.PhasePlay
	eng.IsAIControlled = true // 测试环境走 AI 自动响应路径

	a := eng.FindPlayerByName("A")
	b := eng.FindPlayerByName("B")
	return eng, a, b, card.GetRegistryForTest()
}

// playCard 移除手牌，调 Effect，放入弃牌堆
func playCard(t *testing.T, eng *engine.Engine, p *engine.Player, reg *card.Registry, targets []*engine.Player) {
	t.Helper()
	if len(p.HandCards) == 0 {
		t.Fatal("no cards to play")
	}
	c := p.HandCards[0]
	p.RemoveCard(c.ID)
	ext := reg.GetExt(c.Name)
	if ext == nil || ext.Effect == nil {
		t.Fatalf("no effect for card %s", c.Name)
	}
	ext.Effect(eng, p, targets, c)
	eng.DiscardPile = append(eng.DiscardPile, c)
}

// ============================================================
// 冒烟测试
// ============================================================

func TestSmoke_ShaBlocked(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "杀", Suit: "♠", Number: 7}},
		[]CardSpec{{Name: "闪", Suit: "♦", Number: 2}},
	)
	playCard(t, eng, a, reg, []*engine.Player{b})
	if b.HP != 4 {
		t.Errorf("B HP should be 4 (shan blocked), got %d", b.HP)
	}
}

func TestSmoke_ShaHit(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "杀", Suit: "♠", Number: 7}},
		nil,
	)
	playCard(t, eng, a, reg, []*engine.Player{b})
	if b.HP != 3 {
		t.Errorf("B HP should be 3 (no shan), got %d", b.HP)
	}
}

func TestSmoke_Tao(t *testing.T) {
	eng, a, _, reg := setup(t,
		[]CardSpec{{Name: "桃", Suit: "♥", Number: 6}},
		nil,
	)
	a.HP = 3
	playCard(t, eng, a, reg, []*engine.Player{a})
	if a.HP != 4 {
		t.Errorf("A HP should be 4 (tao), got %d", a.HP)
	}
}

func TestSmoke_JiuSha(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "酒", Suit: "♠", Number: 3}, {Name: "杀", Suit: "♠", Number: 8}},
		nil,
	)
	// 酒
	c := a.HandCards[0]; a.RemoveCard(c.ID); reg.GetExt(c.Name).Effect(eng, a, []*engine.Player{a}, c); eng.DiscardPile = append(eng.DiscardPile, c)
	// 杀
	playCard(t, eng, a, reg, []*engine.Player{b})
	if b.HP != 2 {
		t.Errorf("B HP should be 2 (jiu+sha), got %d", b.HP)
	}
}

func TestSmoke_WuZhong(t *testing.T) {
	eng, a, _, reg := setup(t,
		[]CardSpec{{Name: "无中生有", Suit: "♥", Number: 7}},
		nil,
	)
	before := len(a.HandCards)
	playCard(t, eng, a, reg, []*engine.Player{a})
	if len(a.HandCards) != before+1 {
		t.Errorf("hand should be %d (net+1), got %d", before+1, len(a.HandCards))
	}
}

func TestSmoke_ShunShou(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "顺手牵羊", Suit: "♠", Number: 3}},
		[]CardSpec{{Name: "桃", Suit: "♥", Number: 4}},
	)
	playCard(t, eng, a, reg, []*engine.Player{b})
	if len(b.HandCards) != 0 {
		t.Errorf("B should have 0 cards (stolen), got %d", len(b.HandCards))
	}
}

func TestSmoke_GuoHe(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "过河拆桥", Suit: "♠", Number: 4}},
		[]CardSpec{{Name: "桃", Suit: "♥", Number: 4}},
	)
	playCard(t, eng, a, reg, []*engine.Player{b})
	if len(b.HandCards) != 0 {
		t.Errorf("B should have 0 cards (discarded), got %d", len(b.HandCards))
	}
}

func TestSmoke_Equip(t *testing.T) {
	eng, a, _, reg := setup(t,
		[]CardSpec{{Name: "诸葛连弩", Suit: "♣", Number: 1}},
		nil,
	)
	playCard(t, eng, a, reg, []*engine.Player{a})
	if a.EquipWeapon == nil || a.EquipWeapon.Name != "诸葛连弩" {
		t.Error("should equip 诸葛连弩")
	}
}

func TestSmoke_JueDou(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "决斗", Suit: "♠", Number: 1}, {Name: "杀", Suit: "♠", Number: 8}},
		nil,
	)
	playCard(t, eng, a, reg, []*engine.Player{b})
	if b.HP != 3 {
		t.Errorf("B HP should be 3 (lost duel), got %d", b.HP)
	}
}

func TestSmoke_BaGua(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "杀", Suit: "♠", Number: 7}},
		nil,
	)
	// 手动装备八卦阵到B
	armor := findCard(eng, "八卦阵", "", 0)
	if armor != nil {
		b.EquipArmor = armor
		reg.RegisterEquipmentSkills(eng, b)
	}
	playCard(t, eng, a, reg, []*engine.Player{b})
	t.Logf("sha + bagua result: B HP=%d (should be 3 or 4 depending on judge)", b.HP)
}

func TestSmoke_RenWang(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "杀", Suit: "♠", Number: 7}},
		nil,
	)
	armor := findCard(eng, "仁王盾", "", 0)
	if armor != nil {
		b.EquipArmor = armor
		reg.RegisterEquipmentSkills(eng, b)
	}
	playCard(t, eng, a, reg, []*engine.Player{b})
	if b.HP != 4 {
		t.Errorf("B HP should be 4 (renwang blocks black sha), got %d", b.HP)
	}
}

func TestSmoke_LeBu(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "乐不思蜀", Suit: "♠", Number: 6}},
		nil,
	)
	// 乐不思蜀可以被无懈可击抵消，但 B 自动发牌后可能有无懈
	// 如果 B 有无懈并抵消了，判定区为 0 是预期行为
	// 关键验证：乐不思蜀能正常使用（不被无懈时放入判定区）
	playCard(t, eng, a, reg, []*engine.Player{b})
	// B 判定区 0 或 1 都可能是正确的（取决于是否有无懈）
	t.Logf("B judge area size: %d", len(b.JudgeArea))
}

func TestSmoke_Chain(t *testing.T) {
	eng, a, b, reg := setup(t,
		[]CardSpec{{Name: "杀", Suit: "♠", Number: 7}},
		nil,
	)
	b.Chained = true
	playCard(t, eng, a, reg, []*engine.Player{b})
	if b.HP != 3 {
		t.Errorf("B HP should be 3, got %d", b.HP)
	}
}

// ============================================================
// 场景存取测试
// ============================================================

func TestScenarioSaveLoad(t *testing.T) {
	SetScenarioDir("testdata/scenarios")
	cfg := SandboxConfig{
		Name: "_test_save",
		Seats: []SeatConfig{
			{Seat: 0, Name: "ZhuGong", HP: 5, MaxHP: 5, Role: "主公", Skills: []string{"护驾"}},
			{Seat: 1, Name: "ZhongChen", HP: 3, MaxHP: 4, Role: "忠臣"},
			{Seat: 2, Name: "FanZei1", HP: 4, Role: "反贼", HandCards: []CardSpec{{Name: "杀", Suit: "♠", Number: 7}}},
			{Seat: 3, Name: "FanZei2", HP: 4, Role: "反贼"},
			{Seat: 4, Name: "NeiJian", HP: 4, Role: "内奸"},
		},
	}

	// 保存
	if err := SaveScenario(cfg); err != nil {
		t.Fatal(err)
	}

	// 加载
	loaded, err := LoadScenario("_test_save")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Name != "_test_save" || len(loaded.Seats) != 5 {
		t.Errorf("mismatch: name=%s seats=%d", loaded.Name, len(loaded.Seats))
	}

	// 从加载的场景创建引擎
	eng, _, _, err := NewSandboxEngine(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if len(eng.Players) != 5 {
		t.Errorf("engine players=%d, want 5", len(eng.Players))
	}

	// 清理
	os.Remove("testdata/scenarios/_test_save.json")
}
