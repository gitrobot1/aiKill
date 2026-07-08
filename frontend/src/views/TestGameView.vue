<template>
  <main class="test-game">
    <header class="test-header">
      <button class="test-back" @click="$router.push('/lobby')">← 返回</button>
      <div><h1>AI 杀</h1><p class="test-subtitle">测试模式 — 1v1</p></div>
      <span />
    </header>

    <div class="test-table">
      <!-- 对手 -->
      <div class="test-opponent" v-if="opponent">
        <div class="test-card" :class="{ 'is-dead': !opponent.alive }">
          <div class="test-card__name">{{ opponent.name }}</div>
          <div class="test-card__hp">
            <span v-for="i in opponent.maxHp" :key="i" class="hp-dot" :class="{ lost: i > opponent.hp }" />
          </div>
          <div class="test-card__hand">手牌: {{ opponent.handCards.length }}</div>
        </div>
      </div>

      <!-- 中央区 -->
      <div class="test-center">
        <div class="test-deck">
          <span>牌堆: {{ engine.state.drawPile.length }}</span>
          <span>弃牌: {{ engine.state.discardPile.length }}</span>
        </div>
        <div class="test-phase">{{ engine.state.phase }}</div>
        <div class="test-log">
          <div v-for="(msg, i) in recentLogs" :key="i" class="test-log__entry">{{ msg }}</div>
        </div>
      </div>

      <!-- 自己 -->
      <div class="test-self" v-if="me">
        <div class="test-card" :class="{ 'is-current': engine.state.currentTurn === me.seat }">
          <div class="test-card__name">{{ me.name }}</div>
          <div class="test-card__hp">
            <span v-for="i in me.maxHp" :key="i" class="hp-dot" :class="{ lost: i > me.hp }" />
          </div>
        </div>

        <!-- 手牌 -->
        <div class="test-hand">
          <div
            v-for="card in me.handCards"
            :key="card.id"
            class="test-hand-card"
            :class="{
              'card--selected': selectedIds.has(card.id),
              'card--unusable': !isCardUsable(card),
              'card--red': card.suit === '♥' || card.suit === '♦',
            }"
            @click="toggleCard(card)"
          >
            <span class="card-suit">{{ card.suit }}</span>
            <span class="card-name">{{ card.name }}</span>
            <span class="card-num">{{ card.number }}</span>
          </div>
        </div>

        <!-- 出牌阶段操作栏 -->
        <div class="test-actions" v-if="prompt?.type === 'play_card'">
          <p class="test-prompt">{{ prompt.message }}</p>
          <button :disabled="!canPlay" @click="doPlay">出牌</button>
          <button @click="doEndPlay">结束出牌</button>
          <button v-if="selectedIds.size" @click="clearSelection">取消</button>
        </div>

        <!-- 弃牌阶段操作栏 -->
        <div class="test-actions" v-if="prompt?.type === 'discard'">
          <p class="test-prompt">{{ prompt.message }}</p>
          <button :disabled="selectedIds.size < prompt.minCount" @click="doDiscard">
            确认弃牌 ({{ selectedIds.size }}/{{ prompt.minCount }})
          </button>
        </div>

        <!-- 等待中（不是自己的回合） -->
        <div v-if="!isMyTurn && !engine.state.over" class="test-waiting">
          {{ engine.currentPlayer().name }} 的回合 ({{ engine.state.phase }})
        </div>

        <div v-if="engine.state.over" class="test-over">
          游戏结束
          <button @click="restart">再来一局</button>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { GameEngine, type CardDef, type GamePrompt } from '../game/engine'

const engine = ref(new GameEngine(['你', '对手']))
const tick = ref(0)
function refresh() { tick.value++ }

const me = computed(() => engine.value.state.players[0])
const opponent = computed(() => engine.value.state.players[1])
const isMyTurn = computed(() => engine.value.state.currentTurn === 0)
const prompt = computed(() => engine.value.state.prompt)
const selectedIds = ref(new Set<number>())
const recentLogs = computed(() => engine.value.state.gameLog.slice(-10))

function isCardUsable(card: CardDef): boolean {
  if (prompt.value?.type === 'discard') return true
  if (prompt.value?.type === 'play_card') {
    return engine.value.canUseCard(me.value, card)
  }
  return false
}

const canPlay = computed(() => {
  if (prompt.value?.type !== 'play_card') return false
  if (selectedIds.value.size === 0) return false
  const card = me.value.handCards.find(c => c.id === [...selectedIds.value][0])
  if (!card) return false
  if (!engine.value.canUseCard(me.value, card)) return false
  // 杀需要目标
  if (card.name === '杀' && opponent.value.alive) return true
  // 桃/闪不需要目标
  if (card.name === '桃' || card.name === '闪') return true
  return true
})

function toggleCard(card: CardDef) {
  if (!isMyTurn.value) return
  if (!isCardUsable(card)) return

  const s = new Set(selectedIds.value)
  if (prompt.value?.type === 'discard') {
    // 弃牌多选
    if (s.has(card.id)) s.delete(card.id)
    else if (s.size < prompt.value.maxCount) s.add(card.id)
  } else {
    // 出牌单选
    if (s.has(card.id)) s.clear()
    else { s.clear(); s.add(card.id) }
  }
  selectedIds.value = s
  refresh()
}

function clearSelection() { selectedIds.value = new Set(); refresh() }

function doPlay() {
  const cardId = [...selectedIds.value][0]
  if (!cardId) return
  const targetId = opponent.value.alive ? opponent.value.id : 0
  const err = engine.value.useCard(me.value, cardId, targetId)
  if (err) return
  clearSelection()
  refresh()
}

function doEndPlay() {
  engine.value.endPlayPhase()
  refresh()
  runOpponentTurn()
}

function doDiscard() {
  const cardIds = [...selectedIds.value]
  const err = engine.value.discardCards(me.value, cardIds)
  if (err) return
  clearSelection()
  refresh()
  runOpponentTurn()
}

// 对手自动回合
function runOpponentTurn() {
  setTimeout(() => {
    while (!engine.value.state.over && engine.value.state.currentTurn !== 0) {
      const opp = opponent.value
      if (!opp.alive) break
      const prompt = engine.value.state.prompt
      if (!prompt) break

      if (prompt.type === 'play_card') {
        // 对手出牌：优先杀
        const sha = opp.handCards.find(c => c.name === '杀' && engine.value.canUseCard(opp, c))
        if (sha) {
          engine.value.useCard(opp, sha.id, me.value.id)
        } else {
          // 没杀就结束出牌
          engine.value.endPlayPhase()
        }
      } else if (prompt.type === 'discard') {
        const sorted = [...opp.handCards].sort((a, b) => a.number - b.number)
        const ids = sorted.slice(0, prompt.minCount).map(c => c.id)
        engine.value.discardCards(opp, ids)
      }
    }
    refresh()
  }, 500)
}

function restart() {
  engine.value = new GameEngine(['你', '对手'])
  selectedIds.value = new Set()
  init()
}

function init() {
  engine.value.startGame()
  if (!isMyTurn.value) runOpponentTurn()
}

init()
</script>

<style scoped>
.test-game { min-height: 100vh; background: #f5f0e8; display: flex; flex-direction: column; }
.test-header { display: flex; justify-content: space-between; align-items: center; padding: 12px 24px; background: #fff; border-bottom: 1px solid #e0e0e0; }
.test-header h1 { font-size: 1.4rem; color: #1a1a1a; margin: 0; }
.test-subtitle { font-size: 0.85rem; color: #666; margin: 2px 0 0; }
.test-back { padding: 6px 14px; border-radius: 8px; border: 1px solid #e0e0e0; background: #fff; cursor: pointer; font-size: 0.85rem; }
.test-table { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 20px; padding: 24px; }
.test-opponent, .test-self { display: flex; flex-direction: column; align-items: center; gap: 10px; }

.test-card { background: #fff; border: 2px solid #e0e0e0; border-radius: 12px; padding: 12px 20px; text-align: center; min-width: 140px; transition: all 0.2s; }
.test-card.is-current { border-color: #f59e0b; box-shadow: 0 0 8px rgba(245,158,11,0.2); }
.test-card.is-dead { opacity: 0.5; }
.test-card__name { font-weight: 700; color: #1a1a1a; }
.test-card__hp { display: flex; gap: 3px; justify-content: center; margin-top: 4px; }
.test-card__hand { font-size: 0.75rem; color: #888; margin-top: 2px; }
.hp-dot { width: 12px; height: 12px; border-radius: 50%; background: #dc2626; }
.hp-dot.lost { background: #d1d5db; }

.test-center { display: flex; flex-direction: column; align-items: center; gap: 8px; }
.test-deck { display: flex; gap: 24px; font-size: 0.8rem; color: #666; }
.test-phase { font-size: 0.85rem; font-weight: 600; color: #c8963e; padding: 4px 12px; background: #fff; border-radius: 6px; border: 1px solid #e0e0e0; }
.test-log { max-width: 300px; max-height: 120px; overflow-y: auto; font-size: 0.72rem; color: #666; text-align: center; }
.test-log__entry { padding: 2px 0; border-bottom: 1px solid #f0f0f0; }

.test-hand { display: flex; gap: 6px; flex-wrap: wrap; justify-content: center; }
.test-hand-card {
  width: 60px; height: 84px; background: #fff; border: 1.5px solid #e0e0e0; border-radius: 8px;
  display: flex; flex-direction: column; align-items: center; justify-content: center;
  cursor: pointer; transition: all 0.15s; box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.test-hand-card:hover { transform: translateY(-4px); box-shadow: 0 4px 12px rgba(0,0,0,0.12); }
.test-hand-card.card--selected { border-color: #2563eb; transform: translateY(-8px); box-shadow: 0 0 0 2px rgba(37,99,235,0.3); }
.test-hand-card.card--unusable { opacity: 0.4; cursor: not-allowed; }
.test-hand-card.card--red { color: #dc2626; }
.card-suit { font-size: 0.7rem; }
.card-name { font-size: 0.8rem; font-weight: 700; color: #1a1a1a; }
.card-num { font-size: 0.65rem; color: #888; }

.test-actions { display: flex; flex-direction: column; align-items: center; gap: 8px; }
.test-prompt { font-size: 0.82rem; color: #d97706; font-weight: 600; margin: 0; }
.test-actions > div { display: flex; gap: 8px; }
.test-actions button {
  padding: 8px 18px; border: none; border-radius: 8px; font-size: 0.85rem; font-weight: 600; cursor: pointer;
}
.test-actions button:first-of-type { background: #dc2626; color: #fff; }
.test-actions button:first-of-type:disabled { opacity: 0.4; cursor: not-allowed; }
.test-actions button:nth-of-type(2) { background: #16a34a; color: #fff; }
.test-actions button:last-of-type { background: #e5e7eb; color: #374151; }

.test-waiting { font-size: 0.85rem; color: #888; text-align: center; padding: 8px; }
.test-over { font-size: 1.2rem; font-weight: 700; color: #dc2626; text-align: center; }
.test-over button { display: block; margin: 8px auto; padding: 8px 20px; border: none; border-radius: 8px; background: #2563eb; color: #fff; cursor: pointer; }
</style>
