import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { GameState, CardInfo, PlayerSnapshot } from '../types/game'

export const useGameStore = defineStore('game', () => {
  const gameState = ref<GameState | null>(null)
  const selectedCards = ref<number[]>([])
  const selectedTarget = ref<number | null>(null)

  // 我自己的玩家信息
  const myPlayer = computed(() => {
    if (!gameState.value) return null
    return gameState.value.players.find(p => p.id === gameState.value?.my_id) ?? null
  })

  // 我的手牌
  const myHand = computed<CardInfo[]>(() => {
    return gameState.value?.my_hand ?? []
  })

  // 当前回合玩家
  const currentPlayer = computed(() => {
    if (!gameState.value) return null
    return gameState.value.players.find(p => p.seat === gameState.value?.turn_seat) ?? null
  })

  // 是否为我的回合
  const isMyTurn = computed(() => {
    if (!gameState.value || !myPlayer.value) return false
    return gameState.value.turn_seat === myPlayer.value.seat
  })

  // 是否在出牌阶段
  const isPlayPhase = computed(() => {
    return gameState.value?.phase === '出牌阶段'
  })

  // 是否在弃牌阶段
  const isDiscardPhase = computed(() => {
    return gameState.value?.phase === '弃牌阶段'
  })

  // 可用目标（除了自己以外的存活玩家）
  const availableTargets = computed(() => {
    if (!gameState.value) return []
    return gameState.value.players.filter(
      p => p.alive && p.id !== gameState.value?.my_id
    )
  })

  // 更新游戏状态
  function updateState(state: GameState) {
    gameState.value = state
  }

  // 选择/取消选择卡牌
  function toggleCard(cardId: number) {
    const idx = selectedCards.value.indexOf(cardId)
    if (idx >= 0) {
      selectedCards.value.splice(idx, 1)
    } else {
      selectedCards.value.push(cardId)
    }
  }

  function clearSelection() {
    selectedCards.value = []
    selectedTarget.value = null
  }

  function selectTarget(playerId: number) {
    selectedTarget.value = playerId
  }

  function reset() {
    gameState.value = null
    selectedCards.value = []
    selectedTarget.value = null
  }

  return {
    gameState, selectedCards, selectedTarget,
    myPlayer, myHand, currentPlayer, isMyTurn, isPlayPhase, isDiscardPhase, availableTargets,
    updateState, toggleCard, clearSelection, selectTarget, reset,
  }
})
