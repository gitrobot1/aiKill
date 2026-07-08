/**
 * GameEvent - 移植自 noname/library/element/gameEvent.js
 * 
 * 生命周期: Before → Begin → Content → End → After
 * 控制方法: step / goto / redo / finish / cancel
 * 
 * 第一阶段只保留核心事件循环，去掉:
 * - trigger（技能触发，第二阶段加）
 * - backup/restore（技能选择，第二阶段加）
 * - send/resume（联机，后续加）
 * - debugger（调试工具）
 * - ContentCompiler（暂时直接传 async 函数）
 */

// ============================================================
// 类型定义
// ============================================================

/** 事件结果 */
export interface EventResult {
  bool?: boolean
  cards?: any[]
  card?: any
  targets?: any[]
  control?: string
  links?: any[]
  [key: string]: any
}

/** 事件回调 */
export type EventHandler = (event: GameEvent, option?: { state?: 'begin' | 'end' }) => void

// ============================================================
// GameEvent 类
// ============================================================

export class GameEvent {
  // ===== 基本属性（对应 noname 行 37-208） =====
  result: EventResult | null = null
  name = ''
  type = ''
  source: any = null
  player: any = null
  players: any[] | null = null
  target: any = null
  targets: any[] | null = null
  card: any = null
  cards: any[] | null = null
  skill: string | null = null
  forced = false
  num = 0
  original_num = 0
  _trigger: GameEvent | null = null
  triggername = ''
  notrigger = false
  _notrigger: any[] = []
  _result: EventResult = {}
  _args: any[] = []
  _set: [string, any][] = []
  directHit = false
  baseDamage = 0
  extraDamage = 0
  customSource: any = null
  nature = ''
  unreal = false
  filterStop: ((this: GameEvent) => boolean) | undefined
  forceDie = false
  includeOut = false

  // ===== 生命周期状态（对应 noname 行 942-984） =====
  parent: GameEvent | null = null
  childEvents: GameEvent[] = []
  finished = false
  _triggered: number | null = null
  _triggering: GameEvent | undefined
  #inContent = false
  #step = 0
  #nextStep: number | null = null

  get step(): number { return this.#step }
  set step(num: number) { this.#nextStep = num }

  // ===== 事件队列（对应 noname 行 990-1009） =====
  next: GameEvent[] = []
  after: GameEvent[] = []

  // ===== 管理器 =====
  manager: any = null

  constructor(name = '', trigger = true, manager?: any) {
    this.name = name
    this.manager = manager || null
    if (trigger) this._triggered = 0
  }

  // ============================================================
  // 事件控制（对应 noname 行 370-414）
  // ============================================================

  /** noname: finish() 行 370 */
  finish(): void {
    this.finished = true
  }

  /** noname: cancel() 行 373 */
  cancel(): void {
    this.untrigger()
    this.finish()
  }

  /** noname: goto(step) 行 407 */
  goto(step: number): this {
    this.step = step
    return this
  }

  /** noname: redo() 行 411 */
  redo(): this {
    this.goto(this.step)
    return this
  }

  // ============================================================
  // set 系列（对应 noname 行 213-253, 422-447）
  // ============================================================

  /** noname: set(key, value) 行 422 */
  set(key: string, value: any): this {
    (this as any)[key] = value
    this._set.push([key, value])
    return this
  }

  /** noname: setContent(content) 行 443，第一阶段简化为直接传 async 函数 */
  setContent(fn: (event: GameEvent) => Promise<void>): this {
    this._contentFn = fn
    return this
  }

  // ============================================================
  // untrigger（对应 noname 行 908-916）
  // ============================================================

  /** noname: untrigger() 行 908 */
  untrigger(all = true, _player?: any): this {
    if (all) {
      this._triggered = 5
      if (this._triggering) this._triggering.finish()
    }
    return this
  }

  // ============================================================
  // 事件循环（对应 noname 行 1062-1124）
  // ============================================================

  #start: Promise<void> | null = null
  _contentFn: ((event: GameEvent) => Promise<void>) | null = null

  /** noname: start() 行 1069 */
  start(): Promise<void> {
    if (this.#start) return this.#start
    this.#start = (async () => {
      if (this.parent) this.parent.childEvents.push(this)
      await this._loop().finally(() => {
        // 出栈（后续加 eventStack 管理）
      })
    })()
    return this.#start
  }

  /** noname: loop() 行 1082，第一阶段简化版（去掉 trigger） */
  private async _loop(): Promise<void> {
    if (await this._checkSkipped()) return

    while (true) {
      await this.waitNext()

      if (!this.finished) {
        // Content 阶段：直接执行 content 函数
        this.#inContent = true
        if (this._contentFn) {
          await this._contentFn(this)
        }
        this.#inContent = false
      } else {
        // 事件完成
        return
      }
    }
  }

  /** noname: checkSkipped() 行 1117 */
  private async _checkSkipped(): Promise<boolean> {
    // 第一阶段简化：不处理 skipList，后续加
    return false
  }

  // ============================================================
  // waitNext（对应 noname 行 1130-1152）
  // ============================================================

  #waitNext: Promise<any> | null = null

  waitNext(): Promise<any> {
    if (this.#waitNext) return this.#waitNext
    this.#waitNext = (async () => {
      let result: any
      while (this.next.length > 0) {
        const next = this.next[0]
        await next.start()
        if (next.result) result = next.result
        this.next.shift()
      }
      return result
    })().finally(() => {
      this.#waitNext = null
    })
    return this.#waitNext
  }

  // ============================================================
  // updateStep（对应 noname 行 981-985）
  // ============================================================

  updateStep(): void {
    if (this.#nextStep === null) return
    this.#step = this.#nextStep
    this.#nextStep = null
  }

  // ============================================================
  // getParent（对应 noname 行 496-511）
  // ============================================================

  getParent(level: number | string | ((evt: GameEvent) => boolean) = 1): GameEvent | null {
    let event: GameEvent | null = this
    let i = 0
    const filter = typeof level === 'function'
      ? level
      : typeof level === 'number'
        ? () => i === level
        : (evt: GameEvent) => evt.name === level

    while (event) {
      if (filter(event) && i !== 0) return event
      event = event.parent
      i++
    }
    return null
  }

  // ============================================================
  // PromiseLike 接口（对应 noname 行 1018-1061）
  // ============================================================

  then<TResult1 = GameEvent, TResult2 = never>(
    onfulfilled?: ((event: GameEvent) => TResult1 | Promise<TResult1>) | null,
    onrejected?: ((reason: any) => TResult2 | Promise<TResult2>) | null
  ): Promise<TResult1 | TResult2> {
    const p = this.parent ? this.parent.waitNext() : this.start()
    return p.then(
      onfulfilled ? () => onfulfilled(this) : onfulfilled as any,
      onrejected
    )
  }

  catch<TResult = never>(
    onrejected?: ((reason: any) => TResult | Promise<TResult>) | null
  ): Promise<GameEvent | TResult> {
    return this.then(undefined, onrejected)
  }

  finally(onfinally?: (() => void) | null): Promise<GameEvent> {
    return this.then(
      result => { onfinally?.(); return result },
      err => { onfinally?.(); throw err }
    )
  }

  // ============================================================
  // forResult（对应 noname 行 1185-1234）
  // ============================================================

  async forResult(): Promise<EventResult>
  async forResult<T extends keyof EventResult>(key: T): Promise<EventResult[T]>
  async forResult<T extends keyof EventResult>(...keys: T[]): Promise<EventResult[T][]>
  async forResult(...keys: any[]): Promise<any> {
    await this
    if (keys.length === 0) return this.result
    if (keys.length === 1) return this.result?.[keys[0]]
    return keys.map(key => this.result?.[key])
  }

  forResultBool(): Promise<boolean | undefined> {
    return this.forResult('bool')
  }

  forResultCards(): Promise<any[] | undefined> {
    return this.forResult('cards')
  }
}

// ============================================================
// createEvent（对应 noname game.createEvent）
// ============================================================

let _currentEvent: GameEvent | null = null

export function getCurrentEvent(): GameEvent | null {
  return _currentEvent
}

export function createEvent(name: string): GameEvent {
  const event = new GameEvent(name)
  const parent = _currentEvent
  if (parent) {
    parent.next.push(event)
    event.parent = parent
  }
  return event
}

export function runAsEvent(event: GameEvent, fn: () => Promise<void>): Promise<void> {
  const prev = _currentEvent
  _currentEvent = event
  return fn().finally(() => { _currentEvent = prev })
}
