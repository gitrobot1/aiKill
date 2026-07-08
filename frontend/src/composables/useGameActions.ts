import { useGameStore } from '../stores/gameStore'
import { useWebSocket } from './useWebSocket'

export function useGameActions() {
  const gameStore = useGameStore()
  const ws = useWebSocket()

  /** 出牌 */
  function playCard() {
    const cardIds = [...gameStore.selectedCards]
    const targets = gameStore.selectedTarget ? [gameStore.selectedTarget] : []
    if (cardIds.length === 0) return
    ws.playCard(cardIds, targets)
    gameStore.clearSelection()
  }

  /** 结束出牌阶段 */
  function endPlayPhase() {
    ws.cancelAction()
  }

  /** 弃牌（响应弃牌提示） */
  function discardCards() {
    const cardIds = [...gameStore.selectedCards]
    if (cardIds.length === 0) return
    ws.selectCards(cardIds)
    gameStore.clearSelection()
  }

  /** 使用技能 */
  function useSkill(skillName: string, targetIds: number[] = []) {
    ws.send('use_skill', { skill: skillName, targets: targetIds })
  }

  return {
    playCard,
    endPlayPhase,
    discardCards,
    useSkill,
  }
}
