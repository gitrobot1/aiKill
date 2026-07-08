<script setup lang="ts">
import { computed, ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import YzsActionBar from '../components/yuzhousha/YzsActionBar.vue'
import YzsHandZone from '../components/yuzhousha/YzsHandZone.vue'
import YzsGameLog from '../components/yuzhousha/YzsGameLog.vue'
import YzsGameOver from '../components/yuzhousha/YzsGameOver.vue'
import YzsLayout1v1 from '../components/yuzhousha/YzsLayout1v1.vue'
import { Game as GameEngine, type CardDef } from '../engine/game'
import { Player as GamePlayer, type PlayerState } from '../engine/player'
import { provideYzsGameSimple, type YzsGameCtx } from '../composables/yuzhousha/useYzsGameSimple'
import { numberLabel, suitColor } from '../engine/card'
import { animateDraw, animatePlay, animateDiscard, animateHit, animateShaFly } from '../engine/anim-adapter'
import CardPicker, { type PickerOption } from '../components/yuzhousha/CardPicker.vue'

const router = useRouter()

// 卡牌显示工具
function suitSymbol(suit: string): string {
  const map: Record<string, string> = { S: '♠', H: '♥', C: '♣', D: '♦' }
  return map[suit] || suit
}
function cardNameCN(name: string): string {
  const map: Record<string, string> = {
    sha: '杀', shan: '闪', tao: '桃', jiu: '酒',
    wuzhong: '无中', guohe: '过河', shunshou: '顺手', juedou: '决斗',
    nanman: '南蛮', wanjian: '万箭', wugu: '五谷', taoyuan: '桃园',
    jiedao: '借刀', wuxie: '无懈',
  }
  return map[name] || name
}

// ===== 创建引擎 =====
const engine = new GameEngine(['你', '对手'])

/** 牌桌中间显示的牌（yzs: displayedTableCards） */
const TABLE_CARD_TTL = 3000
const TABLE_CARD_MAX = 8
const displayedTableCards = ref<CardDef[]>([])
const tableCardTimers = new Map<string, number>()

function addTableCard(card: CardDef) {
  const now = Date.now()
  const fresh = displayedTableCards.value.filter(c => {
    const expireAt = tableCardTimers.get(c.id)
    return expireAt == null || expireAt > now
  })
  tableCardTimers.set(card.id, now + TABLE_CARD_TTL)
  fresh.push(card)
  while (fresh.length > TABLE_CARD_MAX) {
    const removed = fresh.shift()
    if (removed) tableCardTimers.delete(removed.id)
  }
  displayedTableCards.value = fresh
  setTimeout(() => {
    tableCardTimers.delete(card.id)
    if (displayedTableCards.value.length <= 1 && displayedTableCards.value[0]?.id === card.id) return
    displayedTableCards.value = displayedTableCards.value.filter(c => c.id !== card.id)
  }, TABLE_CARD_TTL + 100)
}

// 动画回调（复用 yzs gsap 动画系统）
engine.onDrawAnim = async (player, count) => {
  await animateDraw(player.state.seat, count)
}
engine.onPlayAnim = async (player, card) => {
  await animatePlay(player.state.seat, card)
  // 牌飞到弃牌堆后，显示在牌桌中间
  addTableCard(card)
}
engine.onDiscardAnim = async (player, cards) => {
  await animateDiscard(player.state.seat, cards)
  for (const c of cards) addTableCard(c)
}
engine.onHitAnim = async (player) => {
  await animateHit(player.state.seat)
}

// 绑定 CardPicker（noname: gainPlayerCard / discardPlayerCard）
engine.onPickCard = (player: GamePlayer, _visible: boolean, callback: (card: CardDef | null) => void) => {
  refresh() // 强制刷新确保数据同步
  pickerTitle.value = `选择 ${player.state.name} 的一张牌`
  // 强制重新赋值以触发 Vue 响应式更新（即使引用相同）
  pickerPlayer.value = { ...player.state, handCards: [...player.state.handCards] }
  pickerCallback.value = (opts: PickerOption[]) => {
    callback(opts.length > 0 ? opts[0].card : null)
  }
  pickerVisibleShow.value = true
}

// 绑定区域选择（noname: chooseControl("手牌区", "装备区")）
engine.onChooseZone = (player: GamePlayer, callback: (zone: 'hand' | 'equip') => void) => {
  zoneChoiceVisible.value = true
  zoneChoiceCallback.value = callback
}

// 五谷丰登亮牌选牌（noname: wugu content）
const wuguCards = ref<CardDef[]>([])
const wuguVisible = ref(false)
const wuguCallback = ref<((card: CardDef | null) => void) | null>(null)
const wuguSelectedId = ref('')

engine.onWuguPick = (cards: CardDef[], callback: (card: CardDef | null) => void) => {
  wuguCards.value = cards
  wuguSelectedId.value = ''
  wuguVisible.value = true
  wuguCallback.value = callback
  refresh()
}

function wuguPick(card: CardDef) {
  wuguSelectedId.value = card.id
}

function wuguConfirm() {
  const card = wuguCards.value.find(c => c.id === wuguSelectedId.value) ?? null
  wuguVisible.value = false
  wuguCallback.value?.(card)
}

// ===== 响应式状态（Vue 包装） =====
const tick = ref(0)
function refresh() { tick.value++ }

const gameLog = ref<{ msg: string }[]>([])
const phase = ref('准备中')
const selectedId = ref('')
const selectedDiscardIds = ref<string[]>([])
const shaTarget = ref<number | null>(null)
const isAnimating = ref(false)

// CardPicker 状态
const pickerVisibleShow = ref(false)
const pickerVisible = ref(false)  // true=显示手牌, false=牌背
const pickerTitle = ref('')
const pickerPlayer = ref<PlayerState | null>(null)
const pickerCallback = ref<((selections: PickerOption[]) => void) | null>(null)

// 过河拆桥区域选择
const zoneChoiceVisible = ref(false)
const zoneChoiceCallback = ref<((zone: 'hand' | 'equip') => void) | null>(null)
function chooseZone(zone: 'hand' | 'equip') {
  zoneChoiceVisible.value = false
  zoneChoiceCallback.value?.(zone)
}

// 监听引擎状态变化
engine.onStateChange = () => {
  void tick.value
  refresh()
}

const isMyTurn = computed(() => {
  void tick.value
  return engine.currentTurn === 0
})
const isPlayPhase = computed(() => {
  void tick.value
  return isMyTurn.value && engine._pendingPlayCard !== null
})
const isDiscardPhase = computed(() => {
  void tick.value
  return isMyTurn.value && engine._pendingDiscard !== null
})
const isRespondPhase = computed(() => {
  void tick.value
  return engine._pendingRespond !== null
})
const isFinished = computed(() => {
  void tick.value
  return engine.over
})

const myPlayer = computed(() => {
  void tick.value
  return engine.players[0]
})
const opponentPlayer = computed(() => {
  void tick.value
  return engine.players[1]
})
const myHand = computed(() => {
  void tick.value
  return myPlayer.value?.handCards ?? []
})
const opponentHandCount = computed(() => {
  void tick.value
  return opponentPlayer.value?.handCards.length ?? 0
})

// ===== 交互 =====
function toggleCard(card: CardDef) {
  if (isDiscardPhase.value) {
    const set = new Set(selectedDiscardIds.value)
    const id = String(card.id)
    if (set.has(id)) set.delete(id)
    else set.add(id)
    selectedDiscardIds.value = [...set]
  } else {
    selectedId.value = selectedId.value === String(card.id) ? '' : String(card.id)
  }
}

function doPlay() {
  const cardId = parseInt(selectedId.value)
  if (!cardId) return
  // 桃的目标是自己，杀的目标是对手
  const card = myPlayer.value?.handCards.find(c => Number(c.id) === cardId)
  const isTao = card?.name === 'tao'
  const targetId = isTao
    ? myPlayer.value?.id
    : shaTarget.value !== null
      ? engine.players[shaTarget.value]?.id
      : opponentPlayer.value?.id
  if (!targetId) return
  engine.humanPlayCard(cardId, targetId)
  selectedId.value = ''
  shaTarget.value = null
}

function doEndPlay() {
  engine.humanEndPlay()
  selectedId.value = ''
  shaTarget.value = null
}

function doDiscard() {
  engine.humanDiscardCards(selectedDiscardIds.value.map(Number))
  selectedDiscardIds.value = []
}

function targetSeat(seat: number) {
  if (isPlayPhase.value && engine.players[seat]?.alive && seat !== 0) {
    shaTarget.value = seat
  }
}

// ===== 启动 =====
onMounted(async () => {
  await engine.startGame()
})
</script>

<template>
  <main class="ddz app">
    <header class="ddz__header">
      <button type="button" class="ddz__back" @click="router.push('/lobby')">← 返回</button>
      <div>
        <h1>AI 杀</h1>
        <p class="ddz__subtitle">1v1 对战</p>
      </div>
    </header>

    <section class="ddz__table yzs__table-wrap">
      <!-- 对手 -->
      <div class="yzs__arena">
        <div class="yzs__opponent-row">
          <div class="ddz__seat-stack">
            <div
              class="yzs__hero-card yzs__hero-card--bottom"
              :class="{ 'yzs__hero-card--active': engine.currentTurn === 1, 'yzs__hero-card--dead': !opponentPlayer?.alive, 'yzs__hero-card--targetable': isPlayPhase && opponentPlayer?.alive }"
              :data-seat="1"
              @click="targetSeat(1)"
            >
              <div class="yzs__hero-left">
                <div class="yzs__hero-hp-col">
                  <span v-for="i in (opponentPlayer?.maxHp ?? 4)" :key="i" class="yzs__hp-dot" :class="{ 'yzs__hp-dot--lost': i > (opponentPlayer?.hp ?? 0) }" />
                </div>
                <span v-if="opponentPlayer" class="yzs__hero-hand-tag">{{ opponentHandCount }}</span>
              </div>
              <div class="yzs__hero-right">
                <div class="yzs__hero-name-btn yzs__hero-name-btn--self">
                  <span>{{ opponentPlayer?.name ?? '对手' }}</span>
                </div>
                <div class="yzs__hero-equips">
                  <div class="yzs__equip-line"><span class="yzs__equip-placeholder">武器</span></div>
                  <div class="yzs__equip-line"><span class="yzs__equip-placeholder">防具</span></div>
                  <div class="yzs__equip-line"><span class="yzs__equip-placeholder">+1马</span></div>
                  <div class="yzs__equip-line"><span class="yzs__equip-placeholder">-1马</span></div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 中央 -->
        <div class="yzs__middle">
          <div class="ddz__center uno__center-ring yzs__center-ring">
            <div class="ddz__center-stage uno__center-stage yzs__center-stage">
              <div class="yzs__center-hint-slot">
                <p class="yzs__center-hint" :class="{ 'yzs__center-hint--active': isPlayPhase || isDiscardPhase }">
                  {{ isPlayPhase ? '出牌阶段' : isDiscardPhase ? '弃牌阶段' : isMyTurn ? `${myPlayer?.name} 的回合` : `${opponentPlayer?.name} 的回合` }}
                </p>
              </div>
              <!-- 牌桌中间：显示打出/弃置的牌（yzs: displayedTableCards） -->
              <div v-if="displayedTableCards.length" class="yzs__last-play" style="display:flex;flex-wrap:wrap;justify-content:center;gap:4px;padding:4px;">
                <div v-for="c in displayedTableCards" :key="c.id"
                  class="yzs-card yzs-card--sha"
                  :class="{ 'yzs-card--red': c.suit === 'H' || c.suit === 'D' }"
                  style="width:48px;height:68px;font-size:0.65rem;display:flex;flex-direction:column;align-items:center;justify-content:center;border-radius:4px;"
                >
                  <span style="font-size:0.7rem">{{ suitSymbol(c.suit) }}</span>
                  <span>{{ numberLabel(c.number) }}</span>
                  <span style="font-size:0.6rem;font-weight:700">{{ cardNameCN(c.name) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 自己手牌区 -->
      <div class="ddz__bottom-zone yzs__bottom-zone">
        <div class="ddz__hand yzs__hand-row">
          <div class="hand-cards yzs__hand-cards">
            <div class="hand-cards__row">
              <div v-for="card in myHand" :key="card.id" class="hand-cards__slot">
                <div
                  class="yzs-card yzs-card--sha"
                  :class="{
                    'yzs-card--red': card.suit === '♥' || card.suit === '♦',
                    'yzs-card--selected': selectedId === String(card.id) || selectedDiscardIds.includes(String(card.id)),
                    'yzs-card--disabled': isPlayPhase && !engine.canUseCard(myPlayer, card),
                  }"
                  @click="toggleCard(card)"
                >
                  <span class="yzs-card__corner">
                    <span class="yzs-card__label">{{ numberLabel(card.number) }}</span>
                    <span class="yzs-card__pip">{{ suitSymbol(card.suit) }}</span>
                  </span>
                  <span class="yzs-card__kind">{{ cardNameCN(card.name) }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- 自己头像 -->
          <div class="ddz__hand-side yzs__hand-side">
            <div class="yzs__hero-card-wrapper">
              <div
                class="yzs__hero-card yzs__hero-card--self"
                :class="{ 'yzs__hero-card--active': isMyTurn, 'yzs__hero-card--dead': !myPlayer?.alive }"
              >
                <div class="yzs__hero-left">
                  <div class="yzs__hero-hp-col">
                    <span v-for="i in (myPlayer?.maxHp ?? 4)" :key="i" class="yzs__hp-dot" :class="{ 'yzs__hp-dot--lost': i > (myPlayer?.hp ?? 0) }" />
                  </div>
                  <span class="yzs__hero-hand-tag">{{ myHand.length }}</span>
                </div>
                <div class="yzs__hero-right">
                  <div class="yzs__hero-name-btn yzs__hero-name-btn--self">
                    <span>{{ myPlayer?.name ?? '你' }}</span>
                  </div>
                  <div class="yzs__hero-equips">
                    <div class="yzs__equip-line"><span class="yzs__equip-placeholder">武器</span></div>
                    <div class="yzs__equip-line"><span class="yzs__equip-placeholder">防具</span></div>
                    <div class="yzs__equip-line"><span class="yzs__equip-placeholder">+1马</span></div>
                    <div class="yzs__equip-line"><span class="yzs__equip-placeholder">-1马</span></div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 操作栏 -->
    <!-- 响应 UI（noname: chooseToRespond） -->
    <div v-if="isRespondPhase" class="yzs__action-float">
      <p style="color:#fff;margin-right:12px">
        {{ engine._pendingRespond?.cardName === 'shan' ? `${opponentPlayer?.name} 对你使用了杀，请出闪` :
           engine._pendingRespond?.cardName === 'sha' ? '请出杀响应' : '请出牌响应' }}
      </p>
      <button class="ddz__btn ddz__btn--primary" @click="engine.humanRespondCard()">
        出{{ engine._pendingRespond?.cardName === 'sha' ? '杀' : engine._pendingRespond?.cardName === 'shan' ? '闪' : '牌' }}
      </button>
      <button class="ddz__btn" @click="engine.humanRespondPass()">不出</button>
    </div>
    <div v-if="isPlayPhase" class="yzs__action-float">
      <button class="ddz__btn ddz__btn--primary" :disabled="!selectedId" @click="doPlay">出牌</button>
      <button class="ddz__btn" @click="doEndPlay">结束出牌</button>
    </div>
    <div v-if="isDiscardPhase" class="yzs__action-float">
      <button class="ddz__btn ddz__btn--primary" :disabled="selectedDiscardIds.length < Math.max(0, myHand.length - (myPlayer?.hp ?? 0))" @click="doDiscard">
        确认弃牌 ({{ selectedDiscardIds.length }}/{{ Math.max(0, myHand.length - (myPlayer?.hp ?? 0)) }})
      </button>
    </div>

    <!-- 过河拆桥区域选择（noname: chooseControl） -->
    <div v-if="zoneChoiceVisible" class="yzs__action-float">
      <p style="color:#fff;margin-right:12px">选择弃置区域</p>
      <button class="ddz__btn ddz__btn--primary" @click="chooseZone('hand')">手牌区</button>
      <button class="ddz__btn" @click="chooseZone('equip')">装备区</button>
    </div>

    <!-- 五谷丰登亮牌选牌（noname: wugu content） -->
    <Transition name="yzs-picker-fade">
      <div v-if="wuguVisible" class="yzs-picker" @click.self="() => {}">
        <div class="yzs-picker__card">
          <div class="yzs-picker__header">
            <div class="yzs-picker__title">五谷丰登 · 请选择一张牌</div>
          </div>
          <div class="yzs-picker__section">
            <div class="yzs-picker__section-title">亮出的牌 · {{ wuguCards.length }}</div>
            <div class="yzs-picker__section-cards">
              <div
                v-for="c in wuguCards"
                :key="c.id"
                class="yzs-card-real"
                :class="{ 'yzs-card-real--selected': wuguSelectedId === c.id }"
                @click="wuguPick(c)"
              >
                <span class="yzs-card-suit">{{ suitSymbol(c.suit) }}</span>
                <span class="yzs-card-label">{{ numberLabel(c.number) }}</span>
                <span class="yzs-card-label">{{ cardNameCN(c.name) }}</span>
              </div>
            </div>
          </div>
          <div class="yzs-picker__actions">
            <button class="yzs-picker__btn yzs-picker__btn--primary" :disabled="!wuguSelectedId" @click="wuguConfirm">确定</button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- 游戏结束 -->
    <!-- CardPicker（顺手牵羊/过河拆桥） -->
    <CardPicker
      :visible="pickerVisibleShow"
      :title="pickerTitle"
      :player="pickerPlayer"
      :show-hand="pickerVisible"
      :show-actions="true"
      confirm-text="确定"
      cancel-text="取消"
      @confirm="(opts) => { pickerVisibleShow = false; pickerCallback?.(opts) }"
      @cancel="() => { pickerVisibleShow = false; pickerCallback?.([]) }"
    />

    <YzsGameOver
      v-if="isFinished"
      :is-finished="isFinished"
      :is-win="engine.winner === '你'"
      :winner-name="engine.winner"
      @restart="location.reload()"
    />
  </main>
</template>
