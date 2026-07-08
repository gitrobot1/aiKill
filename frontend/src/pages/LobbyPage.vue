<template>
  <div class="lobby-page">
    <div class="lobby">
      <div class="lobby-header">
        <h1 class="lobby-title">AI 杀</h1>
        <p class="lobby-subtitle">三国杀 · {{ modeLabel(selectedMode) }}</p>
        <p class="lobby-player">{{ playerName }}</p>
      </div>

      <div class="lobby-actions">
        <!-- 模式选择 -->
        <div class="mode-select">
          <span class="mode-label">模式：</span>
          <label v-for="m in modes" :key="m.value" class="mode-option" :class="{active: selectedMode === m.value}">
            <input type="radio" v-model="selectedMode" :value="m.value" />{{ m.label }}
          </label>
        </div>

        <!-- 单机/联机 -->
        <div class="play-select">
          <button class="btn btn-primary" @click="startSingle" :disabled="connecting">
            单机模式
          </button>
          <button class="btn btn-online" @click="startOnline" :disabled="connecting">
            联机模式
          </button>
        </div>

        <p v-if="connecting" class="status-msg">连接中...</p>
        <p v-if="error" class="error-msg">{{ error }}</p>

        <!-- 联机房间信息 -->
        <div v-if="roomId" class="room-info-box">
          <p class="room-info-title">房间号</p>
          <p class="room-info-code">{{ roomId }}</p>
          <p class="room-info-hint">等待其他玩家加入...</p>
        </div>

        <div v-if="!connected && !connecting" class="status-disconnected">
          <button class="btn btn-sm" @click="reconnect">重新连接</button>
        </div>
      </div>

      <!-- 房间列表 -->
      <div class="room-list" v-if="roomList.length > 0">
        <h3>可加入的房间</h3>
        <div class="room-item" v-for="room in roomList" :key="room.room_id"
          @click="joinSpecificRoom(room.room_id)">
          <span class="room-id">{{ room.room_id }}</span>
          <span class="room-players">{{ room.player_count }}/{{ room.max_players }}人</span>
          <span class="room-status" :class="room.status">{{ statusText(room.status) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useWebSocket } from '../composables/useWebSocket'
import { useRoomStore } from '../stores/roomStore'
import { useGameStore } from '../stores/gameStore'

const router = useRouter()
const ws = useWebSocket()
const roomStore = useRoomStore()
const gameStore = useGameStore()

const playerName = ref('')
const selectedMode = ref('identity8')
const modes = [
  { value: 'identity8', label: '8人身份' },
  { value: 'identity5', label: '5人身份' },
  { value: '2v2', label: '2v2' },
  { value: '1v1', label: '1v1' },
]
const { connected, connecting, error, roomList, roomId } = storeToRefs(roomStore)

// 从 localStorage 读取昵称
onMounted(() => {
  try {
    const data = JSON.parse(localStorage.getItem('aikill_user') || '{}')
    playerName.value = data.name || '玩家'
  } catch { playerName.value = '玩家' }

  // 确保 WebSocket 已连接
  if (!connected.value && !connecting.value) {
    ws.connect()
  }

  // 加载房间列表
  fetchRoomList()
})

async function fetchRoomList() {
  try {
    const resp = await fetch(`http://${window.location.hostname}:8091/api/rooms`)
    const data = await resp.json()
    roomList.value = data.rooms || []
  } catch { /* ignore */ }
}

function startSingle() {
  roomStore.playerName = playerName.value
  ws.createRoom(playerName.value, selectedMode.value, true)
}

function startOnline() {
  roomStore.playerName = playerName.value
  ws.createRoom(playerName.value, selectedMode.value, false)
}

function joinSpecificRoom(rid: string) {
  roomStore.playerName = playerName.value
  ws.joinRoom(rid, playerName.value)
}

function reconnect() {
  ws.connect()
}

// 监听：进入房间后跳转到 RoomPage
watch(roomId, (id) => {
  if (id) {
    router.push({ name: 'room', params: { roomId: id } })
  }
})

// 监听：游戏开始后跳转到 GamePage
watch(() => gameStore.gameState, (gs) => {
  if (gs && roomId.value) {
    router.push({ name: 'game', params: { roomId: roomId.value } })
  }
})

function modeLabel(m: string) {
  return modes.find(x => x.value === m)?.label || '八人身份局'
}

function statusText(status: string) {
  const map: Record<string, string> = { waiting: '等待中', playing: '游戏中', finished: '已结束' }
  return map[status] || status
}
</script>

<style scoped>
.lobby-page {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
}
.lobby {
  text-align: center;
  max-width: 480px;
  width: 90%;
}
.lobby-header { margin-bottom: 2rem; }
.lobby-title {
  font-size: 3rem;
  font-weight: bold;
  background: linear-gradient(135deg, #c8963e, #c0392b);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  letter-spacing: 8px;
  margin-bottom: 0.3rem;
}
.lobby-subtitle { color: #7a6b58; font-size: 0.95rem; letter-spacing: 4px; }
.lobby-player { color: #c8963e; font-size: 0.85rem; margin-top: 0.5rem; }
.lobby-actions { display: flex; flex-direction: column; gap: 1rem; }
.mode-select { display: flex; align-items: center; gap: 0.5rem; justify-content: center; flex-wrap: wrap; }
.mode-label { color: #7a6b58; font-size: 0.85rem; }
.mode-option { padding: 0.3rem 0.7rem; border-radius: 6px; background: #ede4d3; color: #7a6b58; font-size: 0.8rem; cursor: pointer; transition: all 0.2s; }
.mode-option input { display: none; }
.mode-option.active { background: #fdf2e9; border: 1px solid #c0392b55; color: #c0392b; }
.play-select { display: flex; gap: 0.75rem; justify-content: center; }
.btn { padding: 0.85rem 1.5rem; border: none; border-radius: 10px; font-size: 1.05rem; font-weight: bold; cursor: pointer; transition: all 0.3s; flex: 1; }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.btn-primary { background: linear-gradient(135deg, #c0392b, #a93226); color: white; }
.btn-primary:hover:not(:disabled) { background: linear-gradient(135deg, #e74c3c, #c0392b); }
.btn-online { background: linear-gradient(135deg, #1e8449, #145a32); color: white; }
.btn-online:hover:not(:disabled) { background: linear-gradient(135deg, #27ae60, #1e8449); }
.btn-sm { background: #d4c5a9; color: #3d3226; padding: 0.5rem 1rem; font-size: 0.85rem; border-radius: 8px; border: none; cursor: pointer; }
.btn-sm:hover { background: #c8b896; }
.status-msg { color: #c8963e; font-size: 0.85rem; }
.error-msg { color: #c0392b; font-size: 0.85rem; margin: 0; }
.status-disconnected { margin-top: 0.5rem; }
.room-info-box { background: #fff; border: 1px solid #d4c5a9; border-radius: 10px; padding: 1rem; margin-top: 0.5rem; }
.room-info-title { color: #7a6b58; font-size: 0.8rem; margin-bottom: 0.3rem; }
.room-info-code { font-family: monospace; font-size: 2rem; color: #c8963e; letter-spacing: 6px; margin: 0.3rem 0; }
.room-info-hint { color: #999; font-size: 0.8rem; }
.room-list { margin-top: 1.5rem; text-align: left; }
.room-list h3 { color: #7a6b58; font-size: 0.9rem; margin-bottom: 0.75rem; text-align: center; }
.room-item { display: flex; justify-content: space-between; align-items: center; padding: 0.75rem 1rem; background: #fff; border: 1px solid #d4c5a9; border-radius: 8px; margin-bottom: 0.5rem; cursor: pointer; transition: background 0.3s; }
.room-item:hover { background: #fdf2e9; }
.room-id { font-family: monospace; font-size: 1.2rem; color: #c8963e; letter-spacing: 3px; }
.room-players { color: #7a6b58; font-size: 0.9rem; }
.room-status { font-size: 0.8rem; padding: 0.2rem 0.6rem; border-radius: 12px; }
.room-status.waiting { background: #1e8449; color: white; }
.room-status.playing { background: #c0392b; color: white; }
.room-status.finished { background: #999; color: white; }
</style>
