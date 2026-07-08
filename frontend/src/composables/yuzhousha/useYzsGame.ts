import {
  computed,
  inject,
  onMounted,
  onUnmounted,
  provide,
  ref,
  watch,
  type InjectionKey,
} from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePhaseTimer } from '../usePhaseTimer'
import { useYuzhoushaGameSocket } from '../useYuzhoushaSocket'
import { useYzsTargeting } from './useYzsTargeting'
import { useYzsHints } from './useYzsHints'
import { useYzsAnimations } from './useYzsAnimations'
import { createStatesync, createPollFallback, type StatesyncDeps } from './useYzsStatesync'
import { useYzsWugu as useYzsWuguFn } from './useYzsWugu'
import { useYzsPeekdeck, type PeekdeckDeps } from './useYzsPeekdeck'
import { useYzsCards, type YzsCardDeps } from './useYzsCards'
import {
  equipSlotOf,
  equippedCards,
  judgeAreaCards,
  removeJudgeCardFromPlayer,
  removeKnownCardFromPlayer,
  trickStaysInJudge,
} from './playerCardHelpers'
import { showToast } from '../useToast'
import {
  equipDisplaySummary,
  equipMetaForKind,
  weaponMetaForKind,
  weaponRangeForKind,
} from '../../constants/yzsWeapons'
import { skillBlockedInMode } from '../../constants/yzsModes'
import {
  discardYuzhoushaCards,
  endYuzhoushaPlay,
  getYuzhoushaState,
  passYuzhoushaPrepare,
  passYuzhoushaDraw,
  passYuzhoushaResponse,
  passAllWuxiek,
  baguaYuzhoushaJudge,
  playYuzhoushaCard,
  respondYuzhoushaCard,
  respondZhangbaSha,
  useYuzhoushaSkill,
  tickYuzhoushaGame,
} from '../../api/games'
import {
  YZS_CARD_LABELS,
  type GameLogEntry,
  type YuzhoushaState,
  type YzsCard,
  type YzsSkillMeta,
  type YzsViewAsSkill,
} from '../../types/yuzhousha'
import {
  pendingAllowsCancel,
  pendingCanPlayCard,
  pendingCanSubmitPlay,
  pendingCanSubmitSkill,
  pendingHint,
  pendingIsSkillOnly,
  pendingOnModeChange,
  pendingSubmitAction,
  pendingSubmitPlay,
  pendingSubmitSkill,
  pendingSuppressPlaySubmit,
  type PendingContext,
} from './pendingRegistry'
import { isMyPendingActor } from './pending/helpers'

const YZS_CARD_WIDTH = 64

export const YZS_GAME_KEY: InjectionKey<ReturnType<typeof useYzsGame>> = Symbol('yzsGame')

export function provideYzsGame(ctx: ReturnType<typeof useYzsGame>) {
  provide(YZS_GAME_KEY, ctx)
}

export function useYzsGameInject() {
  const ctx = inject(YZS_GAME_KEY)
  if (!ctx) {
    throw new Error('useYzsGameInject must be used within YuzhoushaView')
  }
  return ctx
}

export function useYzsGame() {
const router = useRouter()
const route = useRoute()
const isOnline = computed(() => {
  const raw = route.query.room
  return typeof raw === 'string' && raw.length > 0
})
const roomId = computed(() => {
  const raw = route.query.room
  return typeof raw === 'string' && raw ? raw : ''
})
const drawAreaRef = ref<HTMLElement | null>(null)
const handAreaRef = ref<HTMLElement | null>(null)
const playAreaRef = ref<HTMLElement | null>(null)
const tableWrapRef = ref<HTMLElement | null>(null)
const isBoltFlying = ref(false)
const hitFlashSeat = ref<number | null>(null)
const blockFlashSeat = ref<number | null>(null)

const state = ref<YuzhoushaState | null>(null)
const loading = ref(false)
const isDealing = ref(false)
const isAnimating = ref(false)
const selectedId = ref('')
const selectedDiscardIds = ref<string[]>([])

/** 持久化的游戏日志（右侧面板） */
const gameLog = ref<GameLogEntry[]>([])

/** 战报不记录的事件类型（询问/提示类，不是操作结果） */
const GAMELOG_SKIP_TYPES = new Set(['wuxiek_offer', 'trick_response', 'wugu_show'])
const shaTarget = ref<number | null>(null)
const selectedTargetZone = ref('')
const selectedTargetCardId = ref('')
const centerMessage = ref('')
const tableActionHint = ref('')
const displayedHand = ref<YzsCard[]>([])
const displayedTableCards = ref<YzsCard[]>([])
const displayedDealCounts = ref<Record<number, number>>({})
const enteringDrawCardIds = ref<string[]>([])

const mySeat = computed(() => state.value?.human_player ?? 0)
const opponentSeat = computed(() => {
  const players = state.value?.players
  const me = mySeat.value
  if (!players?.length) return 0
  if (state.value?.mode === '3p_chain' && players.length === 3) {
    return (me - 1 + 3) % 3
  }
  // 多队伍模式（2v2, 3p_ddz）：找第一个存活的敌人
  if (players.length > 2) {
    const myTeam = players[me]?.team
    if (myTeam != null) {
      for (const p of players) {
        if (p.index !== me && p.team !== myTeam && p.hp > 0) return p.index
      }
    }
  }
  return 1 - me
})
const myPlayer = computed(() => state.value?.players[mySeat.value])
const opponent = computed(() => state.value?.players[opponentSeat.value])
const seatAt = (seat: number) => state.value?.players[seat]
const isFinished = computed(() => state.value?.phase === 'finished')
const isResponse = computed(() => state.value?.phase === 'response')

/** 统一的游戏阶段状态机：单一入口，替代所有分散的 phase + turn_step 判断 */
type GamePhase = 'idle' | 'prepare' | 'draw' | 'play' | 'discard' | 'response' | 'finished'
const gamePhase = computed<GamePhase>(() => {
  const s = state.value
  if (!s) return 'idle'
  if (s.phase === 'finished') return 'finished'
  if (s.phase === 'response') return 'response'
  if (s.current_turn !== mySeat.value) return 'idle'
  switch (s.turn_step) {
    case 'prepare': return 'prepare'
    case 'draw':    return 'draw'
    case 'play':    return 'play'
    case 'discard': return 'discard'
    default:        return 'idle'
  }
})

const isMyTurn = computed(() => gamePhase.value !== 'idle' && gamePhase.value !== 'finished' && gamePhase.value !== 'response')
const isMyResponse = computed(() =>
  isMyPendingActor(state.value, mySeat.value),
)
// ====== 以下 5 个阶段判定全部收敛到 gamePhase 状态机 ======
const isMyPrepare = computed(() => gamePhase.value === 'prepare')
const isMyDraw = computed(() => gamePhase.value === 'draw' && myDrawPhaseSkills.value.length > 0)
const isMyDrawPhase = computed(() => gamePhase.value === 'draw')
const isMyPlay = computed(() => gamePhase.value === 'play')
const isMyDiscard = computed(() => gamePhase.value === 'discard')
// ====== 阶段判定结束 ======

// ============================================================
//  诊断日志：watch 自动打印关键决策数据变化（AI 调 bug 入口）
//  搜索前缀: [Phase] [Skill] [Select] [Mode] [Submit] [State]
//  全部使用 console.debug，生产环境自动过滤
// ============================================================
let _prevPhase = gamePhase.value
let _prevTurn = 0
let _prevSkillCount = 0
let _prevViewAsCount = 0

watch([gamePhase, () => state.value?.current_turn ?? 0, () => (state.value?.activatable_skills ?? []).length, () => (state.value?.view_as_skills ?? []).filter(v => v.is_active).length],
  ([phase, turn, skillN, viewAsN]) => {
    if (phase !== _prevPhase) {
      console.debug('[Phase]', { from: _prevPhase, to: phase, turn, turn_step: state.value?.turn_step, mySeat: mySeat.value })
      _prevPhase = phase as GamePhase
    }
    if (turn !== _prevTurn) { console.debug('[Phase] turn changed', { from: _prevTurn, to: turn }); _prevTurn = turn as number }
    if (skillN !== _prevSkillCount) {
      const ids = (state.value?.activatable_skills ?? []).map(s => s.id).join(',')
      console.debug('[Skill] activatable changed', { count: skillN, ids: ids || '(空)' })
      _prevSkillCount = skillN as number
    }
    if (viewAsN !== _prevViewAsCount) {
      const ids = (state.value?.view_as_skills ?? []).filter(v => v.is_active).map(v => v.skill_id).join(',')
      console.debug('[ViewAs] active view_as changed', { count: viewAsN, ids: ids || '(空)' })
      _prevViewAsCount = viewAsN as number
    }
  },
)

// ---- 观星子系统（从 useYzsPeekdeck 注入） ----
const peekDeckDeps: PeekdeckDeps = { state, isResponse, mySeat, loading, isDealing }
const { isPeekDeck, peekDeckSkillId, canUsePeekDeckUI, peekDeckTopIds, peekDeckBottomIds, peekDrag, peekDeckCard, onPeekDragStart, onPeekDragOver, onPeekDrop, onPeekZoneDrop, onPeekDragEnd } = useYzsPeekdeck(peekDeckDeps)

const canInteract = computed(() => {
  // AOE/桃园：非目标玩家可以出无懈介入
  const isWuxiekPhase = state.value?.phase === 'response' && state.value?.pending?.response_mode === 'wuxiek_trick'
  const aoeAux = state.value?.phase === 'response' && state.value?.pending?.allow_wuxiek === true && 
    state.value?.pending?.response_mode !== 'wuxiek_trick' && hasWuxiekInHand.value
  return !loading.value && !isDealing.value && !isAnimating.value && !isFinished.value &&
    (gamePhase.value === 'prepare' || gamePhase.value === 'draw' || gamePhase.value === 'play' || gamePhase.value === 'discard' ||
     isMyResponse.value || isPeekDeck.value || isJijiHeal.value || aoeAux || (isWuxiekPhase && hasWuxiekInHand.value))
})

function opponentHasKongcheng(player = opponent.value) {
  return player?.character?.skill_ids?.includes('kongcheng') ?? false
}

function isKongchengProtected(player = opponent.value) {
  return opponentHasKongcheng(player) && (player?.hand_count ?? 0) === 0
}

/** 乐观隐藏的牌ID集合（双卡ViewAs提交后立即隐藏，等待下次state更新清除） */
const optimisticHiddenCardIds = ref<Set<string>>(new Set())
function optimisticHideCard(id: string) { optimisticHiddenCardIds.value.add(id) }
const myHand = computed(() =>
  displayedHand.value.filter(c => !optimisticHiddenCardIds.value.has(c.id)),
)
// 每次state更新时清除乐观隐藏标记
watch(() => state.value, () => { optimisticHiddenCardIds.value = new Set() })
const hasWuxiekInHand = computed(() => myHand.value.some((c) => c.kind === 'wuxiek'))

const discardNeeded = computed(() => {
  if (!isMyDiscard.value) return 0
  return Math.max(0, myHand.value.length - (myPlayer.value?.hp ?? 0))
})

const canPlaySha = computed(() => {
  if (isGuanYuFollow.value) return true
  if (!isMyPlay.value) return false
  if (myPlayer.value?.weapon?.kind === 'weapon_1') return true
  if (hasMySkill('paoxiao')) return true
  if (!myPlayer.value?.sha_used_this_turn) return true
  if (
    state.value?.mode === '3p_ddz' &&
    mySeat.value === (state.value.landlord_seat ?? 0) &&
    !myPlayer.value?.sha_extra_used_this_turn
  ) {
    return true
  }
  return false
})

// ===== ViewAs 统一变牌系统（必须在 useYzsCards 之前定义） =====
const viewAsSkills = computed(() => state.value?.view_as_skills ?? [])

/** 检查技能是否需要前后端 toggle（字段由后端 ViewAsSkillInfo 动态下发，无需硬编码） */
function hasViewAsToggle(skillId: string): boolean {
  return viewAsSkills.value.some(v => v.skill_id === skillId && v.needs_toggle)
}

/** 检查 ViewAs 技能是否已激活（读后端 is_active 字段，比 activeViewAs ref 更可靠） */
function isViewAsSkillActive(skillId: string): boolean {
  return viewAsSkills.value.some(v => v.skill_id === skillId && v.is_active)
}

/** 当前是否有任意 toggle ViewAs 技能处于激活状态（用于出牌阶段"取消"按钮） */
const hasActiveToggleSkill = computed(() =>
  viewAsSkills.value.some(v => v.is_active && v.needs_toggle)
)

/** 当前激活的 toggle 技能名称 */
const activeToggleSkillName = computed(() => {
  const entry = viewAsSkills.value.find(v => v.is_active && v.needs_toggle)
  if (!entry) return ''
  return state.value?.activatable_skills?.find(s => s.id === entry.skill_id)?.name ?? ''
})

// ---- 卡牌工具模块（从 useYzsCards 注入，依赖需前置声明） ----
const selectedCard = computed(() => {
  const c = myHand.value.find((c) => c.id === selectedId.value)
  if (c) return c
  if (activeViewAs.value) {  // computed 惰性求值，activeViewAs 后定义也没问题
    const av = activeViewAs.value
    const vas = viewAsSkills.value.find(v => v.skill_id === av.skillId)
    if (vas && (vas.position === 'he' || vas.position === 'e')) {
      const eq = equippedCards(myPlayer.value).find((c) => c.id === selectedId.value)
      if (eq) return eq
    }
    // ViewAs 单牌模式：selectedId 未同步时从 activeViewAs.selectedIds 回退
    if (av.selectedIds.length > 0) {
      const id = av.selectedIds[0]
      return myHand.value.find((c) => c.id === id) ??
        equippedCards(myPlayer.value).find((c) => c.id === id) ?? null
    }
  }
  return state.value?.pending?.revealed_cards?.find((c) => c.id === selectedId.value) ?? null
})
const isDyingRescue = computed(  // 前置声明，cardDeps 需要引用
  () => isResponse.value && state.value?.pending?.response_mode === 'dying_rescue',
)
// ---- 注入 ----
const cardDeps: YzsCardDeps = { state, myPlayer, mySeat, viewAsSkills, selectedCard, isDyingRescue: isDyingRescue as any, isMyResponse }
const { hasMySkill, isRedCard, isBlackCard, isDiamondCard, shuangxiongActive, shuangxiongRefIsRed, cardValidForShuangxiong, cardPlaysAsViaViewAs, cardPlaysAsSha, cardPlaysAsShan, cardPlaysAsTao, cardPlaysAsWuxiek } = useYzsCards(cardDeps)

const isJijiHeal = computed(
  () =>
    state.value?.phase === 'playing' &&
    state.value.turn_step === 'play' &&
    !isMyTurn.value &&
    !isResponse.value &&
    hasMySkill('jiji') &&
    (myPlayer.value?.hp ?? 0) < (myPlayer.value?.max_hp ?? 4),
)

const isGuanYuFollow = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'guanyu_follow',
)
const isQilinBow = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'qilin_bow',
)
// ---- 五谷丰登子系统（从 useYzsWugu 注入） ----
const { isWuguPick, isWuguActive, isWuguBoardVisible, wuguPickedCards, wuguRevealedAllCache } = useYzsWuguFn(state, isResponse)

const selectedQilinZone = ref('')
const rendeMode = ref(false)
const rendeSelectedIds = ref<string[]>([])
const zhihengMode = ref(false)
const zhihengSelectedIds = ref<string[]>([])
const jieyinMode = ref(false)
const jieyinSelectedIds = ref<string[]>([])
const fanjianMode = ref(false)
// [已废弃] 变牌旧模式，已被 activeViewAs 统一接管
// const zhangbaMode = ref(false)
// const zhangbaSelectedIds = ref<string[]>([])

/** 当前激活的变牌技能（统一状态，替换 wushengMode/qixiMode/guoseMode/shuangxiongMode） */
const activeViewAs = ref<{
  skillId: string
  asKind: string
  selectCount: number
  selectedIds: string[]
} | null>(null)

// 借刀杀人：双目标选择模式（被借刀者 + 出杀目标）
const jiedaoMode = ref(false)
const jiedaoWeaponHolder = ref<number | null>(null)
const jiedaoShaTarget = ref<number | null>(null)
// 方天画戟：多目标杀（最后一张手牌出杀，可选1-3个目标）
const fangtianMode = ref(false)
const fangtianTargets = ref<number[]>([])
// 铁索连环：多目标选择模式（1-2 个目标，或重铸）
const tiesuoMode = ref(false)
const tiesuoTargets = ref<number[]>([])

/** 通用列表切换（替代 selectCard 中的 4 段重复 toggle 代码） */
function toggleIdInList(list: Ref<string[]>, id: string, max?: number) {
  if (list.value.includes(id)) {
    list.value = list.value.filter(x => x !== id)
  } else if (max === undefined || list.value.length < max) {
    list.value = [...list.value, id]
  }
}

/** 出牌阶段模式选牌路由（替代 selectCard 中的 4 段硬编码 if 分支） */
const playModeSelectMap: { active: Ref<boolean>; select: (id: string) => void }[] = [
  { active: rendeMode,   select: (id) => toggleIdInList(rendeSelectedIds, id) },
  { active: zhihengMode, select: (id) => toggleIdInList(zhihengSelectedIds, id) },
  { active: jieyinMode,  select: (id) => toggleIdInList(jieyinSelectedIds, id, 2) },
  { active: fanjianMode, select: (id) => { fanjianSelectedId.value = fanjianSelectedId.value === id ? '' : id } },
]

/** 模式技能可提交判定查找表（替代 canPlayCard 中 6 个硬编码 if 分支） */
const modeCanSubmitMap: { active: Ref<boolean>; check: () => boolean; skillId?: string }[] = [
  { active: rendeMode,    check: () => rendeSelectedIds.value.length > 0 && shaTarget.value != null, skillId: 'rende' },
  { active: zhihengMode,  check: () => zhihengSelectedIds.value.length > 0, skillId: 'zhiheng' },
  { active: jieyinMode,   check: () => jieyinSelectedIds.value.length === 2 && shaTarget.value != null, skillId: 'jieyin' },
  { active: fanjianMode,  check: () => fanjianSelectedId.value !== '', skillId: 'fanjian' },
  { active: jiedaoMode,   check: () => jiedaoWeaponHolder.value !== null && jiedaoShaTarget.value !== null },
  { active: fangtianMode, check: () => fangtianTargets.value.length >= 1 && fangtianTargets.value.length <= 3 },
  { active: tiesuoMode,   check: () => tiesuoTargets.value.length >= 1 && tiesuoTargets.value.length <= 2 },
]

/** 武器模式出牌提交路由（替代 submitPlayCard 中的 3 段硬编码武器分支） */
const weaponSubmitMap: { active: Ref<boolean>; submit: () => Promise<void> }[] = [
  {
    active: tiesuoMode,
    submit: async () => {
      const card = selectedCard.value
      if (!card || tiesuoTargets.value.length === 0) return
      const t1 = tiesuoTargets.value[0]; const t2 = tiesuoTargets.value.length > 1 ? tiesuoTargets.value[1] : -1
      await act(() => playYuzhoushaCard(state.value!.id, card.id, { targetIndex: t1, secondTargetIndex: t2 >= 0 ? t2 : undefined }))
      clearAllModeRefs()
    },
  },
  {
    active: fangtianMode,
    submit: async () => {
      const card = selectedCard.value
      if (!card || fangtianTargets.value.length === 0) return
      await act(() => playYuzhoushaCard(state.value!.id, card.id, { targetIndex: fangtianTargets.value[0], fangtianExtraTargets: fangtianTargets.value.slice(1) }))
      clearAllModeRefs()
    },
  },
  {
    active: jiedaoMode,
    submit: async () => {
      const card = selectedCard.value
      if (!card || jiedaoWeaponHolder.value === null || jiedaoShaTarget.value === null) return
      await act(() => playYuzhoushaCard(state.value!.id, card.id, { targetIndex: jiedaoWeaponHolder.value!, secondTargetIndex: jiedaoShaTarget.value! }))
      clearAllModeRefs()
    },
  },
]

const viewAsSkillHint = computed(() => {
  const av = activeViewAs.value
  if (!av) return ''
  // 找到匹配当前选中牌的 ViewAs 条目（龙魂等多花色技能优先用选中卡的花色匹配）
  const selCard = selectedCard.value
  let vas: YzsViewAsSkillInfo | undefined
  if (selCard) {
    vas = viewAsSkills.value.find(v =>
      v.skill_id === av.skillId && v.is_active &&
      (!v.filter_suits || v.filter_suits.includes(selCard.suit)),
    )
  }
  if (!vas) vas = viewAsSkills.value.find(v => v.skill_id === av.skillId)
  if (!vas) return ''
  return `【${vas.skill_name}】已发动：${vas.prompt}。已选 ${av.selectedIds.length}/${av.selectCount} 张`
})

function isCardSelectableForViewAs(card: YzsCard): boolean {
  const av = activeViewAs.value
  if (!av) return false
  // 遍历同技能所有 ViewAs 条目（龙魂等多花色技能有多个条目）
  const allVas = viewAsSkills.value.filter(v => v.skill_id === av.skillId)
  if (allVas.length === 0) {
    console.warn('[ViewAs:select] no ViewAs entries found for', av.skillId, 'total viewAsSkills:', viewAsSkills.value.map(v => v.skill_id + ':' + v.as_kind))
    return false
  }
  for (const vas of allVas) {
    if (!vas.is_active) continue
    if (vas.filter_kinds && vas.filter_kinds.length > 0) {
      if (!vas.filter_kinds.includes(card.kind)) continue
    }
    if (vas.filter_suits && vas.filter_suits.length > 0) {
      if (!vas.filter_suits.includes(card.suit)) continue
    }
    if (vas.filter_suit_color === 'red' && !isRedCard(card)) continue
    if (vas.filter_suit_color === 'black' && !isBlackCard(card)) continue
    return true
  }
  // 诊断：为什么没匹配到
  const vasSample = allVas.find(v => v.is_active)
  console.warn('[ViewAs:select] card=', card.kind, card.suit, 'no match for', av.skillId,
    'activeEntries:', allVas.filter(v => v.is_active).length,
    'totalEntries:', allVas.length,
    'sample:', vasSample ? { asKind: vasSample.as_kind, suits: vasSample.filter_suits, color: vasSample.filter_suit_color } : 'no active')
  return false
}

const fanjianSelectedId = ref('')
const qixiSelectedId = ref('')
const shuangxiongSelectedId = ref('')
const guoseSelectedId = ref('')
const guoseTarget = ref(-1)
const liuliSelectedId = ref('')
// [已清理] 6 个 ViewAs mode ref 已删除，统一使用 activeViewAs
const ganglieDiscardIds = ref<string[]>([])
const ddzCancelDiscardIds = ref<string[]>([])
const yijiSelectedIds = ref<string[]>([])

const activatableSkills = computed(() => state.value?.activatable_skills ?? [])

const myCharacterSkills = computed(() => {
  const skills = [...(myPlayer.value?.character?.skills ?? [])]
  // 非被动 ViewAs 技能（丈八蛇矛等）通过后端 view_as_skills 统一提供
  for (const vas of viewAsSkills.value) {
    if (vas.passive) continue
    if (skills.some(s => s.id === vas.skill_id)) continue
    skills.push({
      id: vas.skill_id,
      name: vas.skill_name,
      description: vas.prompt,
      kind: 'passive', // 标记为被动，避免 isSkillActivatable 拦截（ViewAs 激活逻辑走自己的 toggle）
    } as any)
  }
  return skills
})

const activatableSkillIds = computed(() => {
  const ids = new Set(activatableSkills.value.map((s) => s.id))
  // 包含非被动 ViewAs 技能（丈八蛇矛、武圣、奇袭等），它们需要按钮来激活
  for (const vas of viewAsSkills.value) {
    if (!vas.passive) ids.add(vas.skill_id)
  }
  return ids
})

/** 摸牌阶段需要显示"发动"按钮的技能ID（替代硬编码 v-if） */
const drawPhaseSkillIds = new Set(['luoyi', 'tuxi', 'shuangxiong'])

/** 当前角色在摸牌阶段可发动的技能列表（从 activatable_skills 取，不依赖 character.skills） */
const myDrawPhaseSkills = computed(() => {
  const raw = state.value?.activatable_skills ?? []
  return raw.filter(s => drawPhaseSkillIds.has(s.id))
})

/** 摸牌阶段提示文案：显示当前可发动技能的简短说明 */
const drawPhaseHint = computed(() => {
  const skills = myDrawPhaseSkills.value
  if (skills.length === 0) return '请选择摸牌方式'
  return skills.map(s => {
    if (s.id === 'luoyi') return '【裸衣】少摸一张牌，本回合杀/决斗伤害+1'
    if (s.id === 'tuxi') return '【突袭】放弃摸牌，获得至多2名角色各一张牌'
    if (s.id === 'shuangxiong') return '【双雄】改为判定，本回合颜色不同的牌可当决斗'
    return `【${s.name}】`
  }).join('；')
})

const wushengSkillHint = computed(() => {
  if (activeViewAs.value?.skillId !== 'wusheng') return ''
  return '【武圣】已发动：可选红色牌当【杀】。点上方「取消武圣」恢复正常出牌'
})

const canCancelWusheng = computed(
  () => activeViewAs.value?.skillId === 'wusheng' && (isMyPlay.value || isMyResponse.value) && canInteract.value,
)

const isJijiangRespond = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_jijiang',
)

const isJianxiong = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_jianxiong',
)
const isYijiOffer = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_yiji_offer',
)
const isYijiGive = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_yiji_give',
)
const yijiGiveRemaining = computed(() => state.value?.pending?.yiji_give_remaining ?? 0)
const isGanglieOffer = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_ganglie_offer',
)
const isGanglieChoice = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_ganglie_choice',
)
const isDdzJudgeCancel = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'ddz_judge_cancel',
)
const isFankui = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_fankui',
)
const isChongzhen = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_chongzhen',
)
const isChixiong = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'weapon_8',
)
const canSubmitChixiong = computed(() => isChixiong.value && selectedId.value !== '')

async function submitChixiongDiscard() {
  if (!state.value || !selectedId.value) return
  await act(() => respondYuzhoushaCard(state.value!.id, selectedId.value))
}

const isGuanshifu = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'weapon_9',
)
const guanshifuDiscardIds = ref<string[]>([])
const canSubmitGuanshifu = computed(() => isGuanshifu.value && guanshifuDiscardIds.value.length === 2)

function toggleGuanshifuCard(cardId: string) {
  const idx = guanshifuDiscardIds.value.indexOf(cardId)
  if (idx >= 0) {
    guanshifuDiscardIds.value.splice(idx, 1)
  } else if (guanshifuDiscardIds.value.length < 2) {
    guanshifuDiscardIds.value = [...guanshifuDiscardIds.value, cardId]
  }
}

async function submitGuanshifuDiscard() {
  if (!state.value || guanshifuDiscardIds.value.length !== 2) return
  await act(() => discardYuzhoushaCards(state.value!.id, [...guanshifuDiscardIds.value]))
  guanshifuDiscardIds.value = []
}

async function submitGuanshifuSkip() {
  if (!state.value) return
  guanshifuDiscardIds.value = []
  await act(() => passYuzhoushaResponse(state.value!.id))
}

async function submitChixiongSkip() {
  if (!state.value) return
  selectedId.value = ''
  await act(() => passYuzhoushaResponse(state.value!.id))
}
const isTuxiTake = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_tuxi',
)
/** 突袭可选目标座位列表（从后端 Extra 读取） */
const tuxiTargetSeats = computed(() => {
  if (!isTuxiTake.value) return [] as number[]
  const extra = state.value?.pending?.extra
  if (!extra) return [] as number[]
  const count = extra['tuxi_target_count'] ?? 0
  const seats: number[] = []
  for (let i = 0; i < count; i++) {
    const s = extra[`tuxi_target_${i}`]
    if (typeof s === 'number' && s >= 0) seats.push(s)
  }
  return seats
})
/** 突袭当前选中的目标座位（至多2个） */
const selectedTuxiSeats = ref<number[]>([])

function toggleTuxiSeat(seat: number) {
  const idx = selectedTuxiSeats.value.indexOf(seat)
  if (idx >= 0) {
    selectedTuxiSeats.value = selectedTuxiSeats.value.filter(s => s !== seat)
  } else if (selectedTuxiSeats.value.length < 2) {
    selectedTuxiSeats.value = [...selectedTuxiSeats.value, seat]
  }
}

/** 至少选了一个目标就可以确认 */
const canSubmitTuxiTargets = computed(() => {
  if (!isTuxiTake.value) return false
  return selectedTuxiSeats.value.length >= 1
})

/** 提交突袭目标选择 → 后端 SubmitTuxiTargets */
async function submitTuxiTargets() {
  if (!canSubmitTuxiTargets.value || !state.value) return
  await act(() =>
    useYuzhoushaSkill(state.value!.id, 'tuxi', {
      targetSeats: selectedTuxiSeats.value,
    }),
  )
  selectedTuxiSeats.value = []
}

/** 跳过突袭拿牌（传空数组 = 放弃拿牌） */
async function submitTuxiSkipTake() {
  if (!state.value) return
  await act(() =>
    useYuzhoushaSkill(state.value!.id, 'tuxi', {
      targetSeats: [] as number[],
    }),
  )
  selectedTuxiSeats.value = []
}

const isQixiTake = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_qixi',
)
const isPojun = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_pojun',
)
const isYinghunChoice = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_yinghun',
)
const isYinghunDiscard = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_yinghun_discard',
)
const isGuicai = computed(
  () => isResponse.value && (state.value?.pending?.response_mode === 'skill_guicai' || state.value?.pending?.response_mode === 'skill_guicai_guidao'),
)
const isGuidao = computed(
  () => isResponse.value && (state.value?.pending?.response_mode === 'skill_guidao' || state.value?.pending?.response_mode === 'skill_guicai_guidao'),
)
const isLeijiOffer = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_leiji_offer',
)
const isFanjianSuit = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_fanjian_suit',
)
const isTianxiangOffer = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_tianxiang',
)
const isLiuliOffer = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_liuli',
)
const isLuanwu = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'skill_luanwu',
)
const isGuoHeTake = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'guohe',
)
const isTanNangTake = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'tannang',
)
/** TakeWindow 是否激活（不含延迟） */
const isTakeWindowRaw = computed(
  () => isGuoHeTake.value || isTanNangTake.value,
)
/** TakeWindow 延迟显示（等飞线+无懈动画） */
const isTakeWindowVisible = ref(false)
let takeWindowDelayTimer: ReturnType<typeof setTimeout> | null = null
watch(isTakeWindowRaw, (val) => {
  if (takeWindowDelayTimer) { clearTimeout(takeWindowDelayTimer); takeWindowDelayTimer = null }
  if (val) {
    // 等待动画完成后再弹出，给用户看清飞线的反应时间
    takeWindowDelayTimer = setTimeout(() => { isTakeWindowVisible.value = true }, 800)
  } else {
    isTakeWindowVisible.value = false
  }
})
const isTakeWindow = computed(() => isTakeWindowVisible.value)
const takeWindowTargetOptions = computed(() => {
  if (!isTakeWindow.value) return []
  const takenSeat = state.value?.pending?.subject_seat ?? -1
  if (takenSeat < 0) return []
  return takeableOptionsForPlayer(takenSeat)
})
const isSkillOnlyResponse = computed(() => pendingIsSkillOnly(state.value))

const qilinHorseOptions = computed(() => {
  if (!isQilinBow.value) return []
  const target = state.value?.pending?.effect_target ?? opponentSeat.value
  const player = state.value?.players[target]
  const options: { zone: string; label: string }[] = []
  if (player?.plus_horse) options.push({ zone: 'plus_horse', label: player.plus_horse.name })
  if (player?.minus_horse) options.push({ zone: 'minus_horse', label: player.minus_horse.name })
  return options
})

const selfTargetKinds = new Set([
  'tao',
  'taoyuan',
  'wuzhong',
  'wugu',
  'shandian',
  'nanman',
  'wanjian',
  'jiu',
  'tiesuo',
  'weapon_1',
  'weapon_2',
  'weapon_3',
  'weapon_4',
  'weapon_5',
  'weapon_6',
  'weapon_7',
  'weapon_8',
  'weapon_9',
  'weapon_10',
  'armor',
  'armor_vine',
  'armor_renwang',
  'armor_baiyin',
  'plus_horse',
  'minus_horse',
])

const responseRequiredKind = computed(() => state.value?.pending?.required_kind ?? 'shan')
const isWuxiekOffer = computed(
  () =>
    isResponse.value &&
    (state.value?.pending?.response_mode === 'wuxiek_trick' ||
      state.value?.pending?.response_mode === 'wuxiek_lebu' ||
      state.value?.pending?.response_mode === 'wuxiek_bingliang' ||
      state.value?.pending?.response_mode === 'wuxiek_shandian'),
)
/** 仅群体锦囊的无懈窗口（南蛮/万箭/桃园/五谷），才显示"本轮都不出" */
const isAoeWuxiekOffer = computed(
  () => isResponse.value && state.value?.pending?.response_mode === 'wuxiek_trick',
)
const canPlayWuxiek = computed(
  () =>
    isMyResponse.value &&
    (isWuxiekOffer.value || state.value?.pending?.allow_wuxiek === true),
)
const canSubmitBagua = computed(
  () =>
    isMyResponse.value &&
    !isWuxiekOffer.value &&
    !isGuanYuFollow.value &&
    !isQilinBow.value &&
    responseRequiredKind.value === 'shan' &&
    !!myPlayer.value?.armor &&
    myPlayer.value.armor.kind === 'armor' &&
    !state.value?.pending?.bagua_used &&
    !state.value?.pending?.ignore_armor &&
    !loading.value &&
    !isAnimating.value,
)

function cardLabel(kind: string | undefined) {
  if (!kind) return '牌'
  return YZS_CARD_LABELS[kind] ?? kind
}

const opponentTargetKinds = new Set(['sha', 'guohe', 'tannang', 'juedou', 'lebu', 'bingliang', 'huogong', 'tiesuo', 'jiedao'])

function needsOpponentTarget(card: YzsCard | null | undefined) {
  if (!card) return false
  if (cardPlaysAsSha(card)) return true
  // ViewAs 变牌模式：检查是否需要对手目标
  if (activeViewAs.value) {
    const av = activeViewAs.value
    const vas = viewAsSkills.value.find(v => v.skill_id === av.skillId)
    if (vas) {
      // 杀/过河拆桥/顺手牵羊/决斗/乐不思蜀/兵粮寸断 需要对对手
      if (['sha', 'guohe', 'tannang', 'juedou', 'lebu', 'bingliang'].includes(vas.as_kind)) return true
    }
  }
  // [已废弃] 旧兼容
  // if (activeViewAs.value?.skillId === 'qixi' && isBlackCard(card)) return true
  return opponentTargetKinds.has(card.kind)
}

function needsSelfTarget(card: YzsCard | null | undefined) {
  return !!card && selfTargetKinds.has(card.kind)
}

const _equipKinds = new Set([
  'weapon_1', 'weapon_2', 'weapon_3', 'weapon_4', 'weapon_5',
  'weapon_6', 'weapon_7', 'weapon_8', 'weapon_9', 'weapon_10',
  'armor', 'armor_vine', 'armor_renwang', 'armor_baiyin',
  'plus_horse', 'minus_horse',
])
function isEquipCard(card: YzsCard | null | undefined) {
  return !!card && _equipKinds.has(card.kind)
}

function weaponRange(kind: string | undefined) {
  return weaponRangeForKind(kind)
}

function attackRangeOf(player = myPlayer.value) {
  return weaponRange(player?.weapon?.kind)
}

function equipTagLabel(card: YzsCard) {
  return equipDisplaySummary(card)
}


function equipTagTitle(card: YzsCard) {
  const w = weaponMetaForKind(card.kind)
  if (w) return w.effect
  const e = equipMetaForKind(card.kind)
  if (e) return e.effect
  return card.name
}

const targeting = useYzsTargeting({
  state,
  mySeat,
  opponentSeat,
  myPlayer,
  myHand,
  shaTarget,
  selectedTargetZone,
  selectedTargetCardId,
  selectedQilinZone,
  hitFlashSeat,
  blockFlashSeat,
  seatAt,
  isMyPlay,
  isFinished,
  isResponse,
  isFankui,
  isTuxiTake,
  isQixiTake,
  isPojun,
  selectedCard,
  canPlaySha,
  cardPlaysAsSha,
  needsOpponentTarget,
  equipTagLabel,
  isKongchengProtected,
  attackRangeOf,
})

const {
  hasTeamMode,
  teammateSeat,
  enemySeats,
  crossSeats,
  ringDistance,
  distanceToSeat,
  takeableOptionsForPlayer,
  takeableTargetOptions,
  fankuiTargetOptions,
  chongzhenTargetOptions,
  tuxiTargetOptions,
  qixiTargetOptions,
  pojunTargetOptions,
  selectedCardNeedsTargetCard,
  canTargetSeat,
  canTargetOpponentWith,
  isSeatTargetable,
  seatPanelClass,
  onTargetSeat,
  onTargetOpponent,
  pickFankuiTarget,
  pickTuxiTarget,
  pickPojunTarget,
  pickOpponentCardTarget,
  syncWeaponSkillTargeting,
} = targeting

// 包装 onTargetSeat：铁索连环模式下走多目标选择
const _origOnTargetSeat = onTargetSeat
function handleSeatTarget(seat: number) {
  if (tiesuoMode.value && isMyPlay.value) {
    toggleTiesuoTarget(seat)
    return
  }
  if (jiedaoMode.value && isMyPlay.value) {
    toggleJiedaoTarget(seat)
    return
  }
  if (fangtianMode.value && isMyPlay.value) {
    toggleFangtianTarget(seat)
    return
  }
  _origOnTargetSeat(seat)
}

function makePendingContext(): PendingContext | null {
  if (!state.value) return null
  return {
    state: state.value,
    loading: loading.value,
    isAnimating: isAnimating.value,
    mySeat: mySeat.value,
    opponentSeat: opponentSeat.value,
    isMyDraw: isMyDraw.value,
    isMyResponse: isMyResponse.value,
    canUsePeekDeckUI: canUsePeekDeckUI.value,
    selectedId,
    selectedDiscardIds,
    selectedTargetZone,
    selectedTargetCardId,
    selectedQilinZone,
    shaTarget,
    liuliSelectedId,
    ganglieDiscardIds,
    ddzCancelDiscardIds,
    yijiSelectedIds,
    peekDeckTopIds,
    peekDeckBottomIds,
    fankuiTargetOptions,
    chongzhenTargetOptions,
    tuxiTargetOptions,
    qixiTargetOptions,
    pojunTargetOptions,
    myCharacterSkills,
    peekDeckSkillId,
    yijiGiveRemaining,
    centerMessage,
    selectedCard,
    responseRequiredKind,
    canPlayWuxiek,
    cardPlaysAsSha,
    cardPlaysAsTao,
    cardPlaysAsShan,
    isRedCard,
    isBlackCard,
    act,
  }
}

watch(
  () => state.value?.pending?.response_mode,
  (mode, prevMode) => {
    const ctx = makePendingContext()
    if (!ctx) return
    pendingOnModeChange(ctx, mode, prevMode, {
      isMyPlay: isMyPlay.value,
      selectedCardNeedsTargetCard,
    })
  },
)

/** ViewAs 变牌模式提交检查（从 canPlayCard 抽出，缩 20→3 行） */
function canSubmitViewAs(av: NonNullable<typeof activeViewAs.value>): boolean {
  if (av.selectCount > 1) return av.selectedIds.length === av.selectCount && shaTarget.value != null
  const card = selectedCard.value
  if (!card) return false
  const vas = viewAsSkills.value.find(v => v.skill_id === av.skillId && v.is_active && (!v.filter_suits || v.filter_suits.includes(card.suit)))
    ?? viewAsSkills.value.find(v => v.skill_id === av.skillId)
  if (!vas) return false
  return !['sha', 'sha_fire', 'sha_thunder', 'guohe', 'tannang', 'juedou', 'lebu', 'bingliang'].includes(vas.as_kind)
    || shaTarget.value != null
}

function canPlayCard(card: YzsCard | null | undefined) {
  if (!card) return false
  if (isMyDiscard.value) return true
  if (isMyResponse.value) {
    const ctx = makePendingContext()
    if (ctx) {
      const handled = pendingCanPlayCard(ctx, card)
      if (handled !== undefined) return handled
      if (pendingIsSkillOnly(state.value)) return false
      if (pendingSuppressPlaySubmit(state.value)) return false
    }
    if (state.value?.pending?.allow_wuxiek && card.kind === 'wuxiek') return true
    if (responseRequiredKind.value === 'sha' && cardPlaysAsSha(card)) return true
    if (responseRequiredKind.value === 'shan' && cardPlaysAsShan(card)) return true
    return card.kind === responseRequiredKind.value
  }
  if (isMyPlay.value) {
    // 模式按钮可提交判定（统一查找表，替代 6 个独立 if 分支）
    const mode = modeCanSubmitMap.find(m => m.active.value)
    if (mode) return mode.check()
    // ViewAs 变牌模式
    if (activeViewAs.value) return canSubmitViewAs(activeViewAs.value)
    // 装备牌优先检查：即便牌"可视为杀"（如丈八蛇矛装备中），仍按装备打出
    if (isEquipCard(card)) return true
    if (cardPlaysAsSha(card)) {
      return canPlaySha.value && shaTarget.value != null
    }
    if (card.kind === 'tao') {
      return (myPlayer.value?.hp ?? 0) < (myPlayer.value?.max_hp ?? 4)
    }
    if (card.kind === 'jiu') return !myPlayer.value?.drunk
    if (needsOpponentTarget(card)) {
      if (!canTargetOpponentWith(card) || shaTarget.value == null) return false
      // 过河拆桥/顺手牵羊：具体选牌在 TakeWindow 弹窗中处理，出牌阶段只需选目标
      if (card.kind === 'guohe' || card.kind === 'tannang') return true
      if (selectedCardNeedsTargetCard(card)) return selectedTargetZone.value !== ''
      return true
    }
    if (needsSelfTarget(card)) return true
    return false
  }
  if (isJijiHeal.value) {
    return cardPlaysAsTao(card)
  }
  return false
}

const showActionButton = computed(
  () =>
    !isDealing.value &&
    !isFinished.value &&
    // 我的回合阶段：prepare/draw/play/discard
    (gamePhase.value === 'prepare' || gamePhase.value === 'draw' || gamePhase.value === 'play' || gamePhase.value === 'discard' ||
     isMyResponse.value || isPeekDeck.value || isJijiHeal.value ||
     // AOE/桃园阶段：非目标玩家也可以出无懈可击
     (state.value?.phase === 'response' && state.value?.pending?.allow_wuxiek === true &&
      state.value?.pending?.response_mode !== 'wuxiek_trick') ||
     // 无懈窗口阶段：任何人可出无懈（无论有没有无懈牌，都要显示取消按钮）
     (state.value?.phase === 'response' && state.value?.pending?.response_mode === 'wuxiek_trick')),
)

const canSubmitPeekDeck = computed(() => {
  if (!isPeekDeck.value) return false
  const ctx = makePendingContext()
  if (!ctx) return false
  return pendingCanSubmitPlay(ctx) ?? false
})

const canSubmitPlay = computed(() => {
  if (loading.value || isAnimating.value) return false
  if (isPeekDeck.value) return canSubmitPeekDeck.value
  if (isMyDiscard.value) {
    return discardNeeded.value > 0 && selectedDiscardIds.value.length === discardNeeded.value
  }
  if (isMyResponse.value) {
    // ViewAs 多牌模式（龙魂双桃等）优先，跳过 pending handler 的单牌逻辑
    if (!(activeViewAs.value && activeViewAs.value.selectCount >= 2 && activeViewAs.value.selectedIds.length >= 2)) {
      const ctx = makePendingContext()
      if (ctx) {
        const handled = pendingCanSubmitPlay(ctx)
        if (handled !== undefined) return handled
        if (pendingSuppressPlaySubmit(state.value)) return false
        if (pendingIsSkillOnly(state.value)) return false
      }
    }
  }
  // ViewAs 多牌模式（丈八蛇矛/龙魂）：龙魂可提交 1 或 2 张，丈八固定 2 张
  if (activeViewAs.value && activeViewAs.value.selectCount > 1) {
    const av = activeViewAs.value
    const vas = viewAsSkills.value.find(v => v.skill_id === av.skillId)
    if (!vas) return false
    const isLonghun = vas.skill_id === 'longhun' || vas.skill_id === 'longhun_gundam'
    if (isLonghun) {
      if (av.selectedIds.length < 1 || av.selectedIds.length > 2) return false
    } else {
      if (av.selectedIds.length !== av.selectCount) return false
    }
    if (!isMyResponse.value && ['sha', 'sha_fire', 'sha_thunder', 'guohe', 'tannang', 'juedou', 'lebu', 'bingliang'].includes(vas.as_kind)) {
      return shaTarget.value != null
    }
    return true
  }
  const result = canPlayCard(selectedCard.value)
  // 排查 ViewAs 装备选牌
  if (activeViewAs.value) {
    console.log('[canSubmitPlay] AV:', { skillId: activeViewAs.value.skillId, selIds: activeViewAs.value.selectedIds, selCard: selectedCard.value?.kind || 'null', canPlay: result, selId: selectedId.value })
  }
  return result
})

const canSubmitEndTurn = computed(
  () => isMyPlay.value && !loading.value && !isAnimating.value,
)

const canSubmitCancel = computed(() => {
  if (!isMyResponse.value || loading.value || isAnimating.value) return false
  const ctx = makePendingContext()
  if (!ctx) return true
  // 五谷丰登选牌阶段：非选牌者不能取消
  if (isWuguPick.value && state.value?.pending?.actor_seat !== mySeat.value) return false
  return pendingAllowsCancel(ctx) ?? true
})

function pendingSkillSubmit(skillId: string) {
  const ctx = makePendingContext()
  if (!ctx) return false
  return pendingCanSubmitSkill(ctx, skillId) ?? false
}

const canSubmitGuicai = computed(() => isGuicai.value && pendingSkillSubmit('guicai'))
const canSubmitGuidao = computed(() => isGuidao.value && pendingSkillSubmit('guidao'))
const canSubmitLeiji = computed(() => isLeijiOffer.value && pendingSkillSubmit('leiji'))
const canSubmitTianxiang = computed(() => isTianxiangOffer.value && pendingSkillSubmit('tianxiang'))

const canSubmitFankui = computed(() => {
  if (!isFankui.value) return false
  const ctx = makePendingContext()
  if (!ctx) return false
  return pendingCanSubmitSkill(ctx, 'fankui') ?? false
})

const canSubmitTuxi = computed(() => {
  if (!isTuxiTake.value) return false
  const ctx = makePendingContext()
  if (!ctx) return false
  return pendingCanSubmitSkill(ctx, 'tuxi') ?? false
})

const canSubmitQixi = computed(() => isQixiTake.value && pendingSkillSubmit('qixi'))
const canSubmitPojun = computed(() => {
  if (!isPojun.value) return false
  const ctx = makePendingContext()
  if (!ctx) return false
  return pendingCanSubmitSkill(ctx, 'pojun') ?? false
})
const canSubmitLiuli = computed(() => isLiuliOffer.value && pendingSkillSubmit('liuli'))
const canSubmitYinghunDiscard = computed(
  () => isYinghunDiscard.value && pendingSkillSubmit('yinghun'),
)
const canSubmitGanglieDiscard = computed(
  () => isGanglieChoice.value && pendingSkillSubmit('ganglie'),
)
const canSubmitDdzJudgeCancel = computed(
  () =>
    isDdzJudgeCancel.value &&
    ddzCancelDiscardIds.value.length === 2 &&
    !loading.value &&
    !isAnimating.value,
)
const canSubmitYijiGive = computed(() => isYijiGive.value && pendingSkillSubmit('yiji'))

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

const { centerHint } = useYzsHints({
  state,
  centerMessage,
  tableActionHint,
  selectedDiscardIds,
  selectedId,
  shaTarget,
  selectedTargetZone,
  peekDeckSkillId,
  rendeMode,
  zhihengMode,
  jieyinMode,
  fanjianMode,
  activeViewAs,
  tiesuoMode,
  tiesuoTargets,
  jiedaoMode,
  jiedaoWeaponHolder,
  jiedaoShaTarget,
  fangtianMode,
  fangtianTargets,
  gameLog,
  isDealing,
  isFinished,
  isMyDiscard,
  isMyPrepare,
  isMyDraw,
  isPeekDeck,
  isMyPlay,
  isMyResponse,
  hasTeamMode,
  isGuanYuFollow,
  isQilinBow,
  isJijiangRespond,
  isJianxiong,
  isYijiOffer,
  isYijiGive,
  isGanglieOffer,
  isGanglieChoice,
  isFankui,
  isGuicai,
  isGuidao,
  isLeijiOffer,
  isFanjianSuit,
  isTianxiangOffer,
  isQixiTake,
  isYinghunChoice,
  isYinghunDiscard,
  isWuxiekOffer,
  isAoeWuxiekOffer,
    isWuguPick,
    isWuguActive,
    isWuguBoardVisible,
    wuguPickedCards,
    wuguRevealedAllCache,
  discardNeeded,
  activatableSkillIds,
  myCharacterSkills,
  selectedCard,
  yijiGiveRemaining,
  responseRequiredKind,
  canSubmitBagua,
  enemySeats,
  cardPlaysAsSha,
    myDrawPhaseSkills,
    drawPhaseHint,
    needsOpponentTarget,
    canTargetOpponentWith,
  canPlayCard,
  selectedCardNeedsTargetCard,
  distanceToSeat,
  attackRangeOf,
  isKongchengProtected,
  seatAt,
  cardLabel,
  resolvePendingHint: () => {
    const ctx = makePendingContext()
    return ctx ? pendingHint(ctx) : null
  },
})



function opponentHandCount() {
  return seatHandCount(opponentSeat.value)
}

function seatHandCount(seat: number) {
  if (isDealing.value) return displayedDealCounts.value[seat] ?? 0
  return seatAt(seat)?.hand_count ?? 0
}


function showSeatSkillPanels(seat: number) {
  const takeableHere =
    isMyPlay.value &&
    selectedCardNeedsTargetCard() &&
    takeableTargetOptions().length > 0 &&
    (shaTarget.value === seat ||
      (!hasTeamMode.value && seat === opponentSeat.value && shaTarget.value == null))
  const p = state.value?.pending
  return (
    (isQilinBow.value && (p?.effect_target ?? opponentSeat.value) === seat) ||
    (p?.subject_seat != null && p.subject_seat === seat) ||
    takeableHere
  )
}

function showSeatTimer(seat: number) {
  if (isDealing.value || isFinished.value) return false
  if (isResponse.value) {
    return state.value?.pending?.actor_seat === seat
  }
  if (isMyPrepare.value && seat === mySeat.value) return true
  if (isMyDiscard.value && seat === mySeat.value) return true
  return state.value?.current_turn === seat
}

const turnDeadline = computed(() => state.value?.turn_deadline_unix)
const phase = computed(() => state.value?.phase)

const phaseTimerActive = computed(
  () =>
    !isFinished.value &&
    !isDealing.value &&
    (isMyResponse.value || isMyPlay.value || isMyDiscard.value || isMyPrepare.value || isPeekDeck.value),
)

function toastError(message: string) {
  showToast(message, 'error')
}

/** 统一清空所有技能/武器/ViewAs 模式状态（替代 7+1 个独立 clear 函数） */
function clearAllModeRefs() {
  const wasActive = [
    rendeMode.value && 'rende', zhihengMode.value && 'zhiheng',
    jieyinMode.value && 'jieyin', fanjianMode.value && 'fanjian',
    tiesuoMode.value && 'tiesuo', jiedaoMode.value && 'jiedao',
    fangtianMode.value && 'fangtian', activeViewAs.value && ('viewAs:' + activeViewAs.value.skillId),
  ].filter(Boolean)
  if (wasActive.length > 0) console.debug('[Mode:clear]', { wasActive: wasActive.join(','), phase: gamePhase.value })

  rendeMode.value = false;       rendeSelectedIds.value = []
  zhihengMode.value = false;     zhihengSelectedIds.value = []
  jieyinMode.value = false;      jieyinSelectedIds.value = []
  fanjianMode.value = false;     fanjianSelectedId.value = ''
  tiesuoMode.value = false;      tiesuoTargets.value = []
  jiedaoMode.value = false;      jiedaoWeaponHolder.value = null; jiedaoShaTarget.value = null
  fangtianMode.value = false;    fangtianTargets.value = []
  activeViewAs.value = null
}

// 铁索连环重铸：弃置此牌摸一张
async function submitTiesuoRecast() {
  if (!tiesuoMode.value) return
  const card = selectedCard.value
  if (!card) return
  await act(() =>
    playYuzhoushaCard(state.value!.id, card.id, {
      targetIndex: mySeat.value,
      targetZone: 'recast',
    }),
  )
  clearAllModeRefs()
}

// 铁索连环：点击座位切换目标选择
function toggleTiesuoTarget(seat: number) {
  if (!tiesuoMode.value) return
  console.log('[tiesuo] toggleTiesuoTarget seat=', seat, 'before=', [...tiesuoTargets.value])
  const idx = tiesuoTargets.value.indexOf(seat)
  if (idx >= 0) {
    tiesuoTargets.value = tiesuoTargets.value.filter((s) => s !== seat)
  } else if (tiesuoTargets.value.length < 2) {
    tiesuoTargets.value = [...tiesuoTargets.value, seat]
  }
  console.log('[tiesuo] toggleTiesuoTarget seat=', seat, 'after=', [...tiesuoTargets.value])
}

// 借刀杀人双目标选择：
// 第一步：选有武器的角色（不能是自己）
// 第二步：选该角色攻击范围内的任意角色（包括使用者自己）
function toggleJiedaoTarget(seat: number) {
  if (!jiedaoMode.value) return
  const player = state.value?.players[seat]
  if (!player || (player.hp ?? 0) <= 0) return

  // 第一步：选被借刀者（必须有武器）
  if (jiedaoWeaponHolder.value === null) {
    if (seat === mySeat.value) return // 不能选自己
    if (!player.weapon) return        // 必须有武器
    jiedaoWeaponHolder.value = seat
    jiedaoShaTarget.value = null      // 清除之前选的出杀目标
    return
  }

  // 第二步：选出杀目标（在被借刀者攻击范围内，不能是被借刀者自己）
  if (jiedaoShaTarget.value === null) {
    if (seat === jiedaoWeaponHolder.value) return // 不能选被借刀者自己
    // 检查是否在攻击范围内（简化：距离 ≤ 武器范围）
    const holder = state.value?.players[jiedaoWeaponHolder.value]
    const weaponRange = holder?.weapon ? getWeaponRange(holder.weapon.kind) : 1
    const dist = getDistance(jiedaoWeaponHolder.value, seat)
    if (dist > weaponRange) return // 不在攻击范围内
    jiedaoShaTarget.value = seat
    return
  }

  // 已选完两个目标，点击已选的可取消
  if (seat === jiedaoWeaponHolder.value) {
    jiedaoWeaponHolder.value = null
    jiedaoShaTarget.value = null
  } else if (seat === jiedaoShaTarget.value) {
    jiedaoShaTarget.value = null
  }
}

// 借刀杀人可选目标判定
function isJiedaoWeaponHolderTarget(seat: number): boolean {
  if (!jiedaoMode.value) return false
  if (seat === mySeat.value) return false
  const player = state.value?.players[seat]
  if (!player || (player.hp ?? 0) <= 0) return false
  return !!player.weapon // 必须有武器
}

function isJiedaoShaTargetable(seat: number): boolean {
  if (!jiedaoMode.value || jiedaoWeaponHolder.value === null) return false
  if (seat === jiedaoWeaponHolder.value) return false
  const player = state.value?.players[seat]
  if (!player || (player.hp ?? 0) <= 0) return false
  // 检查是否在被借刀者的攻击范围内
  const holder = state.value?.players[jiedaoWeaponHolder.value]
  const weaponRange = holder?.weapon ? getWeaponRange(holder.weapon.kind) : 1
  const dist = getDistance(jiedaoWeaponHolder.value, seat)
  return dist <= weaponRange
}

// 辅助函数
function getWeaponRange(kind: string): number {
  const ranges: Record<string, number> = {
    weapon_1: 1, weapon_2: 2, weapon_3: 3, weapon_4: 4, weapon_5: 5,
    weapon_6: 2, weapon_7: 4, weapon_8: 2, weapon_9: 3, weapon_10: 3,
  }
  return ranges[kind] ?? 1
}

// 方天画戟：装备 weapon_4 且手牌只剩最后一张时触发
function canFangtianTrigger(): boolean {
  const weapon = myPlayer.value?.weapon
  if (!weapon || weapon.kind !== 'weapon_4') return false
  return myHand.value.length === 1 // 只剩最后一张手牌
}

function toggleFangtianTarget(seat: number) {
  if (!fangtianMode.value) return
  if (seat === mySeat.value) return // 不能选自己
  const player = state.value?.players[seat]
  if (!player || (player.hp ?? 0) <= 0) return
  // 检查是否在攻击范围内
  const weaponRange = getWeaponRange('weapon_4')
  const dist = getDistance(mySeat.value, seat)
  if (dist > weaponRange) return

  const idx = fangtianTargets.value.indexOf(seat)
  if (idx >= 0) {
    fangtianTargets.value = fangtianTargets.value.filter((s) => s !== seat)
  } else if (fangtianTargets.value.length < 3) {
    fangtianTargets.value = [...fangtianTargets.value, seat]
  }
}

// 方天画戟可选目标判定
function isFangtianTargetable(seat: number): boolean {
  if (!fangtianMode.value) return false
  if (seat === mySeat.value) return false
  const player = state.value?.players[seat]
  if (!player || (player.hp ?? 0) <= 0) return false
  const dist = getDistance(mySeat.value, seat)
  return dist <= getWeaponRange('weapon_4')
}

function getDistance(a: number, b: number): number {
  const n = state.value?.players.length ?? 0
  if (n <= 1) return 0
  const forward = (b - a + n) % n
  const backward = (a - b + n) % n
  return Math.min(forward, backward)
}

function clearTargeting() {
  shaTarget.value = null
  selectedTargetZone.value = ''
  selectedTargetCardId.value = ''
  selectedQilinZone.value = ''
  hitFlashSeat.value = null
  blockFlashSeat.value = null
  // 不清除变牌模式（武圣/奇袭），用户取消选牌后仍可继续用技能
  // clearAllModeRefs()
  // clearAllModeRefs()
}


/** 从后端 counter 同步 ViewAs 模式状态（首次加载时调用） */
const _viewAsSynced = ref(false)
function syncViewAsFromState() {
  if (_viewAsSynced.value) return
  _viewAsSynced.value = true
  const counters = myPlayer.value?.skill_counters
  if (!counters) return
  // 检查是否有任意 ViewAs toggle 已激活
  const viewAsSkillIds = ['wusheng', 'qingguo', 'jiji', 'qixi', 'equip_zhangba', 'longdan', 'longhun', 'longhun_gundam']
  for (const sid of viewAsSkillIds) {
    if ((counters[`${sid}_active`] ?? 0) > 0) {
      const vas = viewAsSkills.value.find(v => v.skill_id === sid)
      if (vas) {
        activeViewAs.value = { skillId: sid, asKind: vas.as_kind, selectCount: vas.select_card, selectedIds: [] }
        break
      }
    }
  }
}

const animations = useYzsAnimations({
  state,
  mySeat,
  opponentSeat,
  myPlayer,
  drawAreaRef,
  handAreaRef,
  playAreaRef,
  tableWrapRef,
  isBoltFlying,
  hitFlashSeat,
  blockFlashSeat,
  isDealing,
  isAnimating,
  displayedHand,
  displayedTableCards,
  displayedDealCounts,
  enteringDrawCardIds,
  centerMessage,
  tableActionHint,
  selectedId,
  selectedDiscardIds,
  syncWeaponSkillTargeting,
  syncViewAsFromState,
  clearTargeting,
})

const {
  syncDisplayFromState,
  appendDrawnCards,
  setTableCard,
  addTableCard,
  collectDiscardBatch,
  collectDrawBatch,
  replayDrawBatch,
  replayDiscardBatch,
  replayEvent,
  sleep,
  applyState,
  runInitialDealAnimation,
  flashSeatHit,
  flashSeatBlocked,
  runShaFlyBolt,
  discardActorHint,
} = animations

const wsGameConnected = ref(false)

// ---- 状态同步模块（从 useYzsStatesync 注入） ----
const statesyncDeps: StatesyncDeps = {
  state, loading, isDealing, isAnimating, gameLog,
  gamelogSkipTypes: GAMELOG_SKIP_TYPES,
  applyState,
  wsGameConnected, isOnline,
}
const { applyRemoteGameState, flushPending } = createStatesync(statesyncDeps)

/** 监听动画/发牌状态：当它们结束时，处理暂存的状态 */
watch([isAnimating, isDealing], ([animating, dealing]) => {
  if (!animating && !dealing && !loading.value) flushPending()
})

useYuzhoushaGameSocket({
  gameId: computed(() => {
    const fromRoute = route.params.gameId
    if (typeof fromRoute === 'string' && fromRoute) return fromRoute
    return state.value?.id ?? ''
  }),
  enabled: computed(
    () => isOnline.value && Boolean(state.value?.id) && state.value?.phase !== 'finished',
  ),
  currentState: state,
  onStatus: (status) => {
    wsGameConnected.value = status === 'open'
  },
  onState: applyRemoteGameState,
})

const { startPollFallback, stopPollFallback } = createPollFallback(statesyncDeps, applyRemoteGameState)

watch(wsGameConnected, (open) => {
  if (isOnline.value && !open) startPollFallback()
  else stopPollFallback()
})

onUnmounted(() => stopPollFallback())

let timeoutInFlight = false

async function handleTimeout() {
  if (!state.value || timeoutInFlight || !phaseTimerActive.value) return

  timeoutInFlight = true
  loading.value = true
  try {
    if (isMyResponse.value) {
      await applyState(await passYuzhoushaResponse(state.value.id))
    } else if (isMyDiscard.value) {
      await applyState(await tickYuzhoushaGame(state.value.id))
    } else if (isMyPlay.value) {
      await applyState(await endYuzhoushaPlay(state.value.id))
    }
  } catch {
    // ignore
  } finally {
    loading.value = false
    timeoutInFlight = false
  }
}

const { secondsLeft } = usePhaseTimer(turnDeadline, phase, phaseTimerActive, handleTimeout)



function toggleDiscardSelection(id: string) {
  const need = discardNeeded.value
  if (need <= 0) return
  const idx = selectedDiscardIds.value.indexOf(id)
  if (idx >= 0) {
    selectedDiscardIds.value = selectedDiscardIds.value.filter((x) => x !== id)
    return
  }
  if (selectedDiscardIds.value.length >= need) return
  selectedDiscardIds.value = [...selectedDiscardIds.value, id]
}

function selectCard(id: string) {
  if (isFinished.value || isDealing.value) return
  // 从手牌或装备区查找卡牌（武圣/奇袭/国色等变牌模式下可用装备区牌）
  let card = myHand.value.find((c) => c.id === id)
  if (!card) {
    const equips = equippedCards(myPlayer.value)
    card = equips.find((c: YzsCard) => c.id === id)
  }
  // 五谷丰登/观星等：从 revealed_cards 中查找
  if (!card) {
    card = state.value?.pending?.revealed_cards?.find((c) => c.id === id)
  }
  if (!card) return

  if (isMyDiscard.value) {
    toggleDiscardSelection(id)
    return
  }

  // ===== 模式选牌路由（统一 toggleIdInList 模式，替代 4 段重复代码） =====
  for (const m of playModeSelectMap) {
    if (m.active.value && isMyPlay.value) { console.debug('[Select:mode]', { cardId: id, phase: gamePhase.value }); m.select(id); return }
  }
  // ===== ViewAs 统一变牌选牌 =====
  if (activeViewAs.value && (isMyPlay.value || isMyResponse.value)) {
    const av = activeViewAs.value
    const vas = viewAsSkills.value.find(v => v.skill_id === av.skillId)
    console.log('[selectCard] ViewAs path: skillId=', av.skillId, 'cardId=', id, 'vas=', vas?.skill_id)
    let cardObj = myHand.value.find(c => c.id === id) ?? null
    if (!cardObj && vas && (vas.position === 'he' || vas.position === 'e')) {
      cardObj = equippedCards(myPlayer.value).find(c => c.id === id) ?? null
    }
    console.log('[selectCard] cardObj=', cardObj?.kind, 'isCardSelectableForViewAs=', cardObj ? isCardSelectableForViewAs(cardObj) : false)
    if (cardObj && isCardSelectableForViewAs(cardObj)) {
      const idx = av.selectedIds.indexOf(id)
      if (idx >= 0) {
        av.selectedIds.splice(idx, 1)
        if (av.selectedIds.length === 0) selectedId.value = ''
      } else if (av.selectedIds.length < av.selectCount) {
        av.selectedIds = [...av.selectedIds, id]
        selectedId.value = id
      }
    }
    return
  }

  // [已废弃] 旧变牌选牌分支，已被 activeViewAs 接管
  // if (activeViewAs.value?.skillId === 'qixi' && isMyPlay.value) { ... }
  // if (activeViewAs.value?.skillId === 'guose' && isMyPlay.value) { ... }
  // if (activeViewAs.value?.skillId === 'shuangxiong' && isMyPlay.value) { ... }
  // ===== ViewAs 变牌选牌结束 =====

  if (isLiuliOffer.value && isMyResponse.value) {
    liuliSelectedId.value = liuliSelectedId.value === id ? '' : id
    return
  }

  if (isGanglieChoice.value) { toggleIdInList(ganglieDiscardIds, id, 2); return }

  if (isDdzJudgeCancel.value) { toggleIdInList(ddzCancelDiscardIds, id, 2); return }

  if (isYijiGive.value && isMyResponse.value) {
    if (yijiSelectedIds.value.includes(id)) {
      yijiSelectedIds.value = yijiSelectedIds.value.filter((x) => x !== id)
    } else if (yijiSelectedIds.value.length < yijiGiveRemaining.value) {
      yijiSelectedIds.value = [...yijiSelectedIds.value, id]
      if (shaTarget.value == null) {
        shaTarget.value = opponentSeat.value
      }
    }
    return
  }

  if (selectedId.value === id) {
    selectedId.value = ''
    if (needsOpponentTarget(card)) clearTargeting()
    if (card.kind === 'tiesuo') clearAllModeRefs()
    if (card.kind === 'jiedao') clearAllModeRefs()
    return
  }

  selectedId.value = id
  // 方天画戟：最后一张手牌是杀时，进入多目标选择模式
  if (isMyPlay.value && cardPlaysAsSha(card) && canFangtianTrigger()) {
    fangtianMode.value = true
    fangtianTargets.value = []
    clearAllModeRefs()
    return
  }
  // 借刀杀人：进入双目标选择模式（先选被借刀者，再选出杀目标）
  if (isMyPlay.value && card.kind === 'jiedao') {
    jiedaoMode.value = true
    jiedaoWeaponHolder.value = null
    jiedaoShaTarget.value = null
    clearAllModeRefs()
    return
  }
  // 铁索连环：进入多目标选择模式
  if (isMyPlay.value && card.kind === 'tiesuo') {
    tiesuoMode.value = true
    tiesuoTargets.value = []
    clearAllModeRefs()
  }
  if (!(isMyPlay.value && canTargetOpponentWith(card))) {
    clearTargeting()
  }
}


async function act(fn: () => Promise<YuzhoushaState>, opts?: { allowAnimating?: boolean }) {
  if (!state.value) { console.warn('[act] 丢弃：state 为空'); return }
  if (loading.value) { console.warn('[act] 丢弃：loading 中', { phase: state.value?.phase, step: state.value?.turn_step }); return }
  if (isDealing.value) { console.warn('[act] 丢弃：发牌中'); return }
  if (!opts?.allowAnimating && isAnimating.value) { console.warn('[act] 丢弃：动画中', { phase: state.value?.phase, mode: state.value?.pending?.response_mode }); return }
  loading.value = true
  try {
    const next = await fn()
    // 写入日志（在动画完成后执行，确保日志不领先动画）
    const newEvents = next.events ?? []
    await applyState(next)
    for (const e of newEvents) {
      if (e.message && !GAMELOG_SKIP_TYPES.has(e.type)) {
        gameLog.value = [...gameLog.value, { round: next.round ?? 0, turn: next.current_turn, msg: e.message }].slice(-200)
      }
    }
  } catch (err) {
    toastError(err instanceof Error ? err.message : '操作失败')
  } finally {
    loading.value = false
  }
}

async function submitCancelWusheng() {
  if (!state.value || !canCancelWusheng.value) return
  selectedId.value = ''
  clearTargeting()
  await act(() => useYuzhoushaSkill(state.value!.id, 'wusheng'))
  activeViewAs.value = null
}

/** submitSkill 路由表：需要特殊参数（选牌/选目标）的技能在此注册，其余走通用 API */
const skillSubmitMap: Record<string, () => Promise<void>> = {
  rende: async () => {
    if (rendeSelectedIds.value.length === 0 || shaTarget.value == null) return
    await act(() => useYuzhoushaSkill(state.value!.id, 'rende', { targetIndex: shaTarget.value!, cardIds: [...rendeSelectedIds.value] }))
    clearAllModeRefs()
  },
  zhiheng: async () => {
    if (zhihengSelectedIds.value.length === 0) return
    await act(() => useYuzhoushaSkill(state.value!.id, 'zhiheng', { cardIds: [...zhihengSelectedIds.value] }))
    clearAllModeRefs()
  },
  jieyin: async () => {
    if (jieyinSelectedIds.value.length !== 2 || shaTarget.value == null) return
    await act(() => useYuzhoushaSkill(state.value!.id, 'jieyin', { targetIndex: shaTarget.value!, cardIds: [...jieyinSelectedIds.value] }))
    clearAllModeRefs()
  },
  fanjian: async () => {
    if (fanjianSelectedId.value === '') return
    await act(() => useYuzhoushaSkill(state.value!.id, 'fanjian', { cardIds: [fanjianSelectedId.value] }))
    clearAllModeRefs()
  },
  guose: async () => {
    if (guoseSelectedId.value === '') return
    await act(() => useYuzhoushaSkill(state.value!.id, 'guose', { targetIndex: opponentSeat.value, cardIds: [guoseSelectedId.value] }))
    clearAllModeRefs()
  },
  shuangxiong: async () => {
    if (isMyDraw.value) { await act(() => useYuzhoushaSkill(state.value!.id, 'shuangxiong')); return }
    if (shuangxiongSelectedId.value === '') return
    await act(() => useYuzhoushaSkill(state.value!.id, 'shuangxiong', { cardIds: [shuangxiongSelectedId.value] }))
    clearAllModeRefs()
  },
  tuxi: async () => {
    if (isMyDraw.value) await act(() => useYuzhoushaSkill(state.value!.id, 'tuxi', { targetZone: 'skip_1' }))
  },
  yinghun: async () => {
    await act(() => useYuzhoushaSkill(state.value!.id, 'yinghun', { targetIndex: opponentSeat.value }))
  },
}

/** 统一技能提交（声明式路由表 + Pending 注册表 + 通用 API） */
async function submitSkill(skillId: string) {
  if (!state.value || loading.value) return
  console.debug('[Skill:submit]', { skillId, phase: state.value?.phase, turn_step: state.value?.turn_step })

  // 路径 1: Pending 声明式注册表（响应阶段 / TakeWindow）
  const ctx = makePendingContext()
  if (ctx && (await pendingSubmitSkill(ctx, skillId))) { console.debug('[Skill:submit] routed via pending', { skillId }); return }

  // 路径 2: 技能路由表（需特殊参数）
  const handler = skillSubmitMap[skillId]
  if (handler) { console.debug('[Skill:submit] routed via skillSubmitMap', { skillId }); await handler(); return }

  // 路径 3: 通用 API 调用
  console.debug('[Skill:submit] generic API call', { skillId })
  await act(() => useYuzhoushaSkill(state.value!.id, skillId))
}

async function submitFanjianSuit(suit: string) {
  const ctx = makePendingContext()
  if (!ctx) return
  await pendingSubmitAction(ctx, `fanjian_suit:${suit}`)
}

async function submitYinghunOption(option: 'opp_draw_x_discard_1' | 'opp_draw_1_discard_x') {
  const ctx = makePendingContext()
  if (!ctx) return
  const action = option === 'opp_draw_1_discard_x' ? 'yinghun_opp_draw_1_discard_x' : 'yinghun_opp_draw_x_discard_1'
  await pendingSubmitAction(ctx, action)
}

async function submitYinghunDiscard() {
  if (!state.value || !canSubmitYinghunDiscard.value) return
  await submitSkill('yinghun')
}

async function submitPassYijiGive() {
  const ctx = makePendingContext()
  if (!ctx) return
  await pendingSubmitAction(ctx, 'yiji_pass_give')
}

async function submitTuxiSkip(skip: 1 | 2) {
  if (!state.value || loading.value || !isMyDraw.value) return
  await act(() =>
    useYuzhoushaSkill(state.value!.id, 'tuxi', {
      targetZone: skip === 2 ? 'skip_2' : 'skip_1',
    }),
  )
}

async function submitGanglieTakeDamage() {
  const ctx = makePendingContext()
  if (!ctx) return
  await pendingSubmitAction(ctx, 'ganglie_take_damage')
}

async function submitGanglieDiscard() {
  if (!state.value || !canSubmitGanglieDiscard.value) return
  await submitSkill('ganglie')
}

function isSkillActivatable(skill: YzsSkillMeta) {
  if (skillBlockedInMode(skill, state.value?.mode)) return false
  // 响应阶段：通过 Pending 注册表检查（优先于被动技过滤）
  const ctx = makePendingContext()
  if (ctx && isMyResponse.value) {
    const handled = pendingCanSubmitSkill(ctx, skill.id)
    if (handled !== undefined) return handled
  }
  // 被动/觉醒/锁定技（无 ViewAs 交互）：不显示激活按钮
  if ((skill.kind === 'passive' || skill.kind === 'awakening' || skill.kind === 'locked') &&
      !viewAsSkills.value.some(v => v.skill_id === skill.id && !v.passive)) return false
  // 非被动 ViewAs 技能（武圣/奇袭/丈八等）：始终可激活以 toggle
  for (const vas of viewAsSkills.value) {
    if (vas.skill_id === skill.id && !vas.passive) return true
  }
  return activatableSkillIds.value.has(skill.id)
}

/** onCharacterSkillClick 统一技能路由（声明式，零硬编码技能名） */
/** 点击特定 ViewAs 条目（龙魂等多条目技能）：直接设 activeViewAs 的 selectCount/asKind */
async function onViewAsEntryClick(vas: YzsViewAsSkill) {
  if (!vas.is_active || vas.passive) return
  const wasActive = activeViewAs.value?.skillId === vas.skill_id && activeViewAs.value?.selectCount === vas.select_card
  if (wasActive) {
    activeViewAs.value = null
    selectedId.value = ''
    return
  }
  // 如果技能尚未 toggle，先 toggle（龙魂需要激活 counter）
  if (hasViewAsToggle(vas.skill_id)) {
    const s = await useYuzhoushaSkill(state.value!.id, vas.skill_id)
    if (s) await applyState(s)
  }
  activeViewAs.value = {
    skillId: vas.skill_id,
    asKind: vas.as_kind,
    selectCount: vas.select_card,
    selectedIds: [],
  }
  selectedId.value = ''
}

async function onCharacterSkillClick(skill: YzsSkillMeta) {
  if (skillBlockedInMode(skill, state.value?.mode)) return

  // 路径 1: 响应阶段 → Pending 注册表 → ViewAs 路由
  if (isMyResponse.value) {
    const ctx = makePendingContext()
    if (ctx && await pendingSubmitSkill(ctx, skill.id)) return
    // ViewAs 技能（武圣等）需要前端 activeViewAs 状态，不能只走 submitSkill
    if (viewAsSkills.value.some(v => v.skill_id === skill.id && !v.passive)) {
      await activateSkill(skill.id)
      return
    }
  }

  // 路径 2: 出牌阶段 → activateSkill（含 ViewAs 统一路径 + rende/zhiheng/jieyin/fanjian）
  if (isMyPlay.value && activatableSkillIds.value.has(skill.id)) {
    await activateSkill(skill.id)
    return
  }

  // 路径 3: 摸牌阶段 / 准备阶段 / 其他 → 通用 submitSkill
  if (activatableSkillIds.value.has(skill.id)) {
    void submitSkill(skill.id)
  }
}

/** activateSkill 激活技能（设置 UI 模式 / ViewAs 状态）
 *
 * 路径 1: 模式技能（rende/zhiheng/jieyin/fanjian）→ 设 UI 标志位
 * 路径 2: ViewAs 统一路径（wusheng/qixi/guose/丈八等）→ activeViewAs toggle
 * 路径 3: 其他 → 委托 submitSkill */
/** 技能路由表：新增需 UI 模式变量的技能在此加条目（替代硬编码 if 分支） */
const skillRouteMap: Record<string, () => void> = {
  rende: () => { clearAllModeRefs(); rendeMode.value = true; selectedId.value = '' },
  zhiheng: () => { clearAllModeRefs(); zhihengMode.value = true; selectedId.value = '' },
  jieyin: () => { clearAllModeRefs(); jieyinMode.value = true; shaTarget.value = opponentSeat.value; selectedId.value = '' },
  fanjian: () => { clearAllModeRefs(); fanjianMode.value = true;  selectedId.value = '' },
}

async function activateSkill(skillId: string) {
  console.debug('[Skill:activate]', { skillId, route: !!skillRouteMap[skillId], phase: state.value?.phase, turn_step: state.value?.turn_step })
  // 路由表优先（模式技能）
  const route = skillRouteMap[skillId]
  if (route) { console.debug('[Skill:activate] routed via skillRouteMap', { skillId }); route(); return }

  // ViewAs 统一点击激活（wusheng/qixi/guose/双雄/丈八等）。
  // 简化规则：点击=激活，取消=关闭，出牌=自动关闭。不高亮按钮。
  const vas = viewAsSkills.value.find(v => v.skill_id === skillId)
  if (vas && (isMyPlay.value || isMyResponse.value)) {
    const hasToggle = hasViewAsToggle(skillId)
    // 已激活 → 不做任何事（不再 toggle off，取消按钮负责关闭）
    if (isViewAsSkillActive(skillId)) return
    // 龙魂：selectCount=2，允许选 1 或 2 张，提交时决定单卡/双卡
    const maxSelect = (skillId === 'longhun' || skillId === 'longhun_gundam') ? 2 : vas.select_card
    activeViewAs.value = { skillId, asKind: vas.as_kind, selectCount: maxSelect, selectedIds: [] }
    if (hasToggle) {
      await act(() => useYuzhoushaSkill(state.value!.id, skillId))
    }
    selectedId.value = ''
    return
  }

  // 其他 → 通用提交
  console.debug('[Skill:activate] generic submit', { skillId })
  void submitSkill(skillId)
}

async function submitPassPrepare() {
  if (!state.value || !isMyPrepare.value) return
  await act(() => passYuzhoushaPrepare(state.value!.id))
}

async function submitPassDraw() {
  if (!state.value || !isMyDrawPhase.value) return
  await act(() => passYuzhoushaDraw(state.value!.id))
}

/** 摸牌阶段确认发动技能（取第一个可发动的摸牌阶段技能） */
async function submitDrawSkillConfirm() {
  if (!state.value || !isMyDraw.value) return
  const skill = myDrawPhaseSkills.value[0]
  if (!skill) return
  await act(() => useYuzhoushaSkill(state.value!.id, skill.id))
}

async function submitPeekDeck() {
  if (!state.value || !canSubmitPeekDeck.value) return
  const ctx = makePendingContext()
  if (ctx) await pendingSubmitPlay(ctx)
}

async function submitPlayCard() {
  if (!state.value || !canSubmitPlay.value) return

  if (isPeekDeck.value) {
    const ctx = makePendingContext()
    if (ctx && (await pendingSubmitPlay(ctx))) return
    return
  }

  if (isMyDiscard.value) {
    await act(() => discardYuzhoushaCards(state.value!.id, [...selectedDiscardIds.value]))
    selectedDiscardIds.value = []
    return
  }

  // AOE/桃园/五谷阶段：非目标玩家出无懈可击介入
  if (!isMyResponse.value && state.value?.phase === 'response' && (state.value?.pending?.allow_wuxiek === true || state.value?.pending?.response_mode === 'wuxiek_trick')) {
    const card = selectedCard.value
    if (card && card.kind === 'wuxiek') {
      await act(() => respondYuzhoushaCard(state.value!.id, card.id))
      return
    }
    return
  }

  if (isMyResponse.value) {
    // ViewAs 多牌优先：跳过 pending 单牌逻辑
    if (!(activeViewAs.value && activeViewAs.value.selectCount >= 2 && activeViewAs.value.selectedIds.length >= 2)) {
      const ctx = makePendingContext()
      if (ctx && (await pendingSubmitPlay(ctx))) return
    }

    // ViewAs 多牌模式（丈八蛇矛/龙魂等 N 卡合成，响应阶段出杀/闪/无懈）
    if (activeViewAs.value && activeViewAs.value.selectCount >= 2) {
      const av = activeViewAs.value
      const isLonghun = av.skillId === 'longhun' || av.skillId === 'longhun_gundam'
      if (av.selectedIds.length === av.selectCount || (isLonghun && av.selectedIds.length >= 1)) {
        if (isLonghun) {
          await act(() => useYuzhoushaSkill(state.value!.id, av.skillId, { cardIds: [...av.selectedIds] }))
        } else {
          await act(() => respondZhangbaSha(state.value!.id, [...av.selectedIds]))
        }
        activeViewAs.value = null
        if (hasViewAsToggle(av.skillId)) {
          try { state.value = await useYuzhoushaSkill(state.value!.id, av.skillId) } catch {}
        }
        if (av.skillId === 'equip_zhangba') {
          try { state.value = await useYuzhoushaSkill(state.value!.id, av.skillId) } catch {}
        }
        return
      }
    }

    const card = selectedCard.value
    if (!card) return
    if (card.kind === 'wuxiek' && canPlayWuxiek.value) {
      await act(() => respondYuzhoushaCard(state.value!.id, card.id))
      return
    }
    if (card.kind !== responseRequiredKind.value && !cardPlaysAsSha(card) && !cardPlaysAsShan(card) && !cardPlaysAsTao(card)) {
      return
    }
    if (responseRequiredKind.value === 'shan' && !cardPlaysAsShan(card)) {
      return
    }
    if (responseRequiredKind.value === 'sha' && !cardPlaysAsSha(card)) {
      return
    }
    await act(() => respondYuzhoushaCard(state.value!.id, card.id))
    // ViewAs 变牌打出后自动取消
    if (activeViewAs.value) {
      const av = activeViewAs.value
      activeViewAs.value = null
      const needsToggleOff = hasViewAsToggle(av.skillId)
      if (needsToggleOff) {
        try { state.value = await useYuzhoushaSkill(state.value!.id, av.skillId) } catch {}
      }
    }
    return
  }

  if (isJijiHeal.value) {
    const card = selectedCard.value
    if (!card) return
    await act(() => playYuzhoushaCard(state.value!.id, card.id, mySeat.value))
    return
  }

  if (isMyPlay.value) {
    // 技能模式提交（rende/zhiheng/jieyin/fanjian）→ 路由表
    for (const m of modeCanSubmitMap) {
      if (m.skillId && m.active.value && m.check()) { console.debug('[Submit:skill]', { skillId: m.skillId }); await submitSkill(m.skillId); return }
    }
    // 武器模式提交（tiesuo/fangtian/jiedao）→ 路由表
    const weapon = weaponSubmitMap.find(w => w.active.value)
    if (weapon) { console.debug('[Submit:weapon]', { phase: gamePhase.value }); await weapon.submit(); return }
    console.log('[submitPlayCard] REACHED ViewAs check, activeViewAs=', activeViewAs.value?.skillId, 'isMyResponse=', isMyResponse.value, 'isMyPlay=', isMyPlay.value, 'isDyingRescue=', isDyingRescue.value)
    // ===== ViewAs 统一变牌提交（替换 zhangbaMode/wushengMode/qixiMode 硬编码） =====
    if (activeViewAs.value) {
      const av = activeViewAs.value
      console.log('[ViewAs] submitPlayCard: skillId=', av.skillId, 'selectedIds=', av.selectedIds, 'selectCount=', av.selectCount)
      if (av.selectedIds.length >= 1) {
        const isLonghun = av.skillId === 'longhun' || av.skillId === 'longhun_gundam'
        if (isLonghun && av.selectedIds.length === 2) {
          // 龙魂双牌：走 zhangba 路径 → 后端 TryZhangbaSha → activeTwoCardViewAs
          const targetIdx = shaTarget.value ?? mySeat.value
          activeViewAs.value = null
          await act(() =>
            playYuzhoushaCard(state.value!.id, av.selectedIds[0], {
              targetIndex: targetIdx,
              zhangbaSecondCardId: av.selectedIds[1],
            }),
          )
        } else if (av.selectCount >= 2 && !isLonghun) {
          // 丈八蛇矛等固定多牌：走 zhangba 路径
          const targetIdx = shaTarget.value ?? mySeat.value
          activeViewAs.value = null
          await act(() =>
            playYuzhoushaCard(state.value!.id, av.selectedIds[0], {
              targetIndex: targetIdx,
              zhangbaSecondCardId: av.selectedIds[1],
            }),
          )
        } else {
          // 单牌变牌（武圣/奇袭/国色等）—— 响应阶段已在前面 isMyResponse 块中单独处理
          console.log('[ViewAs] single-card play, skillId=', av.skillId, 'cardId=', av.selectedIds[0])
          if (shaTarget.value != null) {
            await act(() => playYuzhoushaCard(state.value!.id, av.selectedIds[0], shaTarget.value!))
          } else if (isMyPlay.value) {
            await act(() => playYuzhoushaCard(state.value!.id, av.selectedIds[0], mySeat.value))
          }
        }
        console.log('[ViewAs] play completed, Phase=', state.value?.phase, 'TurnStep=', state.value?.turn_step, 'loading=', loading.value)
        // 清除前端 ViewAs 状态 + 后端 counter（所有变牌统一：使用后自动关闭）
        const needsToggleOff = hasViewAsToggle(av.skillId)
        console.log('[ViewAs] needsToggleOff=', needsToggleOff, 'av.skillId=', av.skillId)
        activeViewAs.value = null
        if (needsToggleOff) {
          try { state.value = await useYuzhoushaSkill(state.value!.id, av.skillId) } catch {}
        }
        return
      }
      console.log('[ViewAs] selectedIds length !== selectCount, not submitting')
    }

    // [已废弃] 旧丈八提交，已被 activeViewAs 接管
    // if (zhangbaMode.value && zhangbaSelectedIds.value.length === 2) { ... }

    const card = selectedCard.value
    if (!card) return

    // [已废弃] 旧武圣提交，已被 activeViewAs 接管
    // if (cardPlaysAsSha(card) && shaTarget.value != null) { ... clearAllModeRefs() ... }
    // ===== ViewAs 变牌提交结束 =====

    if (card.kind === 'tao') {
      await act(() => playYuzhoushaCard(state.value!.id, card.id, mySeat.value))
      return
    }

    if (isEquipCard(card)) {
      await act(() => playYuzhoushaCard(state.value!.id, card.id, mySeat.value))
      return
    }

    if (needsOpponentTarget(card) && shaTarget.value != null) {
      await act(() =>
        playYuzhoushaCard(state.value!.id, card.id, {
          targetIndex: shaTarget.value!,
          targetZone: selectedTargetZone.value || undefined,
          targetCardId: selectedTargetCardId.value || undefined,
        }),
      )
      return
    }

    if (needsSelfTarget(card)) {
      await act(() => playYuzhoushaCard(state.value!.id, card.id, mySeat.value))
    }
  }
}

async function submitEndTurn() {
  if (!state.value || !canSubmitEndTurn.value) return
  clearTargeting()
  selectedId.value = ''
  await act(() => endYuzhoushaPlay(state.value!.id))
}

async function submitCancelResponse() {
  if (!state.value) return
  if (loading.value || isAnimating.value) return
  selectedId.value = ''
  await act(() => passYuzhoushaResponse(state.value!.id))
}

async function submitPassAllWuxiek() {
  if (!state.value) return
  if (loading.value) return
  selectedId.value = ''
  await act(() => passAllWuxiek(state.value!.id), { allowAnimating: true })
}

/** 出牌阶段取消当前 ViewAs 变牌激活 */
async function submitCancelActivateSkill() {
  if (!state.value) return
  // 优先用 activeViewAs，其次找第一个活跃的 toggle 技能
  const skillId = activeViewAs.value?.skillId
    ?? viewAsSkills.value.find(v => v.is_active && v.needs_toggle)?.skill_id
  if (!skillId) return
  if (hasViewAsToggle(skillId)) {
    await act(() => useYuzhoushaSkill(state.value!.id, skillId))
  }
  activeViewAs.value = null
  selectedId.value = ''
}

async function submitBaguaJudge() {
  if (!state.value || !canSubmitBagua.value) return
  selectedId.value = ''
  await act(() => baguaYuzhoushaJudge(state.value!.id))
}

async function loadGame(gameId: string) {
  loading.value = true
  try {
    const next = await getYuzhoushaState(gameId)
    // 写入初始日志（在动画完成后，日志不领先画面）
    const newEvents = next.events ?? []
    await runInitialDealAnimation(next)
    for (const e of newEvents) {
      if (e.message && !GAMELOG_SKIP_TYPES.has(e.type)) {
        gameLog.value = [...gameLog.value, { round: next.round ?? 0, turn: next.current_turn, msg: e.message }].slice(-200)
      }
    }
  } catch (err) {
    toastError(err instanceof Error ? err.message : '加载对局失败')
    if (isOnline.value && roomId.value) {
      const mode = state.value?.mode ?? '1v1'
      await router.replace({ path: '/lobby', query: { room: roomId.value, mode } })
    } else {
      await router.replace('/lobby')
    }
  } finally {
    loading.value = false
  }
}

async function restart() {
  selectedId.value = ''
  clearTargeting()
  if (isOnline.value && roomId.value) {
    const mode = state.value?.mode ?? '1v1'
    await router.push({ path: '/lobby', query: { room: roomId.value, mode } })
    return
  }
  const mode = state.value?.mode
  const pickPath =
    mode && mode !== '1v1'
      ? { path: '/lobby', query: { mode } }
      : '/lobby'
  await router.push(pickPath)
}

onMounted(() => {
  const gameId = route.params.gameId as string
  if (!gameId) {
    void router.replace('/lobby')
    return
  }
  void loadGame(gameId)
})

  const api = {
    act,
    activatableSkillIds,
    activatableSkills,
    activateSkill,
    addTableCard,
    appendDrawnCards,
    applyState,
    attackRangeOf,
    blockFlashSeat,
    canCancelWusheng,
    canInteract,
    canPlayCard,
    canPlaySha,
    canPlayWuxiek,
    canSubmitBagua,
    canSubmitCancel,
    canSubmitChixiong,
    canSubmitGuanshifu,
    canSubmitEndTurn,
    canSubmitFankui,
    canSubmitGanglieDiscard,
    canSubmitDdzJudgeCancel,
    canSubmitGuicai,
    canSubmitGuidao,
    canSubmitLeiji,
    canSubmitLiuli,
    canSubmitPeekDeck,
    canSubmitPlay,
    canSubmitPojun,
    canSubmitQixi,
    canSubmitTianxiang,
    canSubmitTuxi,
    canSubmitYijiGive,
    canSubmitYinghunDiscard,
    canTargetOpponentWith,
    canTargetSeat,
    canUsePeekDeckUI,
    cardLabel,
    cardPlaysAsSha,
    cardPlaysAsShan,
    cardPlaysAsTao,
    cardValidForShuangxiong,
    centerHint,
    centerMessage,
    resolvePendingHint: () => {
      const ctx = makePendingContext()
      return ctx ? pendingHint(ctx) : null
    },
    gameLog,
    clearAllModeRefs,
    clearTargeting,
    collectDiscardBatch,
    collectDrawBatch,
    crossSeats,
    discardActorHint,
    discardNeeded,
    displayedDealCounts,
    displayedHand,
    displayedTableCards,
    distanceToSeat,
    drawAreaRef,
    enemySeats,
    enteringDrawCardIds,
    equipSlotOf,
    equipTagLabel,
    equipTagTitle,
    equippedCards,
    fanjianMode,
    fanjianSelectedId,
    fankuiTargetOptions,
    chongzhenTargetOptions,
    flashSeatBlocked,
    flashSeatHit,
    ganglieDiscardIds,
    ddzCancelDiscardIds,
    guoseSelectedId,
    handAreaRef,
    handLayoutStyle,
    handleTimeout,
    hasMySkill,
    hitFlashSeat,
    hasTeamMode,
    isAnimating,
    isBlackCard,
    isCardSelectableForViewAs,
    isBoltFlying,
    isDealing,
    isDiamondCard,
    isDyingRescue,
    isChixiong,
    isChongzhen,
    isGuanshifu,
    isFanjianSuit,
    isFankui,
    isFinished,
    isGanglieChoice,
    isDdzJudgeCancel,
    isGanglieOffer,
    isGuanYuFollow,
    isGuicai,
    isGuidao,
    isJianxiong,
    isJijiHeal,
    isJijiangRespond,
    isKongchengProtected,
    isLeijiOffer,
    isLiuliOffer,
    isLuanwu,
    isMyDiscard,
    isMyDraw,
    isMyDrawPhase,
    isMyPlay,
    isMyPrepare,
    isMyResponse,
    isMyTurn,
    isPeekDeck,
    isPojun,
    isQilinBow,
    isQixiTake,
    isRedCard,
    isResponse,
    isSeatTargetable,
    isSkillActivatable,
    isViewAsSkillActive,
    hasActiveToggleSkill,
    activeToggleSkillName,
    isSkillOnlyResponse,
    isTianxiangOffer,
    isTuxiTake,
    tuxiTargetSeats,
    selectedTuxiSeats,
    toggleTuxiSeat,
    canSubmitTuxiTargets,
    submitTuxiTargets,
    submitTuxiSkipTake,
  isWuguPick,
  isWuguActive,
  isWuguBoardVisible,
  wuguPickedCards,
  wuguRevealedAllCache,
  isWuxiekOffer,
  isAoeWuxiekOffer,
    isYijiGive,
    isYijiOffer,
    isYinghunChoice,
    isYinghunDiscard,
    jieyinMode,
    jieyinSelectedIds,
    judgeAreaCards,
    liuliSelectedId,
    loadGame,
    loading,
    myCharacterSkills,
    myDrawPhaseSkills,
    drawPhaseHint,
    myHand,
    myPlayer,
    mySeat,
    needsOpponentTarget,
    needsSelfTarget,
    onCharacterSkillClick,
    onViewAsEntryClick,
    onPeekDragEnd,
    onPeekDragOver,
    onPeekDragStart,
    onPeekDrop,
    onPeekZoneDrop,
    onTargetOpponent,
    onTargetSeat,
    handleSeatTarget,
    tiesuoMode,
    tiesuoTargets,
    submitTiesuoRecast,
    clearAllModeRefs,
    jiedaoMode,
    jiedaoWeaponHolder,
    jiedaoShaTarget,
    isJiedaoWeaponHolderTarget,
    isJiedaoShaTargetable,
    fangtianMode,
    fangtianTargets,
    isFangtianTargetable,
    opponent,
    opponentHandCount,
    opponentHasKongcheng,
    opponentSeat,
    peekDeckBottomIds,
    peekDeckCard,
    peekDeckSkillId,
    peekDeckTopIds,
    peekDrag,
    phase,
    phaseTimerActive,
    pickFankuiTarget,
    pickOpponentCardTarget,
    pickPojunTarget,
    pickTuxiTarget,
    playAreaRef,
    pojunTargetOptions,
    qilinHorseOptions,
    qixiSelectedId,
    qixiTargetOptions,
    removeJudgeCardFromPlayer,
    removeKnownCardFromPlayer,
    rendeMode,
    rendeSelectedIds,
    replayDiscardBatch,
    replayDrawBatch,
    replayEvent,
    responseRequiredKind,
    restart,
    ringDistance,
    route,
    router,
    runInitialDealAnimation,
    runShaFlyBolt,
    seatAt,
    seatHandCount,
    seatPanelClass,
    secondsLeft,
    selectCard,
    selectedCard,
    selectedCardNeedsTargetCard,
    selectedDiscardIds,
    selectedId,
    selectedQilinZone,
    selectedTargetCardId,
    selectedTargetZone,
    setTableCard,
    shaTarget,
    showActionButton,
    showSeatSkillPanels,
    showSeatTimer,
    shuangxiongActive,
    shuangxiongRefIsRed,
    shuangxiongSelectedId,
    sleep,
    state,
    submitBaguaJudge,
    submitCancelResponse,
    submitPassAllWuxiek,
    submitCancelWusheng,
    submitCancelActivateSkill,
    submitChixiongDiscard,
    submitChixiongSkip,
    guanshifuDiscardIds,
    toggleGuanshifuCard,
    submitGuanshifuDiscard,
    submitGuanshifuSkip,
    submitDrawSkillConfirm,
    submitEndTurn,
    submitFanjianSuit,
    submitGanglieDiscard,
    submitGanglieTakeDamage,
    submitPassDraw,
    submitPassPrepare,
    submitPassYijiGive,
    submitPeekDeck,
    submitPlayCard,
    submitSkill,
    submitTuxiSkip,
    submitYinghunDiscard,
    submitYinghunOption,
    syncDisplayFromState,
    syncWeaponSkillTargeting,
    tableActionHint,
    tableWrapRef,
    isGuoHeTake,
    isTanNangTake,
    isTakeWindow,
    takeWindowTargetOptions,
    takeableOptionsForPlayer,
    takeableTargetOptions,
    teammateSeat,
    toastError,
    toggleDiscardSelection,
    trickStaysInJudge,
    turnDeadline,
    tuxiTargetOptions,
    weaponRange,
    viewAsSkills,
    activeViewAs,
    viewAsSkillHint,
    wushengSkillHint,
    yijiGiveRemaining,
    yijiSelectedIds,
    zhihengMode,
    zhihengSelectedIds,
  }
  return api
}