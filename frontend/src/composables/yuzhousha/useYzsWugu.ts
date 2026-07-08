/**
 * useYzsWugu — 五谷丰登子系统
 *
 * 从 useYzsGame.ts 拆分出来。负责：
 * - 五谷丰登亮牌框的显示/隐藏
 * - 选牌记录追踪（谁选了哪张牌）
 * - 延迟消失动画
 */

import { computed, ref, watch } from 'vue'
import type { ComputedRef, Ref } from 'vue'
import type { YuzhoushaState, YzsCard } from '../../types/yuzhousha'

export function useYzsWugu(state: Ref<YuzhoushaState | null>, isResponse: ComputedRef<boolean>) {
  const isWuguPick = computed(
    () => isResponse.value && state.value?.pending?.response_mode === 'wugu_pick',
  )
  /** 已选牌追踪：cardId -> 选牌者名字 */
  const wuguPickedCards = ref<Record<string, string>>({})
  /** 五谷丰登框是否可见（含延迟消失） */
  const isWuguBoardVisible = ref(false)
  /** 五谷丰登是否正在流程中（不含延迟） */
  const isWuguActive = computed(
    () => isResponse.value && (state.value?.pending?.response_mode === 'wugu_pick' || state.value?.pending?.response_mode === 'wuxiek_trick') && (state.value?.pending?.revealed_cards?.length ?? 0) > 0,
  )
  /** 初始亮牌列表缓存（pending 清空后仍然保留用于展示） */
  const wuguRevealedAllCache = ref<YzsCard[]>([])

  let wuguHideTimer: ReturnType<typeof setTimeout> | null = null

  watch(
    () => [state.value?.pending?.response_mode, state.value?.events?.length ?? 0] as const,
    ([newMode, _len], [oldMode]) => {
      const s = state.value
      if (!s) return

      if ((newMode === 'wuxiek_trick' || newMode === 'wugu_pick') &&
          oldMode !== 'wuxiek_trick' && oldMode !== 'wugu_pick') {
        if (wuguHideTimer) { clearTimeout(wuguHideTimer); wuguHideTimer = null }
        wuguPickedCards.value = {}
        if (s.pending?.wugu_revealed_all?.length) {
          wuguRevealedAllCache.value = [...s.pending.wugu_revealed_all]
        }
        setTimeout(() => { isWuguBoardVisible.value = true }, 450)
      }

      const events = s.events ?? []
      for (const e of events) {
        if (e.type === 'wugu_pick' && e.card?.id && e.player_index != null) {
          const pickerName = s.players.find((p) => p.index === e.player_index)?.name ?? `玩家${e.player_index}`
          wuguPickedCards.value = { ...wuguPickedCards.value, [e.card.id]: pickerName }
        }
      }

      if ((oldMode === 'wugu_pick' || oldMode === 'wuxiek_trick') && newMode !== 'wugu_pick' && newMode !== 'wuxiek_trick') {
        if (wuguHideTimer) clearTimeout(wuguHideTimer)
        wuguHideTimer = setTimeout(() => {
          wuguPickedCards.value = {}
          wuguRevealedAllCache.value = []
          isWuguBoardVisible.value = false
        }, 1000)
      }
    },
  )

  return { isWuguPick, isWuguActive, isWuguBoardVisible, wuguPickedCards, wuguRevealedAllCache }
}
