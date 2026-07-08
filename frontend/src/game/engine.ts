/**
 * GameEngine — 复制自 noname game/index.js + status/index.js 的核心
 * 
 * 使用事件驱动的阶段流转（对齐 noname createEvent + step + goto 模式）
 */

import { createEvent, getCurrentEvent } from './event'
import { GamePlayer } from './player'

// ==================== 卡牌定义 ====================

export type CardSuit = '♠' | '♥' | '♣' | '♦'

export interface CardDef {
  id: number
  name: string
  suit: CardSuit
  number: number
}

// ==================== 牌堆 ====================

let nextCardId = 1
function c(suit: CardSuit, number: number, name: string): CardDef {
  return { id: nextCardId++, name, suit, number }
}

function buildDeck(): CardDef[] {
  const d: CardDef[] = []
  for (const [s, n] of [['♠',7],['♠',8],['♠',8],['♠',9],['♠',9],['♠',10],['♠',10],['♥',10],['♥',10],['♥',11],['♣',2],['♣',3],['♣',4],['♣',5],['♣',6],['♣',7],['♣',8],['♣',8],['♣',9],['♣',9],['♣',10],['♣',10],['♣',11],['♣',11],['♦',6],['♦',7],['♦',8],['♦',9],['♦',10],['♦',13]] as [CardSuit,number][]) d.push(c(s,n,'杀'))
  for (const [s, n] of [['♥',2],['♥',2],['♥',13],['♦',2],['♦',2],['♦',3],['♦',4],['♦',5],['♦',6],['♦',7],['♦',8],['♦',9],['♦',10],['♦',11],['♦',11]] as [CardSuit,number][]) d.push(c(s,n,'闪'))
  for (const [s, n] of [['♥',3],['♥',4],['♥',6],['♥',7],['♥',8],['♥',9],['♥',12],['♦',12]] as [CardSuit,number][]) d.push(c(s,n,'桃'))
  return d
}

// ==================== 引擎 ====================

export class GameEngine {
  players: GamePlayer[]
  drawPile: CardDef[]
  discardPile: CardDef[]
  roundNumber: number
  currentTurn: number
  over: boolean
  winner: string

  // 人类交互状态
  /** 等待人类出牌 */
  _pendingPlayCard: { resolve: (cardId: number, targetId: number) => void } | null = null
  _lastPlayResult = false
  /** 等待人类弃牌 */
  _pendingDiscard: { resolve: (cardIds: number[]) => void } | null = null
  /** 可用的卡牌列表（供前端展示） */
  availableCards: { id: number; name: string; suit: string; number: number; usable: boolean }[] = []
  availableTargets: { id: number; name: string }[] = []

  // 回调
  onStateChange?: () => void

  constructor(playerNames: string[]) {
    this.players = playerNames.map((name, i) => new GamePlayer(name, i, this))
    this.drawPile = []
    this.discardPile = []
    this.roundNumber = 1
    this.currentTurn = 0
    this.over = false
    this.winner = ''
  }

  // ==================== 开局 ====================

  async startGame() {
    // 构建牌堆
    this.drawPile = buildDeck()
    this.shuffle()

    // 发初始手牌
    for (const p of this.players) {
      p.handCards.push(...this.drawCards(4))
    }

    // 开始回合循环
    await this.runGameLoop()
  }

  async runGameLoop() {
    while (!this.over) {
      const player = this.players[this.currentTurn]
      if (!player.alive) {
        this.advanceTurn()
        continue
      }

      this.roundNumber = Math.floor(this.currentTurn / this.players.length) + 1
      console.log(`=== 第 ${this.roundNumber} 轮 ===`)

      // noname: player.phase() → createEvent("phase") → event.start()
      const phaseEvent = player.phase()
      await phaseEvent.start()

      // noname step 12: phaseAfter → 下一位
      this.advanceTurn()
    }
    console.log('游戏结束')
    this.onStateChange?.()
  }

  advanceTurn() {
    const total = this.players.length
    let next = (this.currentTurn + 1) % total
    let count = 0
    while (!this.players[next].alive && count < total) {
      next = (next + 1) % total
      count++
    }
    if (count >= total) {
      this.over = true
      this.winner = '无人'
      return
    }
    this.currentTurn = next
  }

  // ==================== 牌堆操作 ====================

  shuffle() {
    for (let i = this.drawPile.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1))
      ;[this.drawPile[i], this.drawPile[j]] = [this.drawPile[j], this.drawPile[i]]
    }
  }

  drawCard(): CardDef | null {
    if (this.drawPile.length === 0) {
      if (this.discardPile.length === 0) return null
      this.drawPile = [...this.discardPile]
      this.discardPile = []
      this.shuffle()
    }
    return this.drawPile.pop()!
  }

  drawCards(count: number): CardDef[] {
    const r: CardDef[] = []
    for (let i = 0; i < count; i++) {
      const c = this.drawCard()
      if (c) r.push(c)
    }
    return r
  }

  // ==================== 卡牌使用 ====================

  getOpponent(player: GamePlayer): GamePlayer | null {
    return this.players.find(p => p.alive && p.id !== player.id) ?? null
  }

  canUseCard(player: GamePlayer, card: CardDef): boolean {
    if (card.name === '杀') return !player.shaUsed
    if (card.name === '闪') return false
    if (card.name === '桃') return player.hp < player.maxHp
    return true
  }

  useCard(player: GamePlayer, cardId: number, targetId: number): string {
    const idx = player.handCards.findIndex(c => c.id === cardId)
    if (idx === -1) return '找不到这张牌'
    const card = player.handCards.splice(idx, 1)[0]
    if (!this.canUseCard(player, card)) { player.handCards.push(card); return '不能使用' }

    const target = this.players.find(p => p.id === targetId)
    this.discardPile.push(card)

    if (card.name === '杀') {
      if (!target || !target.alive) { player.handCards.push(card); return '需要选择目标' }
      console.log(`${player.name} 对 ${target.name} 使用了杀`)
      player.shaUsed = true
      const shan = target.handCards.find(c => c.name === '闪')
      if (shan) {
        target.handCards.splice(target.handCards.indexOf(shan), 1)
        this.discardPile.push(shan)
        console.log(`${target.name} 打出闪，抵消了杀`)
      } else {
        this.dealDamage(player, target, 1)
      }
    } else if (card.name === '闪') return '闪不能主动使用'
    else if (card.name === '桃') this.recoverHp(player, 1)
    else return '该牌暂未实现'

    return ''
  }

  dealDamage(source: GamePlayer, target: GamePlayer, amount: number) {
    target.hp -= amount
    console.log(`${target.name} 受到 ${source.name} ${amount} 点伤害，HP: ${target.hp}/${target.maxHp}`)
    if (target.hp <= 0) {
      target.alive = false
      target.hp = 0
      console.log(`${target.name} 阵亡`)
      // 检查游戏结束
      const alivePlayers = this.players.filter(p => p.alive)
      if (alivePlayers.length <= 1) {
        this.over = true
        this.winner = alivePlayers[0]?.name ?? '无人'
      }
    }
  }

  recoverHp(player: GamePlayer, amount: number) {
    player.hp = Math.min(player.hp + amount, player.maxHp)
    console.log(`${player.name} 回复 ${amount} 点体力，HP: ${player.hp}/${player.maxHp}`)
  }

  discardCard(player: GamePlayer, cardId: number) {
    const idx = player.handCards.findIndex(c => c.id === cardId)
    if (idx === -1) return
    const card = player.handCards.splice(idx, 1)[0]
    this.discardPile.push(card)
    console.log(`${player.name} 弃置 ${card.suit}${card.name}${card.number}`)
  }

  // ==================== 人类交互 ====================

  async waitForPlayCard(player: GamePlayer): Promise<void> {
    // 构建可选列表
    this.availableCards = player.handCards.map(c => ({
      id: c.id, name: c.name, suit: c.suit, number: c.number, usable: this.canUseCard(player, c),
    }))
    this.availableTargets = this.players
      .filter(t => t.alive && t.id !== player.id)
      .map(t => ({ id: t.id, name: t.name }))

    this.onStateChange?.()

    return new Promise(resolve => {
      this._pendingPlayCard = {
        resolve: (cardId: number, targetId: number) => {
          this._pendingPlayCard = null
          const err = this.useCard(player, cardId, targetId)
          this._lastPlayResult = !err
          resolve()
        },
      }
    })
  }

  /** 前端调用：人类选择出牌 */
  humanPlayCard(cardId: number, targetId: number) {
    this._pendingPlayCard?.resolve(cardId, targetId)
  }

  /** 前端调用：人类结束出牌 */
  humanEndPlay() {
    this._lastPlayResult = false
    this._pendingPlayCard?.resolve(0, 0)
  }

  async waitForDiscard(player: GamePlayer, count: number): Promise<void> {
    this.availableCards = player.handCards.map(c => ({
      id: c.id, name: c.name, suit: c.suit, number: c.number, usable: true,
    }))
    this.availableTargets = []
    this.onStateChange?.()

    return new Promise(resolve => {
      this._pendingDiscard = {
        resolve: (cardIds: number[]) => {
          this._pendingDiscard = null
          for (const id of cardIds) {
            this.discardCard(player, id)
          }
          resolve()
        },
      }
    })
  }

  /** 前端调用：人类选择弃牌 */
  humanDiscardCards(cardIds: number[]) {
    this._pendingDiscard?.resolve(cardIds)
  }

  currentPlayer(): GamePlayer {
    return this.players[this.currentTurn]
  }
}
