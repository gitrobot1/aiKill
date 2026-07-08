<template>
  <div class="phase-banner" v-if="gs">
    <div class="phase-round">第 {{ gs.round_number }} 轮</div>
    <div class="phase-turn" v-if="currentPlayer">
      当前: {{ currentPlayer.name }}
    </div>
    <div class="phase-name">{{ gs.phase }}</div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../stores/gameStore'

const gameStore = useGameStore()
const gs = computed(() => gameStore.gameState)

const currentPlayer = computed(() => {
  if (!gs.value) return null
  return gs.value.players.find(p => p.seat === gs.value!.turn_seat)
})
</script>

<style scoped>
.phase-banner {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 1.5rem;
  padding: 0.5rem;
  background: linear-gradient(90deg, transparent, rgba(120,100,70,0.08), transparent);
  border-bottom: 1px solid var(--border-color);
  margin-bottom: 0.5rem;
}

.phase-round {
  color: var(--text-secondary);
  font-size: 0.85rem;
}

.phase-turn {
  color: var(--accent-gold);
  font-size: 0.9rem;
  font-weight: bold;
}

.phase-name {
  color: var(--accent-red);
  font-size: 0.9rem;
  font-weight: bold;
  padding: 0.15rem 0.75rem;
  background: rgba(192,57,43,0.08);
  border: 1px solid rgba(192,57,43,0.2);
  border-radius: 12px;
}
</style>
