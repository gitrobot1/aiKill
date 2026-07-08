/**
 * Game - 移植自 noname game/index.js
 * 
 * 核心流程:
 * - startGame(): 发牌 → phaseLoop
 * - phaseLoop(): 遍历玩家 → player.phase() → 下一人
 * - player.phase(): 使用 content.ts 中的 phaseContent
 */

import { CardPile, type CardDef } from './card'
import { createPlayer, Player } from './player'
import { createEvent } from './event'
import { phaseContent } from './content'

export class Game {
  // ===== 旧接口兼容 =====
  players: Player[]
  currentTurn = 0
  roundNumber = 1
  over = false
  winner = ''
  onStateChange?: () => void
  availableCards: { id: number; name: string; suit: string; number: number; usable: boolean }[] = []
  availableTargets: { id: number; name: string }[] = []

  _pendingPlayCard: { resolve: (cardId: number, targetId: number) => void } | null = null
  _pendingDiscard: { resolve: (cardIds: number[]) => void } | null = null
  _lastPlayResult = false

  // ===== 内部 =====
  cardPile: CardPile

  // 卡牌中文名映射（noname translate.js）
  private _cardNameCN: Record<string, string> = {
    sha: '杀', shan: '闪', tao: '桃', jiu: '酒',
    wuzhong: '无中', guohe: '过河', shunshou: '顺手', juedou: '决斗',
    nanman: '南蛮', wanjian: '万箭', wugu: '五谷', taoyuan: '桃园', jiedao: '借刀', wuxie: '无懈',
  }

  constructor(playerNames: string[]) {
    this.players = playerNames.map((name, i) => new Player(createPlayer(name, i, 4, [], i !== 0)))
    this.cardPile = new CardPile()
  }

  // ============================================================
  // 开局
  // ============================================================

  async startGame(): Promise<void> {
    console.log('[startGame] 开始, players=', this.players.length)
    // 发初始手牌（4张），带动画
    for (const p of this.players) {
      if (this.onDrawAnim) await this.onDrawAnim(p, 4)
      p.state.handCards = this.cardPile.draw(4)
      console.log(`[startGame] ${p.state.name} 手牌: ${p.state.handCards.map(c => `${c.suit}${c.name}`).join(', ')}`)
      this.onStateChange?.()
    }
    console.log('[startGame] 发牌完成, 开始回合循环')

    // noname: phaseLoop
    await this._phaseLoop()
  }

  // ============================================================
  // phaseLoop（noname content.js 3028-3051）
  // ============================================================

  private async _phaseLoop(): Promise<void> {
    while (!this.over) {
      const player = this.players[this.currentTurn]
      if (!player.state.alive) {
        this._nextTurn()
        continue
      }

      this.roundNumber = Math.floor(this.currentTurn / this.players.length) + 1
      console.log(`=== 第 ${this.roundNumber} 轮, ${player.state.name} 的回合 ===`)
      this.onStateChange?.()

      // noname: player.phase() → event.start()
      const phaseEvent = createEvent('phase')
      phaseEvent.player = player
      phaseEvent.setContent(phaseContent(player, this))
      await phaseEvent.start()

      // noname: 下一玩家
      this._nextTurn()
      this.onStateChange?.()
    }

    console.log('游戏结束:', this.winner)
  }

  // ============================================================
  // 人类交互（被 content.ts 中的 chooseToUseContent 调用）
  // ============================================================

  async _humanWaitPlayCard(player: Player): Promise<boolean> {
    return new Promise(resolve => {
      this._pendingPlayCard = {
        resolve: async (cardId: number, targetId: number) => {
          this._pendingPlayCard = null
          if (cardId === 0) {
            this._lastPlayResult = false
            resolve(false)
            return
          }
          const card = player.state.handCards.find(c => Number(c.id) === cardId)
          const target = this.players.find(p => p.state.id === targetId)
          if (card && target) {
            await this._useCard(player, card, target)
            this._lastPlayResult = true
            resolve(true)
          } else {
            this._lastPlayResult = false
            resolve(false)
          }
        },
      }
      this.availableCards = player.state.handCards.map(c => ({
        id: Number(c.id), name: c.name, suit: c.suit, number: c.number,
        usable: this.canUseCard(player, c),
      }))
      this.availableTargets = this.players
        .filter(t => t.state.alive && t !== player)
        .map(t => ({ id: t.state.id, name: t.state.name }))
      setTimeout(() => this.onStateChange?.(), 0)
    })
  }

  async _humanWaitDiscard(player: Player, count: number): Promise<void> {
    return new Promise(resolve => {
      this._pendingDiscard = {
        resolve: (cardIds: number[]) => {
          this._pendingDiscard = null
          const cards = cardIds
            .map(id => player.state.handCards.find(c => Number(c.id) === id))
            .filter(Boolean) as CardDef[]
          this.discardCards(player, cards)
          resolve()
        },
      }
      this.availableCards = player.state.handCards.map(c => ({
        id: Number(c.id), name: c.name, suit: c.suit, number: c.number, usable: true,
      }))
      setTimeout(() => this.onStateChange?.(), 0)
    })
  }

  // ============================================================
  // 旧接口
  // ============================================================

  humanPlayCard(cardId: number, targetId: number): void {
    this._pendingPlayCard?.resolve(cardId, targetId)
  }

  humanEndPlay(): void {
    this._pendingPlayCard?.resolve(0, 0)
  }

  humanDiscardCards(cardIds: number[]): void {
    this._pendingDiscard?.resolve(cardIds)
  }

  // ============================================================
  // 动画回调钩子
  // ============================================================
  onDrawAnim?: (player: Player, count: number) => Promise<void>
  onPlayAnim?: (player: Player, card: CardDef) => Promise<void>
  onDiscardAnim?: (player: Player, cards: CardDef[]) => Promise<void>
  onHitAnim?: (player: Player) => Promise<void>

  // ============================================================
  // 五谷丰登交互
  // ============================================================
  onWuguPick?: (cards: CardDef[], callback: (card: CardDef | null) => void) => void

  // ============================================================
  // CardPicker 交互（使用者选目标的牌）
  // ============================================================
  onPickCard?: (target: Player, visible: boolean, callback: (card: CardDef | null) => void) => void
  onChooseZone?: (target: Player, callback: (zone: 'hand' | 'equip') => void) => void

  private async _humanChooseZone(player: Player, target: Player): Promise<'hand' | 'equip' | null> {
    if (!this.onChooseZone) return null
    return new Promise(resolve => {
      this.onChooseZone!(target, (zone) => resolve(zone))
    })
  }

  /**
   * noname: gainPlayerCard / discardPlayerCard
   * 从目标区域选一张牌
   */
  private async _pickCardFromTarget(
    player: Player, target: Player, reason: string,
    options?: { visible?: boolean; zone?: 'hand' | 'equip' | 'all' },
  ): Promise<CardDef | null> {
    const visible = options?.visible ?? false
    const zone = options?.zone ?? 'hand'

    // 收集可选牌
    let cards: CardDef[] = []
    if (zone === 'hand' || zone === 'all') {
      cards.push(...target.state.handCards)
    }
    if (zone === 'equip' || zone === 'all') {
      const eq = target.state.equipment
      if (eq.weapon) cards.push(eq.weapon)
      if (eq.armor) cards.push(eq.armor)
      if (eq.plusHorse) cards.push(eq.plusHorse)
      if (eq.minusHorse) cards.push(eq.minusHorse)
      if (eq.treasure) cards.push(eq.treasure)
    }

    if (cards.length === 0) return null

    // AI 使用：随机选一张
    if (player.state.isAI || !this.onPickCard) {
      const idx = Math.floor(Math.random() * cards.length)
      const card = cards[idx]
      this._removeCardFromTarget(target, card)
      return card
    }

    // 人类使用：弹出 CardPicker 选目标的牌
    return new Promise(resolve => {
      this.onPickCard!(target, visible, (card) => {
        if (card) {
          this._removeCardFromTarget(target, card)
        }
        resolve(card)
      })
    })
  }

  /** 从目标身上移除一张牌（手牌或装备） */
  private _removeCardFromTarget(target: Player, card: CardDef): void {
    const hi = target.state.handCards.findIndex(c => c.id === card.id)
    if (hi >= 0) { target.state.handCards.splice(hi, 1); return }
    const eq = target.state.equipment
    if (eq.weapon?.id === card.id) { eq.weapon = null; return }
    if (eq.armor?.id === card.id) { eq.armor = null; return }
    if (eq.plusHorse?.id === card.id) { eq.plusHorse = null; return }
    if (eq.minusHorse?.id === card.id) { eq.minusHorse = null; return }
    if (eq.treasure?.id === card.id) { eq.treasure = null; return }
  }

  canUseCard(player: Player, card: CardDef, target?: Player): boolean {
    if (card.name === 'sha') return !player.state.shaUsed
    if (card.name === 'tao') return player.state.hp < player.state.maxHp
    if (card.type === 'trick') return this._canUseTrick(player, card, target)
    return false
  }

  private _canUseTrick(player: Player, card: CardDef, target?: Player): boolean {
    switch (card.name) {
      case 'wuzhong': return target === undefined || target === player
      case 'guohe':
      case 'shunshou': {
        if (target === undefined) {
          return this.players.some(p => p !== player && p.state.alive && p.state.handCards.length > 0)
        }
        return target !== player && target.state.handCards.length > 0
      }
      case 'juedou': {
        if (target === undefined) return this.players.some(p => p !== player && p.state.alive)
        return target !== player
      }
      case 'nanman':
      case 'wanjian': return true
      case 'jiedao': {
        if (target === undefined) {
          return this.players.some(p => p !== player && p.state.alive && p.state.equipment.weapon !== null)
        }
        return target !== player && target.state.equipment.weapon !== null
      }
      case 'taoyuan':
      case 'wugu': return true
      case 'wuxie': return false
      default: return true
    }
  }

  // ============================================================
  // 响应系统（noname: chooseToRespond）
  // ============================================================
  _pendingRespond: { resolve: (responded: boolean) => void; cardName: string } | null = null

  async _humanWaitRespondCard(player: Player, cardName: string, _sourceName?: string): Promise<boolean> {
    const hasCard = player.state.handCards.some(c => c.name === cardName)
    if (!hasCard) return false
    return new Promise(resolve => {
      this._pendingRespond = {
        resolve: (responded: boolean) => {
          this._pendingRespond = null
          if (responded) {
            const card = player.state.handCards.find(c => c.name === cardName)
            if (card) {
              const si = player.state.handCards.indexOf(card)
              player.state.handCards.splice(si, 1)
              this.cardPile.discard([card])
              console.log(`${player.state.name} 打出 ${card.suit}${cardName}${card.number}`)
            }
          }
          resolve(responded)
        },
        cardName,
      }
      this.onStateChange?.()
    })
  }

  humanRespondCard(): void {
    this._pendingRespond?.resolve(true)
  }

  humanRespondPass(): void {
    this._pendingRespond?.resolve(false)
  }

  // ============================================================
  // 卡牌使用
  // ============================================================

  async _useCard(player: Player, card: CardDef, target: Player): Promise<void> {
    console.log(`[_useCard] player=${player.state.name} card=${card.name} target=${target.state.name}`)
    const idx = player.state.handCards.findIndex(c => c.id === card.id)
    if (idx < 0) { console.log(`[_useCard] card not found in hand`); return }
    player.state.handCards.splice(idx, 1)
    this.cardPile.discard([card])
    this.onStateChange?.() // 手牌已移除

    if (this.onPlayAnim) await this.onPlayAnim(player, card)

    console.log(`${player.state.name} 使用了 ${card.suit}${card.name}${card.number}`)

    if (card.name === 'sha') {
      player.state.shaUsed = true
      console.log(`${player.state.name} 对 ${target.state.name} 使用杀`)
      if (!target.state.isAI) {
        const responded = await this._humanWaitRespondCard(target, 'shan', '杀')
        if (responded) return
      } else {
        const shan = target.state.handCards.find(c => c.name === 'shan')
        if (shan) {
          const si = target.state.handCards.indexOf(shan)
          target.state.handCards.splice(si, 1)
          this.cardPile.discard([shan])
          console.log(`${target.state.name} 打出 ${shan.suit}闪，抵消了杀`)
          return
        }
      }
      console.log(`${target.state.name} 没有出闪`)
      await this._dealDamage(player, target, 1)
    } else if (card.name === 'tao') {
      console.log(`${player.state.name} 使用桃，回复 1 点体力`)
      target.state.hp = Math.min(target.state.hp + 1, target.state.maxHp)
      this.onStateChange?.()
    } else if (card.name === 'wuzhong') {
      console.log(`${player.state.name} 使用无中生有，摸2张牌`)
      const drawn = this.cardPile.draw(2)
      player.state.handCards.push(...drawn)
      this.onStateChange?.()
      if (this.onDrawAnim) await this.onDrawAnim(player, 2)
    } else if (card.name === 'guohe') {
      console.log(`${player.state.name} 对 ${target.state.name} 使用过河拆桥`)
      const hasHand = target.state.handCards.length > 0
      const eq = target.state.equipment
      const hasEquip = !!(eq.weapon || eq.armor || eq.plusHorse || eq.minusHorse || eq.treasure)
      let zone: 'hand' | 'equip' | 'all' = 'all'
      if (hasHand && hasEquip) {
        if (!player.state.isAI) {
          zone = await this._humanChooseZone(player, target) ?? 'all'
        } else {
          zone = Math.random() < 0.5 ? 'hand' : 'equip'
        }
      } else if (hasHand) zone = 'hand'
      else if (hasEquip) zone = 'equip'
      const visible = zone === 'equip'
      const picked = await this._pickCardFromTarget(player, target, '过河拆桥', { visible, zone })
      if (picked) {
        this.cardPile.discard([picked])
        const cn = this._cardNameCN[picked.name] ?? picked.name
        console.log(`${target.state.name} 被弃置 ${picked.suit}${cn}${picked.number}`)
      }
    } else if (card.name === 'shunshou') {
      console.log(`${player.state.name} 对 ${target.state.name} 使用顺手牵羊`)
      const picked = await this._pickCardFromTarget(player, target, '顺手牵羊', { visible: false, zone: 'all' })
      if (picked) {
        player.state.handCards.push(picked)
        this.onStateChange?.()
        const cn = this._cardNameCN[picked.name] ?? picked.name
        console.log(`${player.state.name} 获得了 ${picked.suit}${cn}${picked.number}`)
      }
    } else if (card.name === 'juedou') {
      console.log(`${player.state.name} 对 ${target.state.name} 使用决斗`)
      let currentTarget = target
      let currentSource = player
      let damaged = false
      while (!damaged) {
        if (!currentTarget.state.isAI) {
          const responded = await this._humanWaitRespondCard(currentTarget, 'sha', '决斗')
          if (!responded) {
            console.log(`${currentTarget.state.name} 没有出杀，受到伤害`)
            await this._dealDamage(currentSource, currentTarget, 1)
            damaged = true
          }
        } else {
          const sha = currentTarget.state.handCards.find(c => c.name === 'sha')
          if (sha) {
            const si = currentTarget.state.handCards.indexOf(sha)
            currentTarget.state.handCards.splice(si, 1)
            this.cardPile.discard([sha])
            console.log(`${currentTarget.state.name} 打出杀`)
          } else {
            console.log(`${currentTarget.state.name} 没有杀，受到伤害`)
            await this._dealDamage(currentSource, currentTarget, 1)
            damaged = true
          }
        }
        if (!damaged) {
          ;[currentTarget, currentSource] = [currentSource, currentTarget]
        }
      }
    } else if (card.name === 'nanman') {
      console.log(`${player.state.name} 使用南蛮入侵`)
      for (const p of this.players) {
        if (p === player || !p.state.alive) continue
        if (!p.state.isAI) {
          const responded = await this._humanWaitRespondCard(p, 'sha', '南蛮入侵')
          if (!responded) {
            console.log(`${p.state.name} 没有出杀，受到伤害`)
            await this._dealDamage(player, p, 1)
          }
        } else {
          const sha = p.state.handCards.find(c => c.name === 'sha')
          if (sha) {
            const si = p.state.handCards.indexOf(sha)
            p.state.handCards.splice(si, 1)
            this.cardPile.discard([sha])
            console.log(`${p.state.name} 打出杀`)
          } else {
            console.log(`${p.state.name} 没有杀，受到伤害`)
            await this._dealDamage(player, p, 1)
          }
        }
      }
    } else if (card.name === 'wanjian') {
      console.log(`${player.state.name} 使用万箭齐发`)
      for (const p of this.players) {
        if (p === player || !p.state.alive) continue
        if (!p.state.isAI) {
          const responded = await this._humanWaitRespondCard(p, 'shan', '万箭齐发')
          if (!responded) {
            console.log(`${p.state.name} 没有出闪，受到伤害`)
            await this._dealDamage(player, p, 1)
          }
        } else {
          const shan = p.state.handCards.find(c => c.name === 'shan')
          if (shan) {
            const si = p.state.handCards.indexOf(shan)
            p.state.handCards.splice(si, 1)
            this.cardPile.discard([shan])
            console.log(`${p.state.name} 打出闪`)
          } else {
            console.log(`${p.state.name} 没有闪，受到伤害`)
            await this._dealDamage(player, p, 1)
          }
        }
      }
    } else if (card.name === 'wugu') {
      // noname: content.js wugu — 亮出等于存活角色数的牌，按顺序每人选一张
      console.log(`${player.state.name} 使用五谷丰登`)
      const aliveCount = this.players.filter(p => p.state.alive).length
      const cards = this.cardPile.draw(aliveCount)
      console.log(`亮出 ${cards.length} 张牌: ${cards.map(c => `${c.suit}${this._cardNameCN[c.name] ?? c.name}`).join(', ')}`)

      // noname: targets 按逆时针顺序，使用者先选
      const order: Player[] = []
      order.push(player)  // 使用者先选
      for (const p of this.players) {
        if (p !== player && p.state.alive) order.push(p)
      }

      for (const picker of order) {
        if (cards.length === 0) break
        let picked: CardDef | null = null

        if (!picker.state.isAI && this.onWuguPick) {
          // 人类选牌
          picked = await new Promise(resolve => {
            this.onWuguPick!([...cards], (card) => resolve(card))
          })
        } else {
          // AI 随机选
          const idx = Math.floor(Math.random() * cards.length)
          picked = cards[idx]
        }

        if (picked) {
          const ci = cards.findIndex(c => c.id === picked!.id)
          if (ci >= 0) cards.splice(ci, 1)
          picker.state.handCards.push(picked)
          console.log(`${picker.state.name} 选择了 ${picked.suit}${this._cardNameCN[picked.name] ?? picked.name}${picked.number}`)
        }
        this.onStateChange?.()
      }

      // 剩余牌弃置
      for (const c of cards) this.cardPile.discard([c])
    } else if (card.name === 'taoyuan') {
      console.log(`${player.state.name} 使用桃园结义`)
      for (const p of this.players) {
        if (!p.state.alive) continue
        if (p.state.hp < p.state.maxHp) {
          p.state.hp = Math.min(p.state.hp + 1, p.state.maxHp)
          console.log(`${p.state.name} 回复1点体力`)
        }
      }
      this.onStateChange?.()
    }
    this.onStateChange?.()
  }

  private async _dealDamage(source: Player, target: Player, amount: number): Promise<void> {
    target.state.hp -= amount
    this.onStateChange?.()
    if (this.onHitAnim) await this.onHitAnim(target)
    if (target.state.hp <= 0) {
      target.state.hp = 0
      target.state.alive = false
      const alivePlayers = this.players.filter(p => p.state.alive)
      if (alivePlayers.length <= 1) {
        this.over = true
        this.winner = alivePlayers[0]?.state.name ?? '无人'
      }
    }
    this.onStateChange?.()
  }

  discardCards(player: Player, cards: CardDef[]): void {
    for (const card of cards) {
      const idx = player.state.handCards.findIndex(c => c.id === card.id)
      if (idx >= 0) player.state.handCards.splice(idx, 1)
    }
    this.cardPile.discard(cards)
    this.onStateChange?.()
  }

  private _nextTurn(): void {
    const total = this.players.length
    let next = (this.currentTurn + 1) % total
    let count = 0
    while (!this.players[next].state.alive && count < total) {
      next = (next + 1) % total
      count++
    }
    if (count >= total) { this.over = true; return }
    this.currentTurn = next
  }
}
