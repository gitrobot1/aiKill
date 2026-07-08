/**
 * GamePlayer — 复制自 noname library/element/player.js 的核心方法
 * 
 * 保留：phase, phaseUse, chooseToUse, chooseToRespond, chooseToDiscard
 */

import { createEvent, getCurrentEvent, runAsEvent } from './event'
import type { GameEngine } from './engine'
import type { CardDef } from './engine'

export class GamePlayer {
  id: number
  name: string
  seat: number
  hp: number
  maxHp: number
  alive: boolean
  handCards: CardDef[]
  judgeArea: CardDef[]
  chained: boolean
  turnedOver: boolean
  shaUsed: boolean
  jiuUsed: boolean
  game: GameEngine

  // AI/人类控制
  isAI: boolean

  constructor(name: string, seat: number, game: GameEngine) {
    this.name = name
    this.seat = seat
    this.id = seat + 1
    this.hp = 4
    this.maxHp = 4
    this.alive = true
    this.handCards = []
    this.judgeArea = []
    this.chained = false
    this.turnedOver = false
    this.shaUsed = false
    this.jiuUsed = false
    this.game = game
    this.isAI = seat !== 0 // seat 0 是人类
  }

  // ===== noname: player.phase(skill) — L4542-4555 =====
  phase() {
    const next = createEvent('phase')
    next.player = this
    next.setContent(async (ev) => {
      const { phaseContent } = await import('./content')
      await phaseContent(ev, this)
    })
    return next
  }

  // ===== noname: player.phaseUse() — L4578-4583 =====
  phaseUse() {
    const next = createEvent('phaseUse')
    next.player = this
    next.setContent(async (ev) => {
      const { phaseContentMap } = await import('./content')
      // 直接调用 phaseUse 内容
      const { phaseContent } = await import('./content')
      await phaseContent(ev, this)
    })
    return next
  }

  // ===== noname: player.chooseToUse(use) — L4596-4644 =====
  chooseToUse(filter?: any) {
    const next = createEvent('chooseToUse')
    next.player = this

    // noname: 设置 ai1/ai2 钩子（AI 选牌/选目标）
    // noname 原版 ai1 = get.cacheOrder, ai2 = get.cacheEffectUse
    // 我们简化：AI 直接选杀和对手
    next.setContent(async (event) => {
      if (this.isAI) {
        // ===== AI 分支（复制 noname chooseToUse step 1 AI 逻辑） =====
        // noname: ai.basic.chooseCard(event.ai1) → ai.basic.chooseTarget(event.ai2) → ui.click.ok()
        const sha = this.handCards.find(c => c.name === '杀' && this.game.canUseCard(this, c))
        if (sha) {
          const target = this.game.getOpponent(this)
          if (target && target.alive) {
            // 执行出牌
            this.game.useCard(this, sha.id, target.id)
            event.result = { bool: true }
          } else {
            event.result = { bool: false }
          }
        } else {
          // 没可用的杀
          event.result = { bool: false }
        }
      } else {
        // ===== 人类分支 =====
        // 等待人类选择牌和目标
        await this.game.waitForPlayCard(this)
        event.result = { bool: this.game._lastPlayResult }
      }
    })

    return next
  }

  // ===== noname: player.chooseToDiscard(count) — L4665左右 =====
  chooseToDiscard(count: number) {
    const next = createEvent('chooseToDiscard')
    next.player = this

    next.setContent(async (event) => {
      if (this.isAI) {
        // AI：弃点数最小的牌
        const sorted = [...this.handCards].sort((a, b) => a.number - b.number)
        const toDiscard = sorted.slice(0, count)
        for (const c of toDiscard) {
          this.game.discardCard(this, c.id)
        }
      } else {
        // 人类：等待选择
        await this.game.waitForDiscard(this, count)
      }
    })

    return next
  }

  // ===== noname: player.chooseToRespond() — L4645-4664 =====
  // 暂无响应系统，暂不实现
}

// 不再重新导出 content 内容
