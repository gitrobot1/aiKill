# AI 抄写模板 — 对着 noname 填 SkillSpec

## 规则一：技能 = 纯数据，禁止写 Go 逻辑

```go
// ✅ 正确：在 skill/builtin.go 填数据
r.specs["刚烈"] = &engine.SkillSpec{
    Name: "刚烈", Trigger: engine.EventDamageEnd, Timing: engine.TriggerPhaseBefore,
    Filter: "source!=self",
    Steps: []engine.SkillStep{{Action: "judge"}, {Cond: "judgeSuit != heart", ThenSteps: []engine.SkillStep{
        {Action: "damage", Target: "source", Amount: 1},
    }}},
}

// ❌ 错误：写 Go 函数
// func (eng *Engine) executeGangLie(...) { ... }  ← 不要这样
```

## 规则二：noname 字段映射

| noname skill.js | aiKill SkillSpec |
|---|---|
| `trigger: { player: "damageEnd" }` | `Trigger: engine.EventDamageEnd` |
| `trigger: { source: "damageBegin2" }` | `Trigger: engine.EventDamageBefore` |
| `trigger: { target: "shaBegin" }` | `Trigger: engine.EventDamageBefore` |
| `forced: true` | `Forced: true` |
| `filter: function(event,player)` | `Filter: "表达式"` 或写 Go filter 函数 |
| `content: function()` | `Steps: []SkillStep{...}` |
| `audible: true` | 忽略 |
| `priority: 6` | `Priority: 6` |

## 规则三：事件类型速查

```
回合事件:  EventTurnBefore/EventTurnBeforeStart/EventTurnBegin/EventTurnEnd/EventTurnAfter
阶段事件:  EventPhaseBegin/EventPhaseEnd/EventPhaseChange
伤害事件:  EventDamageBefore/EventDamage/EventDamageEnd
卡牌事件:  EventUseCard/EventUseCardEnd
回复/死亡: EventRecover/EventDying/EventDeath
判定/摸牌: EventJudgeStart/EventJudgeResult/EventDrawCard/DiscardCard
```

## 规则四：SkillStep 操作速查

| Action | 参数 | 效果 |
|---|---|---|
| `"draw"` | `Amount`, `Target` | 摸牌 |
| `"discard"` | `Amount`, `Target` | 弃牌 |
| `"damage"` | `Amount`, `Target` | 造成伤害 |
| `"recover"` | `Target` | 回复体力 |
| `"gain_card"` | `Target` | 从 Target 获得一张手牌 |
| `"cancel"` | 无 | 取消当前事件 |
| `"judge"` | 无 | 执行判定（结果存 Data["judge_suit"]） |
| `"skip_phase"` | `Target: "play"/"draw"/"discard"` | 跳过阶段 |

## 规则五：条件表达式速查

| 表达式 | 含义 |
|---|---|
| `"source!=self"` | 事件来源不是自己 |
| `"card_is_red"` | 事件卡牌是红色 |
| `"card_is_black"` | 事件卡牌是黑色 |
| `"judgeSuit == heart"` | 判定结果为红桃 |
| `"judgeSuit != heart"` | 判定结果不为红桃 |
| `"judgeSuit == club"` | 判定结果为梅花 |
| `"judgeSuit == spade"` | 判定结果为黑桃 |
| `"judge_2_9"` | 判定牌点数2-9 |
| `"target_has_hand"` | 目标有手牌 |
| `"wounded"` | 自己受伤 |
| `"chained"` | 自己在铁索上 |
| `"is_chained"` | 目标在铁索上 |

表达式不够用时在 `engine/skill_spec.go` 的 `evalSimpleExpr()` 函数加一行 case。

## 规则六：抄装备技能

在 `card/equip_skills.go` 里注册。装备技能也用同样的 SkillSpec 或 Trigger 模式，但用 `RegisterTrigger` 手动注册（需要更灵活的 filter）。

## 规则七：抄卡牌效果

在 `card/basic.go` / `card/trick.go` / `card/equip.go` 里。卡牌效果目前还是 Go 函数（因为涉及复杂的交互选择），但核心结算（伤害、摸牌、弃牌）直接调 Engine 方法即可。
