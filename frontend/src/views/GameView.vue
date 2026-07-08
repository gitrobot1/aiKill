<script setup lang="ts">
import { computed, ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import YzsActionBar from '../components/yuzhousha/YzsActionBar.vue'
import YzsHandZone from '../components/yuzhousha/YzsHandZone.vue'
import YzsGameLog from '../components/yuzhousha/YzsGameLog.vue'
import YzsGameOver from '../components/yuzhousha/YzsGameOver.vue'
import YzsLayout1v1 from '../components/yuzhousha/YzsLayout1v1.vue'
import { GameEngine, type CardDef } from '../game/engine'
import type { GamePlayer } from '../game/player'
import { provideYzsGameSimple, type YzsGameCtx } from '../composables/yuzhousha/useYzsGameSimple'

const router = useRouter()

// ===== 创建引擎 =====
const engine = new GameEngine(['你', '对手'])

// ===== 响应式状态（Vue 包装） =====
const tick = ref(0)
function refresh() { tick.value++ }

const gameLog = ref<{ msg: string }[]>([])
const phase = ref('准备中')
const selectedId = ref('')
const selectedDiscardIds = ref<string[]>([])
const shaTarget = ref<number | null>(null)
const isAnimating = ref(false)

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
const isFinished = computed(() => {
  void tick.value
  return engine.over
})

const myPlayer = computed(() => engine.players[0])
const opponentPlayer = computed(() => engine.players[1])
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
  const targetId = shaTarget.value !== null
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
                    <span class="yzs-card__label">{{ card.number }}</span>
                    <span class="yzs-card__pip">{{ card.suit }}</span>
                  </span>
                  <span class="yzs-card__kind">{{ card.name }}</span>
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
    <div v-if="isPlayPhase" class="yzs__action-float">
      <button class="ddz__btn ddz__btn--primary" :disabled="!selectedId" @click="doPlay">出牌</button>
      <button class="ddz__btn" @click="doEndPlay">结束出牌</button>
    </div>
    <div v-if="isDiscardPhase" class="yzs__action-float">
      <button class="ddz__btn ddz__btn--primary" :disabled="selectedDiscardIds.length < Math.max(0, myHand.length - (myPlayer?.hp ?? 0))" @click="doDiscard">
        确认弃牌 ({{ selectedDiscardIds.length }}/{{ Math.max(0, myHand.length - (myPlayer?.hp ?? 0)) }})
      </button>
    </div>

    <!-- 游戏结束 -->
    <YzsGameOver
      v-if="isFinished"
      :is-finished="isFinished"
      :is-win="engine.winner === '你'"
      :winner-name="engine.winner"
      @restart="location.reload()"
    />
  </main>
</template>
