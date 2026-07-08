/**
 * useYzsPeekdeck — 观星子系统
 *
 * 从 useYzsGame.ts 拆分出来。负责：
 * - 观星阶段卡牌拖拽排序
 * - 牌堆 top/bottom 分组
 */

import { computed, ref } from 'vue'
import type { ComputedRef, Ref } from 'vue'
import type { YuzhoushaState, YzsCard } from '../../types/yuzhousha'

export interface PeekdeckDeps {
  state: Ref<YuzhoushaState | null>
  isResponse: ComputedRef<boolean>
  mySeat: ComputedRef<number>
  loading: Ref<boolean>
  isDealing: Ref<boolean>
}

export function useYzsPeekdeck(deps: PeekdeckDeps) {
  const { state, isResponse, mySeat, loading, isDealing } = deps

  const isPeekDeck = computed(
    () =>
      isResponse.value &&
      state.value?.pending?.response_mode === 'peek_deck' &&
      state.value?.pending?.actor_seat === mySeat.value,
  )
  const peekDeckSkillId = computed(() => state.value?.pending?.skill_id ?? '')
  const canUsePeekDeckUI = computed(
    () => isPeekDeck.value && !loading.value && !isDealing.value,
  )

  const peekDeckTopIds = ref<string[]>([])
  const peekDeckBottomIds = ref<string[]>([])

  function peekDeckCard(cardId: string): YzsCard | undefined {
    return state.value?.pending?.revealed_cards?.find((c) => c.id === cardId)
  }

  const peekDrag = ref<{ pile: 'top' | 'bottom'; index: number } | null>(null)

  function onPeekDragStart(event: DragEvent, pile: 'top' | 'bottom', index: number) {
    if (!canUsePeekDeckUI.value) { event.preventDefault(); return }
    peekDrag.value = { pile, index }
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move'
      event.dataTransfer.setData('text/plain', `${pile}:${index}`)
    }
  }

  function onPeekDragOver(event: DragEvent) {
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  }

  function onPeekDrop(toPile: 'top' | 'bottom', toIndex: number) {
    const drag = peekDrag.value
    if (!drag || !canUsePeekDeckUI.value) return
    const fromRef = drag.pile === 'top' ? peekDeckTopIds : peekDeckBottomIds
    const toRef = toPile === 'top' ? peekDeckTopIds : peekDeckBottomIds
    if (drag.pile === toPile) {
      const arr = [...fromRef.value]
      if (drag.index < 0 || drag.index >= arr.length) return
      const [item] = arr.splice(drag.index, 1)
      let insertAt = drag.index < toIndex ? toIndex - 1 : toIndex
      insertAt = Math.max(0, Math.min(insertAt, arr.length))
      arr.splice(insertAt, 0, item)
      fromRef.value = arr
    } else {
      const fromArr = [...fromRef.value]
      if (drag.index < 0 || drag.index >= fromArr.length) return
      const [item] = fromArr.splice(drag.index, 1)
      fromRef.value = fromArr
      const toArr = [...toRef.value]
      toArr.splice(Math.min(toIndex, toArr.length), 0, item)
      toRef.value = toArr
    }
    peekDrag.value = null
  }

  function onPeekZoneDrop(toPile: 'top' | 'bottom') {
    const list = toPile === 'top' ? peekDeckTopIds : peekDeckBottomIds
    onPeekDrop(toPile, list.value.length)
  }

  function onPeekDragEnd() { peekDrag.value = null }

  return {
    isPeekDeck, peekDeckSkillId, canUsePeekDeckUI,
    peekDeckTopIds, peekDeckBottomIds, peekDrag,
    peekDeckCard,
    onPeekDragStart, onPeekDragOver, onPeekDrop, onPeekZoneDrop, onPeekDragEnd,
  }
}
