/**
 * 简化版 GameEvent — 复制自 noname library/element/gameEvent.js
 * 
 * 保留核心功能：createEvent, step, goto, redo, finish, waitNext, loop
 * 删除：trigger（技能触发系统，暂无武将不需要）
 */
export class GameEvent {
  name: string
  player?: any
  result: any = null
  finished = false
  parent: GameEvent | null = null
  next: GameEvent[] = []
  after: GameEvent[] = []
  childEvents: GameEvent[] = []
  _args: any[] = []

  // ===== step 系统 =====
  private _step = 0
  private _nextStep: number | null = null

  get step(): number { return this._step }
  set step(num: number) { this._nextStep = num }

  goto(step: number): this {
    this.step = step
    return this
  }

  redo(): this {
    this.goto(this.step)
    return this
  }

  finish() {
    this.finished = true
  }

  set(key: string, value: any): this {
    (this as any)[key] = value
    return this
  }

  // ===== content 编译 =====
  // noname 用 ContentCompiler.compile 把 "step 0" 字符串编译成 Generator 函数
  // 我们简化：直接传 async 函数
  private _contentFn: ((event: GameEvent) => Promise<void>) | null = null

  setContent(fn: (event: GameEvent) => Promise<void>): this {
    this._contentFn = fn
    return this
  }

  // ===== 启动 =====
  private _start: Promise<void> | null = null

  async start(): Promise<void> {
    if (this._start) return this._start
    this._start = this._loop()
    return this._start
  }

  // ===== 主循环（复制自 noname loop()） =====
  private async _loop() {
    // noname: Before → Begin → content → End → After
    // 我们简化：直接执行 content，step 通过 event.goto() 控制
    let firstRun = true
    while (!this.finished) {
      // 等待子事件完成
      await this._waitNext()

      if (this.finished) break

      if (firstRun) {
        // Before + Begin 阶段（简化：只触发一次）
        firstRun = false
      }

      if (this._contentFn) {
        await this._contentFn(this)
      } else {
        this.finish()
      }
    }

    // End + After（简化：finish 即结束）
  }

  // ===== waitNext（复制自 noname） =====
  private _waitNextPromise: Promise<void> | null = null

  async _waitNext(): Promise<void> {
    if (this._waitNextPromise) return this._waitNextPromise
    this._waitNextPromise = (async () => {
      // 执行所有子事件
      while (this.next.length > 0) {
        const next = this.next.shift()!
        await next.start()
        if (next.result) this.result = next.result
      }
      // 执行 after 队列
      while (this.after.length > 0) {
        const after = this.after.shift()!
        this.next.push(after)
      }
      // 如果还有子事件，继续
      if (this.next.length > 0) {
        this._waitNextPromise = null
        return this._waitNext()
      }
    })().finally(() => { this._waitNextPromise = null })
    return this._waitNextPromise
  }
}

/**
 * 简化版 createEvent — 复制自 noname game.createEvent()
 */
let _currentEvent: GameEvent | null = null

export function getCurrentEvent(): GameEvent | null {
  return _currentEvent
}

export function createEvent(name: string): GameEvent {
  const event = new GameEvent()
  event.name = name
  // 自动挂载到父事件
  const parent = _currentEvent
  if (parent) {
    parent.next.push(event)
    event.parent = parent
  }
  return event
}

export function runAsEvent(event: GameEvent, fn: () => Promise<void>) {
  const prev = _currentEvent
  _currentEvent = event
  return fn().finally(() => { _currentEvent = prev })
}
