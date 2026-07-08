import { onUnmounted, watch, type Ref } from 'vue'
import { loadSession } from '../api/auth'
import { getAppConfig } from '../config/loadConfig'
import type { YuzhoushaRoom, YuzhoushaState } from '../types/yuzhousha'

type SocketStatus = 'idle' | 'connecting' | 'open' | 'closed'

function buildWsUrl(path: string) {
  const { wsBaseUrl } = getAppConfig()
  const token = loadSession()?.token
  if (!token) {
    throw new Error('未登录')
  }
  const base = wsBaseUrl.replace(/\/$/, '')
  const url = new URL(`${base}${path}`)
  url.searchParams.set('token', token)
  return url.toString()
}

function shouldApplyGameState(current: YuzhoushaState | null, next: YuzhoushaState) {
  if (!current) return true
  // 逐项检查并记录跳过原因，方便调试
  const checks: [string, boolean][] = [
    ['id', current.id !== next.id],
    ['phase', current.phase !== next.phase],
    ['events', (next.events?.length ?? 0) > 0],
    ['current_turn', current.current_turn !== next.current_turn],
    ['turn_step', current.turn_step !== next.turn_step],
    ['turn_deadline_unix', current.turn_deadline_unix !== next.turn_deadline_unix],
    ['message', current.message !== next.message],
    ['activatable_skills', JSON.stringify(current.activatable_skills) !== JSON.stringify(next.activatable_skills)],
    ['view_as_skills', JSON.stringify(current.view_as_skills) !== JSON.stringify(next.view_as_skills)],
    ['pending', JSON.stringify(current.pending) !== JSON.stringify(next.pending)],
  ]
  for (const [key, changed] of checks) {
    if (changed) return true
  }
  console.debug('[WS] 状态去重：跳过无变化的状态更新',
    { turn_step: current.turn_step, activatable_count: (current.activatable_skills ?? []).length })
  return false
}

function shouldApplyRoom(current: YuzhoushaRoom | null, next: YuzhoushaRoom) {
  if (!current) return true
  return (
    current.status !== next.status ||
    current.game_id !== next.game_id ||
    JSON.stringify(current.players) !== JSON.stringify(next.players)
  )
}

export function useYuzhoushaGameSocket(options: {
  gameId: Ref<string | undefined>
  enabled: Ref<boolean>
  currentState: Ref<YuzhoushaState | null>
  onState: (state: YuzhoushaState) => void | Promise<void>
  onStatus?: (status: SocketStatus) => void
}) {
  let socket: WebSocket | null = null
  let reconnectTimer: number | null = null
  let stopped = false

  function setStatus(status: SocketStatus) {
    options.onStatus?.(status)
  }

  function cleanupSocket() {
    if (reconnectTimer !== null) {
      window.clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (socket) {
      socket.onopen = null
      socket.onmessage = null
      socket.onerror = null
      socket.onclose = null
      socket.close()
      socket = null
    }
  }

  function scheduleReconnect(connect: () => void) {
    if (stopped || reconnectTimer !== null) return
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      connect()
    }, 2000)
  }

  function connect() {
    cleanupSocket()
    if (stopped || !options.enabled.value) {
      setStatus('idle')
      return
    }
    const gameId = options.gameId.value
    if (!gameId) {
      setStatus('idle')
      return
    }

    setStatus('connecting')
    try {
      socket = new WebSocket(buildWsUrl(`/yuzhousha/games/${gameId}`))
    } catch {
      setStatus('closed')
      scheduleReconnect(connect)
      return
    }

    socket.onopen = () => setStatus('open')

    socket.onmessage = (event) => {
      try {
        const payload = JSON.parse(String(event.data)) as { type?: string; state?: YuzhoushaState }
        if (payload.type !== 'game_state' || !payload.state) return
        if (!shouldApplyGameState(options.currentState.value, payload.state)) return
        void options.onState(payload.state)
      } catch {
        // ignore malformed payloads
      }
    }

    socket.onerror = () => setStatus('closed')

    socket.onclose = () => {
      setStatus('closed')
      if (!stopped && options.enabled.value) {
        scheduleReconnect(connect)
      }
    }
  }

  const stopWatch = watch(
    [options.gameId, options.enabled],
    () => {
      stopped = false
      connect()
    },
    { immediate: true },
  )

  onUnmounted(() => {
    stopped = true
    stopWatch()
    cleanupSocket()
    setStatus('idle')
  })

  return {
    reconnect: () => {
      stopped = false
      connect()
    },
    disconnect: () => {
      stopped = true
      cleanupSocket()
      setStatus('idle')
    },
  }
}

export function useYuzhoushaRoomSocket(options: {
  roomId: Ref<string | undefined>
  enabled: Ref<boolean>
  currentRoom: Ref<YuzhoushaRoom | null>
  onRoom: (room: YuzhoushaRoom) => void | Promise<void>
  onStatus?: (status: SocketStatus) => void
}) {
  let socket: WebSocket | null = null
  let reconnectTimer: number | null = null
  let stopped = false

  function setStatus(status: SocketStatus) {
    options.onStatus?.(status)
  }

  function cleanupSocket() {
    if (reconnectTimer !== null) {
      window.clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (socket) {
      socket.onopen = null
      socket.onmessage = null
      socket.onerror = null
      socket.onclose = null
      socket.close()
      socket = null
    }
  }

  function scheduleReconnect(connect: () => void) {
    if (stopped || reconnectTimer !== null) return
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      connect()
    }, 2000)
  }

  function connect() {
    cleanupSocket()
    if (stopped || !options.enabled.value) {
      setStatus('idle')
      return
    }
    const roomId = options.roomId.value
    if (!roomId) {
      setStatus('idle')
      return
    }

    setStatus('connecting')
    try {
      socket = new WebSocket(buildWsUrl(`/yuzhousha/rooms/${roomId}`))
    } catch {
      setStatus('closed')
      scheduleReconnect(connect)
      return
    }

    socket.onopen = () => setStatus('open')

    socket.onmessage = (event) => {
      try {
        const payload = JSON.parse(String(event.data)) as { type?: string; room?: YuzhoushaRoom }
        if (payload.type !== 'room' || !payload.room) return
        if (!shouldApplyRoom(options.currentRoom.value, payload.room)) return
        void options.onRoom(payload.room)
      } catch {
        // ignore malformed payloads
      }
    }

    socket.onerror = () => setStatus('closed')

    socket.onclose = () => {
      setStatus('closed')
      if (!stopped && options.enabled.value) {
        scheduleReconnect(connect)
      }
    }
  }

  const stopWatch = watch(
    [options.roomId, options.enabled],
    () => {
      stopped = false
      connect()
    },
    { immediate: true },
  )

  onUnmounted(() => {
    stopped = true
    stopWatch()
    cleanupSocket()
    setStatus('idle')
  })

  return {
    reconnect: () => {
      stopped = false
      connect()
    },
    disconnect: () => {
      stopped = true
      cleanupSocket()
      setStatus('idle')
    },
  }
}
