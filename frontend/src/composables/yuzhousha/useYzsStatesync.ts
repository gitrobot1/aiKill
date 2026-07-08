/**
 * useYzsStatesync — 游戏状态同步与诊断
 *
 * 从 useYzsGame.ts 拆分出来，负责：
 * - applyRemoteGameState（WebSocket 推送的状态处理）
 * - 状态暂存队列（防竞态丢失）
 * - 结构化调试日志
 */

import { type ComputedRef, type Ref } from 'vue'
import { getYuzhoushaState } from '../../api/games'
import type { GameLogEntry, YuzhoushaState } from '../../types/yuzhousha'

export interface StatesyncDeps {
  state: Ref<YuzhoushaState | null>
  loading: Ref<boolean>
  isDealing: Ref<boolean>
  isAnimating: Ref<boolean>
  gameLog: Ref<GameLogEntry[]>
  /** 不记录到战报的事件类型 */
  gamelogSkipTypes: Set<string>
  /** applyState 动画回放（来自 useYzsAnimations） */
  applyState: (next: YuzhoushaState) => Promise<void>
  /** WebSocket 连接状态 */
  wsGameConnected: Ref<boolean>
  /** 是否为在线模式 */
  isOnline: ComputedRef<boolean>
}

/** 调试：累计被暂存/丢弃的状态次数（跨 re-render 保留） */
const droppedCount = { queued: 0, loading: 0, animating: 0, dealing: 0 }

/** 当正在处理状态时到达的新状态，暂存以便处理完成后应用 */
let pendingRemoteState: YuzhoushaState | null = null

function flushPendingState(handler: (next: YuzhoushaState) => void) {
  if (pendingRemoteState) {
    const deferred = pendingRemoteState
    pendingRemoteState = null
    handler(deferred)
  }
}

/**
 * 创建 applyRemoteGameState 函数（接收依赖注入）
 */
export function createStatesync(deps: StatesyncDeps) {
  const { state, loading, isDealing, isAnimating, gameLog, gamelogSkipTypes, applyState } = deps

  async function applyRemoteGameState(next: YuzhoushaState) {
    if (!state.value) return

    // 正在处理中或动画中 → 暂存最新状态，等当前处理完成后再应用
    if (loading.value || isDealing.value || isAnimating.value) {
      pendingRemoteState = next
      droppedCount.queued++
      const reasons: string[] = []
      if (loading.value) { reasons.push('loading'); droppedCount.loading++ }
      if (isAnimating.value) { reasons.push('animating'); droppedCount.animating++ }
      if (isDealing.value) { reasons.push('dealing'); droppedCount.dealing++ }
      console.debug('[GameState] 状态暂存 (原因: ' + reasons.join(',') + ')',
        { turn_step: next.turn_step, activatable_count: (next.activatable_skills ?? []).length, queued_total: droppedCount.queued })
      return
    }

    if (state.value.id !== next.id) {
      await applyState(next)
      return
    }

    // 在 applyState 前提取 events 用于日志
    const newEvents = next.events ?? []
    const currentTurn = next.current_turn
    const round = next.round ?? 0

    // 调试：记录收到的状态（仅 draw 阶段或可发动技能时输出）
    const turnStep = next.turn_step
    const activatableIds = (next.activatable_skills ?? []).map(s => s.id).join(',')
    if (turnStep === 'draw' || activatableIds.length > 0) {
      console.debug('[GameState] 应用状态', { turn_step: turnStep, activatable_skills: activatableIds || '(无)' })
    }

    loading.value = true
    try {
      await applyState(next)
      // 追加到持久化日志（直接使用后端 Message，不做前端转换）
      for (const e of newEvents) {
        if (e.message && !gamelogSkipTypes.has(e.type)) {
          gameLog.value = [...gameLog.value, { round, turn: currentTurn, msg: e.message }].slice(-200)
        }
      }
    } finally {
      loading.value = false
      // 处理期间有新的状态到达 → 立即应用最新状态
      flushPendingState(applyRemoteGameState)
    }
  }

  return {
    applyRemoteGameState,
    /** 处理暂存的状态（供 watcher 调用） */
    flushPending: () => flushPendingState(applyRemoteGameState),
  }
}

/**
 * 轮询 fallback（WebSocket 断开时自动降级为 HTTP 轮询）
 */
export function createPollFallback(deps: StatesyncDeps, handler: (next: YuzhoushaState) => Promise<void>) {
  const { state, loading, isAnimating, isOnline, wsGameConnected } = deps
  let pollTimer: number | null = null

  function stopPollFallback() {
    if (pollTimer != null) {
      window.clearInterval(pollTimer)
      pollTimer = null
    }
  }

  function startPollFallback() {
    if (pollTimer != null) return
    pollTimer = window.setInterval(async () => {
      if (!isOnline.value || wsGameConnected.value || !state.value?.id || loading.value || isAnimating.value) {
        return
      }
      try {
        const next = await getYuzhoushaState(state.value.id)
        await handler(next)
      } catch {
        // ignore poll errors
      }
    }, 2000)
  }

  return { startPollFallback, stopPollFallback }
}
