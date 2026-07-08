import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { RoomInfo, RoomPlayer } from '../types/game'

export const useRoomStore = defineStore('room', () => {
  // 连接状态
  const connected = ref(false)
  const connecting = ref(false)

  // 房间状态
  const roomId = ref('')
  const roomInfo = ref<RoomInfo | null>(null)
  const playerName = ref('')

  // 房间列表
  const roomList = ref<{ room_id: string; player_count: number; max_players: number; status: string }[]>([])

  // 错误信息
  const error = ref('')

  // 计算属性
  const inRoom = computed(() => roomId.value !== '')
  const isReady = computed(() => {
    if (!roomInfo.value) return false
    const me = roomInfo.value.players.find(p => p.name === playerName.value)
    return me?.ready ?? false
  })
  const allReady = computed(() => {
    if (!roomInfo.value) return false
    const humans = roomInfo.value.players.filter(p => !p.is_ai)
    return humans.length >= 2 && humans.every(p => p.ready)
  })

  // 更新房间信息
  function updateRoom(data: any) {
    roomId.value = data.room_id || roomId.value
    roomInfo.value = {
      room_id: data.room_id,
      players: data.players || [],
      max: data.max || 8,
      started: data.started || false,
      mode: data.mode || '八人身份局',
    }
  }

  // 设置连接状态
  function setConnected(val: boolean) {
    connected.value = val
  }

  function setConnecting(val: boolean) {
    connecting.value = val
  }

  function setError(msg: string) {
    error.value = msg
    setTimeout(() => { error.value = '' }, 5000)
  }

  function reset() {
    roomId.value = ''
    roomInfo.value = null
    error.value = ''
  }

  return {
    connected, connecting, roomId, roomInfo, playerName, roomList, error,
    inRoom, isReady, allReady,
    updateRoom, setConnected, setConnecting, setError, reset,
  }
})
