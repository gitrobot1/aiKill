/**
 * Player - 移植自 noname/library/element/player.js
 * 
 * 只保留数据模型和核心方法签名，DOM 操作由 Vue 替代。
 * 
 * 参考 noname 行:
 * - damage(): 6384-6444
 * - recover(): 6450-6500
 * - dying(): 6500+
 * - phase(): content.js 3638-3852
 * - judge(): content.js 9474-9562
 */

import { type CardDef } from './card'
import { createEvent } from './event'

// ============================================================
// 玩家数据模型
// ============================================================

export interface PlayerState {
  id: number
  name: string
  seat: number
  hp: number
  maxHp: number
  alive: boolean
  handCards: CardDef[]
  judgeArea: CardDef[]
  equipment: {
    weapon: CardDef | null
    armor: CardDef | null
    plusHorse: CardDef | null
    minusHorse: CardDef | null
    treasure: CardDef | null
  }
  chained: boolean      // 铁索连环
  turnedOver: boolean   // 翻面
  shaUsed: boolean      // 本回合是否出过杀
  drunk: boolean        // 是否喝酒
  skills: string[]      // 技能 ID 列表
  isAI: boolean
}

export function createPlayer(name: string, seat: number, hp = 4, skills: string[] = [], isAI = false): PlayerState {
  return {
    id: seat + 1,
    name,
    seat,
    hp,
    maxHp: hp,
    alive: true,
    handCards: [],
    judgeArea: [],
    equipment: { weapon: null, armor: null, plusHorse: null, minusHorse: null, treasure: null },
    chained: false,
    turnedOver: false,
    shaUsed: false,
    drunk: false,
    skills,
    isAI,
  }
}

// ============================================================
// Player 类（核心方法，去掉 DOM 操作）
// ============================================================

export class Player {
  state: PlayerState

  constructor(state: PlayerState) {
    this.state = state
  }

  // ===== 快捷属性（noname Player 类的公开属性） =====
  get id() { return this.state.id }
  get hp() { return this.state.hp }
  set hp(v: number) { this.state.hp = v }
  get maxHp() { return this.state.maxHp }
  get alive() { return this.state.alive }
  get handCards() { return this.state.handCards }
  get seat() { return this.state.seat }
  get name() { return this.state.name }
  get shaUsed() { return this.state.shaUsed }
  set shaUsed(v: boolean) { this.state.shaUsed = v }

  // ============================================================
  // damage（移植自 noname player.js 行 6384-6444）
  // ============================================================

  /**
   * noname: player.damage(num, nature, source)
   * 创建 damage 事件，由 Game 引擎处理结算
   */
  damageEvent(source?: Player, num = 1, nature = '', card?: CardDef) {
    const next = createEvent('damage')
    next.player = this
    next.set('num', num)
    next.set('original_num', num)
    if (source) next.set('source', source)
    if (nature) next.set('nature', nature)
    if (card) next.set('card', card)
    next.setContent(damageContent)
    return next
  }

  // ============================================================
  // recover（移植自 noname player.js 行 6450-6500）
  // ============================================================

  recoverEvent(num = 1, source?: Player) {
    const next = createEvent('recover')
    next.player = this
    next.set('num', num)
    if (source) next.set('source', source)
    next.setContent(recoverContent)
    return next
  }

  // ============================================================
  // phase（移植自 noname content.js 行 3638-3852）
  // ============================================================

  phase() {
    const next = createEvent('phase')
    next.player = this
    next.setContent(phaseContent)
    return next
  }

  // ============================================================
  // judge（移植自 noname content.js 行 9474-9562）
  // ============================================================

  judgeEvent(judgeFunc?: (card: CardDef) => number) {
    const next = createEvent('judge')
    next.player = this
    if (judgeFunc) next.set('judge', judgeFunc)
    next.setContent(judgeContent)
    return next
  }

  // ============================================================
  // chooseToUse / chooseToRespond（占位，后续从 content.js 移植）
  // ============================================================

  chooseToUse() {
    const next = createEvent('chooseToUse')
    next.player = this
    // content 在 game.ts 中设置
    return next
  }

  chooseToRespond() {
    const next = createEvent('chooseToRespond')
    next.player = this
    return next
  }
}

// ============================================================
// 事件 content 函数（从 noname content.js 移植）
// ============================================================

/** noname content.js damage 行 8773-8924，第一阶段简化版 */
async function damageContent(event: any): Promise<void> {
  const player = event.player as Player
  const num = event.num || 1
  const source = event.source as Player | undefined

  // noname step 4: 扣血
  player.state.hp -= num
  if (player.state.hp < 0) player.state.hp = 0

  // noname step 5: 濒死检测（后续加）
  event.finish()
}

/** noname recover，简化版 */
async function recoverContent(event: any): Promise<void> {
  const player = event.player as Player
  const num = event.num || 1
  player.state.hp = Math.min(player.state.hp + num, player.state.maxHp)
  event.finish()
}

/** noname content.js phase 行 3638-3852，第一阶段简化版 */
async function phaseContent(event: any): Promise<void> {
  const player = event.player as Player

  // noname step 4: 翻面检测
  if (player.state.turnedOver) {
    player.state.turnedOver = false
    event.finish()
    return
  }

  // noname step 1: 重置回合状态
  player.state.shaUsed = false
  player.state.drunk = false

  // noname step 8-11: 阶段列表（第一阶段只跑出牌阶段）
  const phaseList = ['phaseZhunbei', 'phaseJudge', 'phaseDraw', 'phaseUse', 'phaseDiscard', 'phaseJieshu']

  for (const phaseName of phaseList) {
    if (!player.state.alive) break

    const phaseEvent = createEvent(phaseName)
    phaseEvent.player = player

    switch (phaseName) {
      case 'phaseDraw':
        // noname: 摸 2 张牌（从 engine 获取）
        phaseEvent.setContent(async () => {
          // 摸牌逻辑由 Game 引擎处理，这里只是事件标记
          phaseEvent.finish()
        })
        break
      case 'phaseUse':
        // noname: 出牌阶段
        phaseEvent.setContent(async (ev) => {
          // 出牌循环：chooseToUse 返回 true 就继续
          while (player.state.alive) {
            const next = player.chooseToUse()
            next.set('type', 'phase')
            await next.start()
            if (!next.result?.bool) break
          }
          ev.finish()
        })
        break
      case 'phaseDiscard':
        // noname: 弃牌阶段
        phaseEvent.setContent(async () => {
          const needsDiscard = Math.max(0, player.state.handCards.length - player.state.hp)
          // 弃牌逻辑由 Game 引擎处理
          phaseEvent.finish()
        })
        break
      default:
        phaseEvent.setContent(async () => { phaseEvent.finish() })
    }

    await phaseEvent.start()
  }

  event.finish()
}

/** noname content.js judge 行 9474-9562，第一阶段简化版 */
async function judgeContent(event: any): Promise<void> {
  // noname step 0: 从牌堆顶取一张牌
  // 实际取牌逻辑在 Game 引擎中处理
  // 这里只构建结果结构
  event.result = {
    card: event.judgeCard,
    number: event.judgeCard?.number,
    suit: event.judgeCard?.suit,
    color: event.judgeCard ? (event.judgeCard.suit === 'H' || event.judgeCard.suit === 'D' ? 'red' : 'black') : '',
    bool: null as boolean | null,
  }

  // noname: 执行判定函数
  if (event.judge) {
    const judgeResult = event.judge(event.result)
    if (judgeResult > 0) event.result.bool = true
    else if (judgeResult < 0) event.result.bool = false
  }

  event.finish()
}
