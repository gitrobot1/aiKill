package engine

import "log"

// ============================================================
// GameEvent 事件系统 + 事件栈
// 对齐 noname GameEvent loop() + step/goto 模型
// ============================================================

// GameEvent 游戏事件
type GameEvent struct {
	Type     EventType         `json:"type"`
	Source   *Player           `json:"-"`
	Targets  []*Player         `json:"-"`
	Card     *CardInstance     `json:"-"`
	Cards    []*CardInstance   `json:"-"`
	Data     map[string]interface{} `json:"data"`

	// 生命周期
	Cancelled bool `json:"cancelled"`
	Finished  bool `json:"finished"`

	// 所属引擎
	Engine *Engine `json:"-"`

	// 外部回调：事件内容执行时的业务逻辑
	// 设置后，ExecuteEvent 在 Before→Content→After 中的 Content 阶段调用它
	ContentFn func(e *GameEvent)

	// 完成后回调
	OnComplete func(e *GameEvent)
}

// EventFrame 事件栈帧
type EventFrame struct {
	Event     *GameEvent
	Phase     EventStackPhase // 当前执行阶段: 0=Before, 1=Content, 2=After
}

type EventStackPhase int

const (
	StackBefore  EventStackPhase = 0
	StackContent EventStackPhase = 1
	StackAfter   EventStackPhase = 2
	StackDone    EventStackPhase = 3 // 标记已执行 After，防止重复执行
)

// NewEvent 创建游戏事件
func (eng *Engine) NewEvent(typ EventType) *GameEvent {
	return &GameEvent{
		Type:    typ,
		Targets: make([]*Player, 0),
		Cards:   make([]*CardInstance, 0),
		Data:    make(map[string]interface{}),
		Engine:  eng,
		Source:  eng.CurrentPlayer(),
	}
}

// SetSource / SetTarget / SetTargets / SetCard / SetCards / SetData 链式调用
func (e *GameEvent) SetSource(p *Player) *GameEvent           { e.Source = p; return e }
func (e *GameEvent) SetTarget(p *Player) *GameEvent           { e.Targets = []*Player{p}; return e }
func (e *GameEvent) SetTargets(ps []*Player) *GameEvent       { e.Targets = ps; return e }
func (e *GameEvent) SetCard(c *CardInstance) *GameEvent       { e.Card = c; return e }
func (e *GameEvent) SetCards(cs []*CardInstance) *GameEvent   { e.Cards = cs; return e }
func (e *GameEvent) SetData(k string, v interface{}) *GameEvent { e.Data[k] = v; return e }

// ============================================================
// 事件栈核心：PushEvent / PopEvent / ExecuteEvent
//
// 使用方式:
//   eng.ExecuteEvent(event)  — 执行一个事件（自动 Before→Content→After）
//
// 在 card Effect / skill ContentFn 中需要子事件时:
//   eng.PushEvent(subEvent)  — 压栈执行子事件
//   // 子事件自动 Before→Content→After 完成后，回到此处继续
//
// 对齐 noname:
//   noname step N → goto(M) → trigger sub-event → 子事件处理完 → 回到父事件
//   我们用栈模拟相同的语义
// ============================================================

// ExecuteEvent 执行事件（公共入口，替换旧的 FireEvent）
func (eng *Engine) ExecuteEvent(event *GameEvent) {
	if event == nil {
		return
	}
	eng.eventStack = append(eng.eventStack, &EventFrame{Event: event, Phase: StackBefore})
	eng.runStack()
}

// PushEvent 压入子事件（在 ContentFn 中调用）
func (eng *Engine) PushEvent(event *GameEvent) {
	eng.eventStack = append(eng.eventStack, &EventFrame{Event: event, Phase: StackBefore})
	eng.runStack()
}

// runStack 执行栈顶帧（使用索引避免 append 导致指针悬空）
func (eng *Engine) runStack() {
	for len(eng.eventStack) > 0 {
		idx := len(eng.eventStack) - 1
		event := eng.eventStack[idx].Event

		switch eng.eventStack[idx].Phase {
		case StackBefore:
			cancelled := eng.fireTriggersForPhase(event, TriggerPhaseBefore)
			if cancelled {
				event.Cancelled = true
				if event.OnComplete != nil {
					event.OnComplete(event)
				}
				eng.eventStack = eng.eventStack[:idx]
				continue
			}
			eng.eventStack[idx].Phase = StackContent

		case StackContent:
			event.Finished = true
			eng.fireTriggersForPhase(event, TriggerPhaseContent)
			if event.ContentFn != nil {
				event.ContentFn(event)
			}
			eng.eventStack[idx].Phase = StackAfter

		case StackAfter:
			eng.fireTriggersForPhase(event, TriggerPhaseAfter)
			eng.eventStack[idx].Phase = StackDone // 标记完成
			if event.OnComplete != nil {
				event.OnComplete(event)
			}
			eng.eventStack = eng.eventStack[:idx]

		default:
			// 已完成或未知状态，弹出
			eng.eventStack = eng.eventStack[:idx]
		}
	}
}

// FireEvent 兼容旧的调用（内部转 ExecuteEvent）
func (eng *Engine) FireEvent(event *GameEvent) {
	eng.ExecuteEvent(event)
}

// fireTriggersForPhase 触发匹配阶段的 Trigger，返回是否有一个 Trigger 取消了事件
func (eng *Engine) fireTriggersForPhase(event *GameEvent, triggerPhase TriggerPhase) (cancelled bool) {
	for _, t := range eng.Triggers {
		if t.Event != event.Type {
			continue
		}
		if t.Phase != triggerPhase {
			continue
		}
		if t.Filter != nil && !t.Filter(event) {
			continue
		}
		result := t.Execute(event)
		if result == TriggerCancel && triggerPhase == TriggerPhaseBefore {
			return true
		}
	}
	return false
}

// ============================================================
// Trigger 系统
// ============================================================

type TriggerCallback func(event *GameEvent) TriggerResult
type TriggerResult int

const (
	TriggerContinue TriggerResult = iota
	TriggerCancel
	TriggerSkip
)

type TriggerPhase int

const (
	TriggerPhaseBefore  TriggerPhase = iota
	TriggerPhaseContent
	TriggerPhaseAfter
)

type Trigger struct {
	Name    string
	Event   EventType
	Phase   TriggerPhase
	Filter  func(*GameEvent) bool
	Execute TriggerCallback
	Forced  bool
	Priority int
}

func (eng *Engine) RegisterTrigger(t *Trigger) {
	eng.Triggers = append(eng.Triggers, t)
	log.Printf("[Engine:RegisterTrigger] name=%s event=%s phase=%d pri=%d", t.Name, t.Event, t.Phase, t.Priority)
}

// RemoveTriggersByPrefix 移除所有匹配前缀的 Trigger（装备卸下时清理）
func (eng *Engine) RemoveTriggersByPrefix(prefix string) {
	filtered := make([]*Trigger, 0)
	for _, t := range eng.Triggers {
		if len(t.Name) < len(prefix) || t.Name[:len(prefix)] != prefix {
			filtered = append(filtered, t)
		} else {
			log.Printf("[Engine:RemoveTrigger] name=%s removed (prefix=%s)", t.Name, prefix)
		}
	}
	eng.Triggers = filtered
}

// ============================================================
// 游戏常量 + 日志
// ============================================================

type GameLogEntry struct {
	Format string
	Args   []interface{}
}

func (eng *Engine) AddLog(format string, args ...interface{}) {
	eng.GameLog = append(eng.GameLog, GameLogEntry{Format: format, Args: args})
	log.Printf(format, args...)
}

const (
	MaxPlayers     = 8
	DrawPerTurn    = 2
	DeckMultiplier = 1
)
