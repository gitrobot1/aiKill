<template>
  <div class="room-page">
    <div class="room-wait">
      <div class="room-header">
        <h2>房间 {{ roomId }}</h2>
        <span class="room-mode">{{ roomStore.roomInfo?.mode }}</span>
      </div>

      <div class="player-grid">
        <div
          v-for="player in players"
          :key="player.id"
          class="player-slot"
          :class="{ 'is-me': player.name === roomStore.playerName, 'is-ai': player.is_ai, 'is-ready': player.ready }"
        >
          <div class="slot-seat">座{{ player.seat + 1 }}</div>
          <div class="slot-name">{{ player.name }}</div>
          <div class="slot-status">
            <span v-if="player.is_ai">AI</span>
            <span v-else-if="player.ready" class="ready-badge">已准备</span>
            <span v-else class="waiting-badge">未准备</span>
          </div>
        </div>

        <!-- 空位 -->
        <div
          v-for="i in emptySlots"
          :key="'empty-' + i"
          class="player-slot empty"
        >
          <div class="slot-seat">{{ (players.length + i) }}</div>
          <div class="slot-name">等待加入...</div>
        </div>
      </div>

      <div class="room-actions">
        <p v-if="error" class="error-msg">{{ error }}</p>
        <div class="btn-group">
          <button
            class="btn btn-ready"
            :class="{ active: roomStore.isReady }"
            @click="ws.toggleReady()"
          >
            {{ roomStore.isReady ? '取消准备' : '准备' }}
          </button>
          <button
            class="btn btn-start"
            :disabled="!roomStore.allReady"
            @click="ws.startGame()"
          >
            开始游戏
          </button>
          <button class="btn btn-leave" @click="leaveRoom">
            离开房间
          </button>
        </div>
        <p v-if="!roomStore.allReady && players.length >= 2" class="hint">
          等待所有玩家准备后即可开始
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useWebSocket } from '../composables/useWebSocket'
import { useRoomStore } from '../stores/roomStore'
import { useGameStore } from '../stores/gameStore'

const props = defineProps<{ roomId: string }>()

const router = useRouter()
const ws = useWebSocket()
const roomStore = useRoomStore()
const gameStore = useGameStore()
const { error, connected, connecting } = storeToRefs(roomStore)

onMounted(() => {
  // 确保 WebSocket 已连接
  if (!connected.value && !connecting.value) {
    ws.connect()
  }
})

const players = computed(() => roomStore.roomInfo?.players || [])
const emptySlots = computed(() => {
  const total = roomStore.roomInfo?.max || 8
  return Math.max(0, total - players.value.length)
})

function leaveRoom() {
  ws.leaveRoom()
  roomStore.reset()
  router.push({ name: 'lobby' })
}

// 监听：游戏开始后跳转到 GamePage
watch(() => gameStore.gameState, (gs) => {
  if (gs) {
    router.push({ name: 'game', params: { roomId: props.roomId } })
  }
})
</script>

<style scoped>
.room-page {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
}
.room-wait { max-width: 640px; width: 90%; }
.room-header { text-align: center; margin-bottom: 1.5rem; }
.room-header h2 { font-size: 1.8rem; color: var(--accent-gold); letter-spacing: 4px; }
.room-mode {
  display: inline-block;
  margin-top: 0.5rem;
  padding: 0.3rem 1rem;
  background: rgba(192,57,43,0.08);
  border: 1px solid rgba(192,57,43,0.2);
  border-radius: 16px;
  color: var(--accent-red);
  font-size: 0.85rem;
}
.player-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 0.75rem; margin-bottom: 1.5rem; }
.player-slot {
  background: var(--bg-card);
  border-radius: 12px;
  padding: 1rem 0.75rem;
  text-align: center;
  border: 2px solid var(--border-color);
  transition: all 0.3s;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
}
.player-slot.is-me { border-color: var(--accent-gold); }
.player-slot.is-ai { opacity: 0.7; }
.player-slot.is-ready { border-color: var(--accent-green); }
.player-slot.empty { opacity: 0.3; border-style: dashed; }
.slot-seat { font-size: 0.75rem; color: var(--text-secondary); margin-bottom: 0.25rem; }
.slot-name { font-weight: bold; color: var(--text-primary); margin-bottom: 0.5rem; font-size: 0.95rem; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.slot-status { font-size: 0.75rem; }
.ready-badge { color: var(--accent-green); }
.waiting-badge { color: var(--accent-red); }
.room-actions { text-align: center; }
.btn-group { display: flex; gap: 0.75rem; justify-content: center; flex-wrap: wrap; }
.btn { padding: 0.75rem 1.5rem; border: none; border-radius: 8px; font-size: 1rem; font-weight: bold; cursor: pointer; transition: all 0.3s; }
.btn-ready { background: var(--border-color); color: var(--text-primary); }
.btn-ready.active { background: var(--accent-green); color: white; }
.btn-start { background: linear-gradient(135deg, #c0392b, #a93226); color: white; }
.btn-start:disabled { opacity: 0.5; cursor: not-allowed; }
.btn-leave { background: #999; color: white; }
.hint { margin-top: 1rem; color: var(--text-secondary); font-size: 0.85rem; }
.error-msg { color: var(--accent-red); margin-bottom: 0.75rem; }
</style>
