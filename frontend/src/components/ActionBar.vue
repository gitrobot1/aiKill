<template>
  <div v-if="visible" class="action-bar">
    <!-- 出牌阶段 -->
    <template v-if="isPlay">
      <button class="btn-play" :disabled="!canPlay" @click="$emit('play')">出牌</button>
      <button class="btn-end" @click="$emit('end')">结束出牌</button>
    </template>
    <!-- 弃牌阶段 -->
    <template v-else-if="isDiscard">
      <span class="hint">{{ gameStore.gameState?.prompt?.message }}</span>
      <button class="btn-discard" @click="$emit('discard')">确认弃牌</button>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../stores/gameStore'

defineEmits<{ play: []; end: []; discard: [] }>()

const gameStore = useGameStore()

const isPlay = computed(() => gameStore.isMyTurn && gameStore.isPlayPhase)
const isDiscard = computed(() => gameStore.isMyTurn && gameStore.isDiscardPhase)
const visible = computed(() => isPlay.value || isDiscard.value)

const canPlay = computed(() => {
  // 最基本的检查：必须选了牌
  if (gameStore.selectedCards.length === 0) return false
  // 如果选了需要目标的牌但没选目标 → 不能出
  const cardId = gameStore.selectedCards[0]
  const card = gameStore.myHand.find(c => c.id === cardId)
  if (!card) return false
  // 装备、桃、酒、延时锦囊、群体锦囊不需要目标
  const noTarget = /^(诸葛连弩|青釭剑|丈八蛇矛|贯石斧|青龙偃月刀|雌雄双股剑|寒冰剑|方天画戟|麒麟弓|八卦阵|仁王盾|的卢|绝影|爪黄飞电|骅骝|大宛|紫骍|赤兔|桃|酒|闪电|乐不思蜀|兵粮寸断|无中生有|桃园结义|南蛮入侵|万箭齐发|五谷丰登)$/
  if (!noTarget.test(card.name) && !gameStore.selectedTarget) return false
  return true
})
</script>

<style scoped>
.action-bar { position:absolute; left:50%; bottom:20px; transform:translateX(-50%); z-index:20; display:flex; align-items:center; gap:8px; padding:6px 14px; background:rgba(255,255,255,0.95); border-radius:10px; box-shadow:0 2px 16px rgba(0,0,0,0.1); border:1px solid rgba(0,0,0,0.08); }
.btn-play { padding:6px 16px; border:none; border-radius:6px; font-size:0.85rem; font-weight:600; cursor:pointer; background:#dc2626; color:#fff; }
.btn-play:disabled { opacity:0.45; cursor:not-allowed; }
.btn-play:hover:not(:disabled) { background:#ef4444; }
.btn-end { padding:6px 16px; border:none; border-radius:6px; font-size:0.85rem; font-weight:600; cursor:pointer; background:#16a34a; color:#fff; }
.btn-end:hover { background:#22c55e; }
.btn-discard { padding:6px 16px; border:none; border-radius:6px; font-size:0.85rem; font-weight:600; cursor:pointer; background:#d97706; color:#fff; }
.hint { color:#d97706; font-size:0.78rem; font-weight:600; }
</style>
