<template>
  <div class="game-page">
    <GameTable />
  </div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useRouter } from 'vue-router'
import { useGameStore } from '../stores/gameStore'
import { useRoomStore } from '../stores/roomStore'
import GameTable from '../components/GameTable.vue'

const router = useRouter()
const gameStore = useGameStore()
const roomStore = useRoomStore()

// 游戏结束时跳回大厅
watch(() => gameStore.gameState, (gs) => {
  if (!gs) {
    roomStore.reset()
    router.push({ name: 'lobby' })
  }
})
</script>

<style scoped>
.game-page {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
