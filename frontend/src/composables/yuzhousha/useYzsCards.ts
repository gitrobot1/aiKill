/**
 * useYzsCards — 卡牌工具函数
 *
 * 从 useYzsGame.ts 拆分出来。纯工具函数，依赖通过 YzsCardDeps 注入。
 * AI 查卡牌逻辑时只需看这一个文件。
 */

import type { ComputedRef, Ref } from 'vue'
import type { YuzhoushaState, YzsCard, YzsViewAsSkillInfo, YzsPlayer } from '../../types/yuzhousha'

export interface YzsCardDeps {
  state: Ref<YuzhoushaState | null>
  myPlayer: ComputedRef<YzsPlayer | undefined>
  mySeat: ComputedRef<number>
  viewAsSkills: ComputedRef<YzsViewAsSkillInfo[]>
  selectedCard: ComputedRef<YzsCard | null>
  isDyingRescue: ComputedRef<boolean>
  isMyResponse: ComputedRef<boolean>
}

export function useYzsCards(deps: YzsCardDeps) {
  const { state, myPlayer, mySeat, viewAsSkills, selectedCard, isDyingRescue, isMyResponse } = deps

  // ===== 英雄技能查询 =====
  function hasMySkill(skillId: string) {
    return myPlayer.value?.character?.skill_ids?.includes(skillId) ?? false
  }

  // ===== 花色工具 =====
  function isRedCard(card: YzsCard | null | undefined) {
    if (!card?.suit) return false
    if (card.suit === 'H' || card.suit === 'D') return true
    return hasMySkill('hongyan') && card.suit === 'S'
  }

  function isBlackCard(card: YzsCard | null | undefined) {
    return !!card?.suit && (card.suit === 'S' || card.suit === 'C')
  }

  function isDiamondCard(card: YzsCard | null | undefined) {
    return card?.suit === 'D'
  }

  // ===== 双雄 =====
  function shuangxiongActive() {
    return (myPlayer.value?.skill_counters?.shuangxiong_active ?? 0) > 0
  }

  function shuangxiongRefIsRed() {
    return (myPlayer.value?.skill_counters?.shuangxiong_ref_red ?? 0) > 0
  }

  function cardValidForShuangxiong(card: YzsCard | null | undefined) {
    if (!card?.suit || !shuangxiongActive()) return false
    return isRedCard(card) !== shuangxiongRefIsRed()
  }

  // ===== ViewAs 声明式过滤（与原始逻辑完全一致） =====
  function cardPlaysAsViaViewAs(card: YzsCard | null | undefined, asKind: string): boolean {
    if (!card) return false
    if (card.kind === asKind) return true
    if (asKind === 'sha' && (card.kind === 'sha_fire' || card.kind === 'sha_thunder')) return true
    for (const vas of viewAsSkills.value) {
      const matchesAsKind = vas.as_kind === asKind ||
        (asKind === 'sha' && (vas.as_kind === 'sha_fire' || vas.as_kind === 'sha_thunder'))
      if (!matchesAsKind) continue
      if (!vas.passive && !vas.is_active) continue
      if (vas.filter_kinds && vas.filter_kinds.length > 0) {
        if (!vas.filter_kinds.includes(card.kind)) continue
      }
      if (vas.filter_suits && vas.filter_suits.length > 0) {
        if (!vas.filter_suits.includes(card.suit)) continue
      }
      if (vas.filter_suit_color === 'red' && !isRedCard(card)) continue
      if (vas.filter_suit_color === 'black' && !isBlackCard(card)) continue
      return true
    }
    return false
  }

  function cardPlaysAsSha(card: YzsCard | null | undefined) {
    if (!card) return false
    if (card.kind === 'sha' || card.kind === 'sha_fire' || card.kind === 'sha_thunder') return true
    if (viewAsSkills.value.length > 0) return cardPlaysAsViaViewAs(card, 'sha')
    return false
  }

  function cardPlaysAsShan(card: YzsCard | null | undefined) {
    if (!card) return false
    if (card.kind === 'shan') return true
    if (viewAsSkills.value.length > 0) return cardPlaysAsViaViewAs(card, 'shan')
    return false
  }

  function cardPlaysAsTao(card: YzsCard | null | undefined) {
    if (!card) return false
    if (card.kind === 'tao') return true
    if (card.kind === 'jiu' && isDyingRescue.value && state.value?.pending?.target_index === mySeat.value) return true
    if (viewAsSkills.value.length > 0) return cardPlaysAsViaViewAs(card, 'tao')
    return false
  }

  function cardPlaysAsWuxiek(card: YzsCard | null | undefined) {
    if (!card) return false
    if (card.kind === 'wuxiek') return true
    if (viewAsSkills.value.length > 0) return cardPlaysAsViaViewAs(card, 'wuxiek')
    return false
  }

  return {
    hasMySkill,
    isRedCard, isBlackCard, isDiamondCard,
    shuangxiongActive, shuangxiongRefIsRed, cardValidForShuangxiong,
    cardPlaysAsViaViewAs,
    cardPlaysAsSha, cardPlaysAsShan, cardPlaysAsTao, cardPlaysAsWuxiek,
  }
}
