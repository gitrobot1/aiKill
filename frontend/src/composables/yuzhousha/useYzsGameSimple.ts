/**
 * useYzsGameSimple — 把 GameEngine 映射到 Yzs 组件需要的接口
 *
 * 提供 YZS_GAME_KEY inject 体系，让 YzsLayout1v1、YzsSeatPanel、
 * YzsHandZone、YzsActionBar、YzsArenaCenter、YzsGameLog 等组件
 * 可以复用 card 项目的 UI。
 *
 * 不依赖 WebSocket、API、定时器，纯前端驱动。
 */

import { computed, provide, inject, reactive, ref, nextTick, type InjectionKey, type Ref, type ComputedRef } from 'vue'
import type { YzsCard, YzsPlayer, YzsCharacter, YzsSkillMeta, GameLogEntry } from '../../types/yuzhousha'
import { GameEngine, type CardDef, type Player, type GameState } from '../../game/engine'
import { suitColor } from '../../constants/games'
import { animateYzsShaFlyBolt, animateYzsHitSlash, animateYzsPlayEvent, animateYzsDiscardBatch, animateYzsDrawBatch } from './useYzsPlayAnimation'

// ========== YZS_GAME_KEY ==========

interface YzsGameCtx {
  // 状态
  state: Ref<YzsGameStateAdapted | null>
  loading: Ref<boolean>
  isDealing: Ref<boolean>
  isAnimating: Ref<boolean>
  isFinished: ComputedRef<boolean>

  // 座位
  mySeat: Ref<number>
  seatAt: (seat: number) => YzsPlayer | null
  opponentSeat: ComputedRef<number>

  // 玩家
  myPlayer: ComputedRef<YzsPlayer | null>
  myHand: ComputedRef<YzsCard[]>

  // 阶段判定
  isMyTurn: ComputedRef<boolean>
  isMyPlay: ComputedRef<boolean>
  isMyDiscard: ComputedRef<boolean>
  isMyResponse: ComputedRef<boolean>
  isMyPrepare: ComputedRef<boolean>
  isMyDraw: ComputedRef<boolean>
  isMyDrawPhase: ComputedRef<boolean>

  // 交互
  canInteract: ComputedRef<boolean>
  selectedId: Ref<string>
  selectedDiscardIds: Ref<string[]>
  selectCard: (cardId: string) => void
  submitPlayCard: () => void
  submitEndTurn: () => void
  submitCancelResponse: () => void

  // 手牌排列
  handLayoutStyle: ComputedRef<Record<string, string>>

  // 提示
  centerHint: ComputedRef<string>
  tableActionHint: Ref<string>
  discardNeeded: ComputedRef<number>
  showActionButton: ComputedRef<boolean>

  // 日志
  gameLog: ComputedRef<GameLogEntry[]>

  // 目标选择
  shaTarget: Ref<number | null>
  isSeatTargetable: (seat: number) => boolean
  onTargetSeat: (seat: number) => void

  // 座位面板
  seatPanelClass: (seat: number, isTeammate?: boolean, seatRole?: string) => Record<string, boolean>

  // 卡牌判断
  cardPlaysAsSha: (card: YzsCard) => boolean
  cardPlaysAsShan: (card: YzsCard) => boolean
  isRedCard: (card: YzsCard) => boolean
  isBlackCard: (card: YzsCard) => boolean

  // 装备/武器
  equippedCards: (player: YzsPlayer | null) => YzsCard[]
  equipTagTitle: (card: YzsCard) => string
  equipTagLabel: (card: YzsCard) => string
  weaponRange: (kind?: string) => string

  // 技能（暂无武将，返回空）
  myCharacterSkills: ComputedRef<YzsSkillMeta[]>
  activatableSkillIds: ComputedRef<Set<string>>
  activeViewAs: Ref<null>
  hasActiveToggleSkill: ComputedRef<boolean>
  activeToggleSkillName: ComputedRef<string>
  isSkillActivatable: (skill: YzsSkillMeta) => boolean

  // 桌面展示牌
  displayedTableCards: Ref<YzsCard[]>

  // DOM refs
  handAreaRef: Ref<HTMLElement | null>
  drawAreaRef: Ref<HTMLElement | null>
  playAreaRef: Ref<HTMLElement | null>
  tableWrapRef: Ref<HTMLElement | null>

  // 特殊模式（暂无）
  tiesuoMode: Ref<boolean>
  tiesuoTargets: Ref<number[]>
  handleSeatTarget: (seat: number) => void

  // 简易操作
  act: (fn: () => void) => void
  restart: () => void

  // 直接暴露引擎引用
  engine: GameEngine
}

export const YZS_GAME_KEY_SIMPLE: InjectionKey<YzsGameCtx> = Symbol('yzsGame')

export function provideYzsGameSimple(ctx: YzsGameCtx) {
  provide(YZS_GAME_KEY_SIMPLE, ctx)
}

export function useYzsGameSimpleInject(): YzsGameCtx {
  const ctx = inject(YZS_GAME_KEY_SIMPLE)
  if (!ctx) {
    throw new Error('useYzsGameSimpleInject must be used within a component that provides YZS_GAME_KEY_SIMPLE')
  }
  return ctx
}

// ========== 适配后的游戏状态类型 ==========

/** 适配后的 state，包装 GameEngine 的数据到 Yzs 组件需要的格式 */
export interface YzsGameStateAdapted {
  id: string
  mode: string
  layout_key: string
  phase: string
  draw_count: number
  discard_count: number
  players: YzsPlayer[]
  currentTurn: number
  activatable_skills: YzsSkillMeta[]
  pending: YzsPendingAdapted | null
}

export interface YzsPendingAdapted {
  type: string
  skill_id?: string
  subject_seat?: number
  target_index?: number
  message?: string
}

// ========== 核心转换函数 ==========

function playerToYzsPlayer(p: Player, index: number): YzsPlayer {
  return {
    index,
    name: p.name,
    is_ai: index !== 0,
    character: {
      id: `hero_${index}`,
      name: p.name,
      max_hp: p.maxHp,
    },
    hp: p.hp,
    max_hp: p.maxHp,
    hand_count: p.handCards.length,
    sha_used_this_turn: p.shaUsed,
    skill_counters: p.chained ? { chained: 1 } : {},
    hand: p.handCards.map(cardToYzsCard),
  }
}

function cardToYzsCard(c: CardDef): YzsCard {
  const kindMap: Record<string, string> = { '杀': 'sha', '闪': 'shan', '桃': 'tao' }
  // suit 转换: Unicode → 单字母编码（兼容 card 项目的 suitColor/suitSymbol）
  const suitMap: Record<string, string> = { '♠': 'S', '♥': 'H', '♣': 'C', '♦': 'D' }
  return {
    id: String(c.id),
    kind: kindMap[c.name] ?? c.name,
    suit: suitMap[c.suit] ?? c.suit,
    rank: c.number,
    label: `${c.number}`,
    name: c.name,
  }
}

// ========== 工厂函数 ==========

export function useYzsGameSimple(engine: GameEngine): YzsGameCtx {
  // 把 engine.state 替换为 reactive，让 Vue 的 computed 能追踪变化
  const reactiveState = reactive(engine.state) as GameState
  engine.state = reactiveState

  const loading = ref(false)
  const isDealing = ref(false)
  const isAnimating = ref(false)
  const selectedId = ref('')
  const selectedDiscardIds = ref<string[]>([])
  const shaTarget = ref<number | null>(null)
  const tableActionHint = ref('')

  // ===== 摸牌动画拦截 =====
  engine.onDrawCards = async (player, count, done) => {
    isAnimating.value = true
    const seat = player.seat
    engine.log(`${player.name} 摸了 ${count} 张牌`)
    await animateYzsDrawBatch(
      drawAreaRef.value, seat, count, mySeat.value, handAreaRef.value,
      () => {
        const cards = engine.drawCards(count)
        player.handCards.push(...cards)
      },
    )
    isAnimating.value = false
    done()
    refresh()
  }

  // DOM refs
  const handAreaRef = ref<HTMLElement | null>(null)
  const drawAreaRef = ref<HTMLElement | null>(null)
  const playAreaRef = ref<HTMLElement | null>(null)
  const tableWrapRef = ref<HTMLElement | null>(null)

  // 特殊模式
  const tiesuoMode = ref(false)
  const tiesuoTargets = ref<number[]>([])

  // 手牌排列样式（来自 card 项目 useYzsGame）
  const YZS_CARD_WIDTH = 64
  const handLayoutStyle = computed(() => {
    const count = myHand.value.length
    if (count <= 1) {
      return {
        '--hand-step': `${YZS_CARD_WIDTH}px`,
        '--hand-card-width': `${YZS_CARD_WIDTH}px`,
      }
    }
    const maxSpan = 380
    const step = Math.min(42, Math.max(26, (maxSpan - YZS_CARD_WIDTH) / (count - 1)))
    return {
      '--hand-step': `${Math.round(step)}px`,
      '--hand-card-width': `${YZS_CARD_WIDTH}px`,
    }
  })

  // 桌面展示牌（动画会动态增删）
  const displayedTableCards = ref<YzsCard[]>([])

  // tick 计数器用于触发响应式更新（兼容非 state 属性的手动刷新）
  const tick = ref(0)
  function refresh() { tick.value++ }

  // ===== state 适配 =====
  const state = computed<YzsGameStateAdapted | null>(() => {
    const gs = engine.state // 现在 gs 是 reactive，Vue 自动追踪
    return {
      id: 'local_game',
      mode: 'solo',
      layout_key: 'solo_1v1',
      phase: gs.phase,
      draw_count: gs.drawPile.length,
      discard_count: gs.discardPile.length,
      players: gs.players.map((p, i) => playerToYzsPlayer(p, i)),
      currentTurn: gs.currentTurn,
      activatable_skills: [],
      pending: gs.prompt ? {
        type: gs.prompt.type,
        message: gs.prompt.message,
      } : null,
    }
  })

  // ===== 座位 =====
  const mySeat = ref(0)
  const opponentSeat = computed(() => {
    const gs = engine.state
    for (let i = 1; i < gs.players.length; i++) {
      if (gs.players[i].alive) return i
    }
    return 1
  })

  function seatAt(seat: number): YzsPlayer | null {
    const gs = engine.state
    if (seat < 0 || seat >= gs.players.length) return null
    return playerToYzsPlayer(gs.players[seat], seat)
  }

  // ===== 玩家 =====
  const myPlayer = computed(() => seatAt(mySeat.value))
  const myHand = computed(() => engine.state.players[mySeat.value]?.handCards.map(cardToYzsCard) ?? [])

  // ===== 阶段判定 =====
  const currentPlayerId = computed(() => engine.state.currentTurn)
  const promptType = computed(() => engine.state.prompt?.type ?? '')

  const isMyTurn = computed(() => currentPlayerId.value === mySeat.value)
  const isMyPlay = computed(() => isMyTurn.value && promptType.value === 'play_card')
  const isMyDiscard = computed(() => isMyTurn.value && promptType.value === 'discard')
  const isMyResponse = computed(() => false) // 暂无响应系统
  const isMyPrepare = computed(() => isMyTurn.value && !promptType.value) // 近似
  const isMyDraw = computed(() => false)
  const isMyDrawPhase = computed(() => false)
  const isFinished = computed(() => engine.state.over)

  // ===== 交互 =====
  const canInteract = computed(() => {
    if (engine.state.over) return false
    if (!isMyTurn.value) return false
    return isMyPlay.value || isMyDiscard.value
  })

  function selectCard(cardId: string) {
    if (!canInteract.value) return
    if (promptType.value === 'discard') {
      const set = new Set(selectedDiscardIds.value)
      if (set.has(cardId)) set.delete(cardId)
      else if (set.size < discardNeeded.value) set.add(cardId)
      selectedDiscardIds.value = [...set]
    } else {
      selectedId.value = selectedId.value === cardId ? '' : cardId
    }
    refresh()
  }

  async function submitPlayCard() {
    const gs = engine.state
    if (promptType.value === 'play_card') {
      const cardId = parseInt(selectedId.value)
      if (!cardId) return
      const targetSeat = shaTarget.value !== null ? shaTarget.value : opponentSeat.value
      const targetId = gs.players[targetSeat]?.id
      if (!targetId) return

      // 记录结算前的状态
      const targetBefore = gs.players[targetSeat]
      const hpBefore = targetBefore?.hp ?? 0
      const targetHandBefore = [...targetBefore.handCards]
      const card = gs.players[mySeat.value].handCards.find(c => c.id === cardId)
      const cardName = card?.name ?? ''

      // Step 1: 先结算（同步，结果已在 state 中）
      const err = engine.useCard(gs.players[mySeat.value], cardId, targetId)
      if (err) { tableActionHint.value = err; setTimeout(() => { tableActionHint.value = '' }, 2000); return }

      const targetAfter = gs.players[targetSeat]
      const hpAfter = targetAfter?.hp ?? 0
      const actuallyHit = cardName === '杀' && hpAfter < hpBefore
      // 检测对手是否出闪
      const shanPlayed = cardName === '杀' && !actuallyHit &&
        targetHandBefore.length > targetAfter.handCards.length &&
        targetHandBefore.some(c => c.name === '闪' && !targetAfter.handCards.find(a => a.id === c.id))

      selectedId.value = ''
      shaTarget.value = null

      // Step 2: 播动画（基于结算结果）
      isAnimating.value = true

      // 出牌动画：牌飞向桌面
      if (card && playAreaRef.value) {
        const yzsCard = cardToYzsCard(card)
        await animateYzsPlayEvent(
          { type: 'discard', card: yzsCard, player_index: mySeat.value } as any,
          playAreaRef.value, mySeat.value,
        )
        displayedTableCards.value = [...displayedTableCards.value, yzsCard]
      }

      if (cardName === '杀') {
        if (shanPlayed) {
          // 对手出闪：找出被移除的闪牌，播动画叠到桌面
          const playedShan = targetHandBefore.find(c => c.name === '闪' && !targetAfter.handCards.find(a => a.id === c.id))
          if (playedShan && playAreaRef.value) {
            const yzsShan = cardToYzsCard(playedShan)
            await animateYzsPlayEvent(
              { type: 'discard', card: yzsShan, player_index: targetSeat } as any,
              playAreaRef.value, mySeat.value,
            )
            displayedTableCards.value = [...displayedTableCards.value, yzsShan]
          }
          // 被闪抵消，不播飞线和扣血
        } else {
          // 飞线动画
          await animateYzsShaFlyBolt(
            mySeat.value, targetSeat, mySeat.value,
            handAreaRef.value, 'dash-flow', tableWrapRef.value,
          )
          if (actuallyHit) {
            await animateYzsHitSlash(targetSeat, tableWrapRef.value)
          }
        }
      }

      isAnimating.value = false

      refresh()
      // 出牌后如果回合切换了（比如玩家死亡），触发 AI
      if (!gs.over && gs.currentTurn !== mySeat.value) {
        await sleep(200)
        await runAiTurn()
      }
    } else if (promptType.value === 'discard') {
      const cardIds = selectedDiscardIds.value.map(Number)
      const cards = gs.players[mySeat.value].handCards.filter(c => cardIds.includes(c.id))

      const err = engine.discardCards(gs.players[mySeat.value], cardIds)
      if (err) { tableActionHint.value = err; setTimeout(() => { tableActionHint.value = '' }, 2000) }

      // 弃牌动画
      if (playAreaRef.value && cards.length > 0) {
        isAnimating.value = true
        const yzsCards = cards.map(cardToYzsCard)
        const events = yzsCards.map(c => ({ type: 'discard' as const, card: c, player_index: mySeat.value }))
        await animateYzsDiscardBatch(events as any, playAreaRef.value, mySeat.value, handAreaRef.value, () => {
          displayedTableCards.value = [...displayedTableCards.value, ...yzsCards]
        })
        isAnimating.value = false
      }

      selectedDiscardIds.value = []
      refresh()
    }
  }

  async function submitEndTurn() {
    engine.endPlayPhase()
    selectedId.value = ''
    selectedDiscardIds.value = []
    shaTarget.value = null
    refresh()
    // 等一帧让 UI 更新
    await sleep(100)
    // AI 自动出牌
    await runAiTurn()
  }

  function submitCancelResponse() {
    // 暂无响应系统
  }

  // ===== AI 自动出牌（对齐 noname chooseToUse + phaseUse goto(3) 模式） =====
  // noname: phaseUse step 3 → chooseToUse → step 4 → if result.bool → goto(3)
  // AI 路径：chooseToUse 内部 event.result="ai" → step 1 → ai.basic.chooseCard → ui.click.ok/cancel
  async function runAiTurn() {
    const gs = engine.state
    console.log('[AI] runAiTurn entry, currentTurn=', gs.currentTurn, 'mySeat=', mySeat.value, 'over=', gs.over, 'prompt=', gs.prompt?.type)
    if (gs.over) return
    if (gs.currentTurn === mySeat.value) { refresh(); return }

    const p = gs.prompt
    const aiPlayer = gs.players[gs.currentTurn]
    if (!p || !aiPlayer?.alive) { console.log('[AI] no prompt or dead, abort'); refresh(); return }

    // ===== noname: chooseToUse 的 AI 分支 =====
    if (p.type === 'play_card') {
      // 找一张可用的杀
      const sha = aiPlayer.handCards.find(c => c.name === '杀' && engine.canUseCard(aiPlayer, c))

      if (sha) {
        // noname: ai.basic.chooseCard → ai.basic.chooseTarget → ui.click.ok()
        const target = gs.players[mySeat.value]
        const hpBefore = target?.hp ?? 0
        const targetHandBefore = [...target.handCards]

        engine.useCard(aiPlayer, sha.id, target.id) // 同步结算

        const targetHandAfter = target.handCards
        const shanPlayed = targetHandBefore.length > targetHandAfter.length &&
          targetHandBefore.some(c => c.name === '闪' && !targetHandAfter.find(a => a.id === c.id))
        const actuallyHit = (target?.hp ?? 0) < hpBefore

        // 动画
        await playAIAnimation(sha, shanPlayed, actuallyHit, targetHandBefore, targetHandAfter)

        refresh()
        // noname: phaseUse step 4 → result.bool → goto(3) 继续出牌
        await runAiTurn()
      } else {
        // noname: ui.click.cancel() → result.bool=false → 出牌阶段结束
        engine.endPlayPhase()
        refresh()
        await sleep(200)
        // 递归处理后续阶段
        await runAiTurn()
      }
    } else if (p.type === 'discard') {
      // noname: 弃牌阶段，AI 自动弃牌
      const aiPlayer = gs.players[gs.currentTurn]
      const discardCards = [...aiPlayer.handCards].sort((a, b) => a.number - b.number)
      const cardIds = discardCards.slice(0, p.minCount).map(c => c.id)

      if (playAreaRef.value && cardIds.length > 0) {
        try {
          isAnimating.value = true
          const yzsCards = discardCards.slice(0, p.minCount).map(cardToYzsCard)
          const events = yzsCards.map(c => ({ type: 'discard' as const, card: c, player_index: gs.currentTurn }))
          await animateYzsDiscardBatch(events as any, playAreaRef.value, mySeat.value, handAreaRef.value, () => {
            displayedTableCards.value = [...displayedTableCards.value, ...yzsCards]
          })
        } finally {
          isAnimating.value = false
        }
      }
      engine.discardCards(aiPlayer, cardIds)
      refresh()
    }
  }

  /** AI 出牌动画 */
  async function playAIAnimation(
    sha: CardDef, shanPlayed: boolean, actuallyHit: boolean,
    targetHandBefore: CardDef[], targetHandAfter: CardDef[],
  ) {
    const gs = engine.state
    try {
      isAnimating.value = true
      // 1. 出杀牌飞到桌面
      if (playAreaRef.value) {
        await animateYzsPlayEvent(
          { type: 'discard', card: cardToYzsCard(sha), player_index: gs.currentTurn } as any,
          playAreaRef.value, mySeat.value,
        )
        displayedTableCards.value = [...displayedTableCards.value, cardToYzsCard(sha)]
      }
      if (shanPlayed) {
        // 2. 对手出闪
        const playedShan = targetHandBefore.find(c => c.name === '闪' && !targetHandAfter.find(a => a.id === c.id))
        if (playedShan && playAreaRef.value) {
          await animateYzsPlayEvent(
            { type: 'discard', card: cardToYzsCard(playedShan), player_index: mySeat.value } as any,
            playAreaRef.value, mySeat.value,
          )
          displayedTableCards.value = [...displayedTableCards.value, cardToYzsCard(playedShan)]
        }
      } else {
        // 3. 飞线 + 扣血
        await animateYzsShaFlyBolt(
          gs.currentTurn, mySeat.value, mySeat.value,
          handAreaRef.value, 'dash-flow', tableWrapRef.value,
        )
        if (actuallyHit) {
          await animateYzsHitSlash(mySeat.value, tableWrapRef.value)
        }
      }
      await sleep(300)
    } catch (e) {
      console.error('[AI] animation error:', e)
    } finally {
      isAnimating.value = false
    }
  }

  function sleep(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms))
  }

  // ===== 提示 =====
  const centerHint = computed(() => {
    const gs = engine.state
    if (gs.over) return '游戏结束'
    if (gs.prompt?.message) return gs.prompt.message
    return `${gs.players[gs.currentTurn]?.name ?? ''} 的回合`
  })

  const discardNeeded = computed(() => {
    const p = engine.state.prompt
    return p?.type === 'discard' ? p.minCount : 0
  })

  const showActionButton = computed(() => {
    return isMyPlay.value || isMyDiscard.value || isMyDrawPhase.value || isMyPrepare.value || isMyDraw.value
  })

  // ===== 日志 =====
  const gameLog = computed<GameLogEntry[]>(() =>
    engine.state.gameLog.map(msg => ({ msg }))
  )

  // ===== 目标选择 =====
  function isSeatTargetable(seat: number): boolean {
    if (!isMyPlay.value) return false
    const gs = engine.state
    const p = gs.players[seat]
    return p?.alive && seat !== mySeat.value
  }

  function onTargetSeat(seat: number) {
    shaTarget.value = seat
    refresh()
  }

  function handleSeatTarget(seat: number) {
    if (tiesuoMode.value) {
      const set = new Set(tiesuoTargets.value)
      if (set.has(seat)) set.delete(seat)
      else set.add(seat)
      tiesuoTargets.value = [...set]
    } else {
      onTargetSeat(seat)
    }
  }

  // ===== 座位面板样式 =====
  function seatPanelClass(seat: number, isTeammate?: boolean, seatRole?: string): Record<string, boolean> {
    const gs = engine.state
    const p = gs.players[seat]
    return {
      'yzs__hero-card--active': seat === gs.currentTurn && !gs.over,
      'yzs__hero-card--dead': p ? !p.alive : false,
      'yzs__hero-card--targetable': isSeatTargetable(seat),
      'yzs__hero-card--targeted': shaTarget.value === seat,
      'yzs__hero-card--selected': shaTarget.value === seat,
    }
  }

  // ===== 卡牌判断 =====
  function cardPlaysAsSha(_card: YzsCard): boolean { return false }
  function cardPlaysAsShan(_card: YzsCard): boolean { return false }
  function isRedCard(card: YzsCard): boolean { return card.suit === '♥' || card.suit === '♦' }
  function isBlackCard(card: YzsCard): boolean { return card.suit === '♠' || card.suit === '♣' }

  // ===== 装备/武器 =====
  function equippedCards(_player: YzsPlayer | null): YzsCard[] { return [] }
  function equipTagTitle(_card: YzsCard): string { return '' }
  function equipTagLabel(_card: YzsCard): string { return '' }
  function weaponRange(_kind?: string): string { return '' }

  // ===== 技能 =====
  const myCharacterSkills = computed<YzsSkillMeta[]>(() => [])
  const activatableSkillIds = computed<Set<string>>(() => new Set())
  const activeViewAs = ref(null)
  const hasActiveToggleSkill = computed(() => false)
  const activeToggleSkillName = computed(() => '')
  function isSkillActivatable(_skill: YzsSkillMeta): boolean { return false }

  // ===== 简易操作 =====
  function act(fn: () => void) { fn() }

  async function restart() {
    const names = engine.state.players.map(p => p.name)
    const newEngine = new GameEngine(names)
    newEngine.initGame()
    // 替换 state
    Object.assign(engine.state, newEngine.state)
    selectedId.value = ''
    selectedDiscardIds.value = []
    shaTarget.value = null
    refresh()

    // 发牌动画
    isDealing.value = true
    isAnimating.value = true
    await new Promise(r => setTimeout(r, 200))
    await animateYzsDrawBatch(drawAreaRef.value, 0, 4, 0, handAreaRef.value, () => {
      engine.state.players[0].handCards.push(...engine.drawCards(4))
    })
    await new Promise(r => setTimeout(r, 100))
    await animateYzsDrawBatch(drawAreaRef.value, 1, 4, 0, handAreaRef.value, () => {
      engine.state.players[1].handCards.push(...engine.drawCards(4))
    })
    isDealing.value = false
    isAnimating.value = false

    engine.runPhase()
    refresh()
    if (engine.state.currentTurn !== mySeat.value) {
      await sleep(500)
      await runAiTurn()
    }
  }

  // ===== 初始化 =====
  // 不在初始化时触发 AI（由 GameView 的发牌动画完成后触发）

  return {
    state, loading, isDealing, isAnimating, isFinished,
    mySeat, seatAt, opponentSeat,
    myPlayer, myHand, handLayoutStyle,
    isMyTurn, isMyPlay, isMyDiscard, isMyResponse, isMyPrepare, isMyDraw, isMyDrawPhase,
    canInteract, selectedId, selectedDiscardIds, selectCard, submitPlayCard, submitEndTurn, submitCancelResponse,
    centerHint, tableActionHint, discardNeeded, showActionButton,
    gameLog, displayedTableCards,
    shaTarget, isSeatTargetable, onTargetSeat,
    seatPanelClass,
    cardPlaysAsSha, cardPlaysAsShan, isRedCard, isBlackCard,
    equippedCards, equipTagTitle, equipTagLabel, weaponRange,
    myCharacterSkills, activatableSkillIds, activeViewAs, hasActiveToggleSkill, activeToggleSkillName, isSkillActivatable,
    handAreaRef, drawAreaRef, playAreaRef, tableWrapRef,
    tiesuoMode, tiesuoTargets, handleSeatTarget,
    act, restart,
    engine,
  }
}
