import { useRoomStore } from '../stores/roomStore'
import { useGameStore } from '../stores/gameStore'
import type { ServerMsg } from '../types/protocol'

// WebSocket URL
const WS_URL = `ws://${window.location.hostname}:8091/ws`

// ============================================================
// 模块级单例：整个应用只维护一条 WebSocket 连接
// ============================================================
let ws: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let reconnectAttempts = 0
const maxReconnectAttempts = 10

function ensureStores() {
  return {
    roomStore: useRoomStore(),
    gameStore: useGameStore(),
  }
}

function connect() {
  if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
    return
  }

  const { roomStore } = ensureStores()
  roomStore.setConnecting(true)
  ws = new WebSocket(WS_URL)

  ws.onopen = () => {
    const { roomStore } = ensureStores()
    console.debug('[WS]', { event: 'connected', attempts: reconnectAttempts })
    roomStore.setConnected(true)
    roomStore.setConnecting(false)
    reconnectAttempts = 0
  }

  ws.onmessage = (event) => {
    try {
      const msg: ServerMsg = JSON.parse(event.data)
      handleMessage(msg)
    } catch (err) {
      console.error('[WS]', { event: 'parse_error', error: err })
    }
  }

  ws.onclose = () => {
    const { roomStore } = ensureStores()
    console.debug('[WS]', { event: 'disconnected' })
    roomStore.setConnected(false)
    ws = null
    // 自动重连
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (reconnectAttempts < maxReconnectAttempts) {
      const delay = Math.min(1000 * Math.pow(2, reconnectAttempts), 30000)
      reconnectTimer = setTimeout(() => {
        reconnectAttempts++
        connect()
      }, delay)
    }
  }

  ws.onerror = (err) => {
    console.error('[WS]', { event: 'error', error: err })
  }
}

function handleMessage(msg: ServerMsg) {
  console.debug('[WS]', { event: 'message', type: msg.type })
  const { roomStore, gameStore } = ensureStores()

  switch (msg.type) {
    case 'state_sync':
      gameStore.updateState(msg.data)
      break
    case 'room_update':
      roomStore.updateRoom(msg.data)
      break
    case 'event':
      handleEvent(msg.data)
      break
    case 'prompt':
      // prompt 包含在 state_sync 中
      if (msg.data) {
        gameStore.updateState({
          ...gameStore.gameState!,
          prompt: msg.data,
        })
      }
      break
    case 'error':
      roomStore.setError(msg.data?.message || '未知错误')
      break
    case 'game_over':
      console.debug('[WS]', { event: 'game_over', data: msg.data })
      break
    case 'chat_message':
      // chat messages are appended to game log via state_sync
      break
  }
}

function handleEvent(data: any) {
  console.debug('[WS]', { event: 'game_event', data })
}

function send(type: string, data?: any, roomId?: string) {
  const { roomStore } = ensureStores()
  if (!ws || ws.readyState !== WebSocket.OPEN) {
    roomStore.setError('未连接到服务器')
    return
  }
  const msg: any = { type, room_id: roomId || roomStore.roomId }
  if (data !== undefined && data !== null) msg.data = data
  ws.send(JSON.stringify(msg))
}

function disconnect() {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  if (ws) {
    ws.close()
    ws = null
  }
  const { roomStore } = ensureStores()
  roomStore.setConnected(false)
  reconnectAttempts = 0
}

// 便捷方法
function createRoom(name: string, mode: string, fillWithAI: boolean) {
  send('create_room', { player_name: name, mode, fill_with_ai: fillWithAI })
}

function joinRoom(roomId: string, name: string) {
  send('join_room', { room_id: roomId, name })
}

function leaveRoom() {
  send('leave_room')
}

function toggleReady() {
  send('ready')
}

function startGame() {
  send('start_game')
}

function playCard(cardIds: number[], targetIds: number[]) {
  send('play_card', { card_ids: cardIds, targets: targetIds })
}

function cancelAction() {
  send('cancel')
}

function selectCards(cardIds: number[]) {
  send('select_cards', { card_ids: cardIds })
}

function selectTarget(targetId: number) {
  send('select_target', { target_id: targetId })
}

function sendChat(text: string) {
  send('chat', { text })
}

export function useWebSocket() {
  return {
    connect,
    disconnect,
    send,
    createRoom,
    joinRoom,
    leaveRoom,
    toggleReady,
    startGame,
    playCard,
    cancelAction,
    selectCards,
    selectTarget,
    sendChat,
  }
}
