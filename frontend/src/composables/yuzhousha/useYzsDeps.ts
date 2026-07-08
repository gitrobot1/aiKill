/**
 * useYzsDeps — 游戏核心依赖注入接口
 *
 * 所有子模块通过这个接口获取共享状态，避免闭包捕获。
 * AI 查依赖关系时只需看这一个文件。
 */

import type { ComputedRef, Ref } from 'vue'
import type { YuzhoushaState, YzsCard, YzsPlayer, YzsSkillMeta, YzsViewAsSkillInfo } from '../../types/yuzhousha'

export interface YzsGameDeps {
  // ===== 核心 Refs =====
  state: Ref<YuzhoushaState | null>
  loading: Ref<boolean>
  isDealing: Ref<boolean>
  isAnimating: Ref<boolean>
  selectedId: Ref<string>
  selectedDiscardIds: Ref<string[]>
  shaTarget: Ref<number | null>
  centerMessage: Ref<string>
  tableActionHint: Ref<string>

  // ===== 核心 Computed =====
  mySeat: ComputedRef<number>
  opponentSeat: ComputedRef<number>
  myPlayer: ComputedRef<YzsPlayer | undefined>
  isFinished: ComputedRef<boolean>
  isResponse: ComputedRef<boolean>
  isMyTurn: ComputedRef<boolean>
  isMyResponse: ComputedRef<boolean>
  isMyPlay: ComputedRef<boolean>
  isMyDiscard: ComputedRef<boolean>
  isMyPrepare: ComputedRef<boolean>
  isMyDraw: ComputedRef<boolean>
  isPeekDeck: ComputedRef<boolean>
  canInteract: ComputedRef<boolean>

  // ===== ViewAs / 技能 =====
  viewAsSkills: ComputedRef<YzsViewAsSkillInfo[]>
  activeViewAs: Ref<{skillId: string; asKind: string; selectCount: number; selectedIds: string[]} | null>
  activatableSkills: ComputedRef<YzsSkillMeta[]>
  myCharacterSkills: ComputedRef<YzsSkillMeta[]>

  // ===== 选定卡牌 =====
  selectedCard: ComputedRef<YzsCard | null>
  hasWuxiekInHand: ComputedRef<boolean>

  // ===== 模式标志 =====
  rendeMode: Ref<boolean>
  rendeSelectedIds: Ref<string[]>
  zhihengMode: Ref<boolean>
  zhihengSelectedIds: Ref<string[]>
  jieyinMode: Ref<boolean>
  jieyinSelectedIds: Ref<string[]>
  fanjianMode: Ref<boolean>
  fanjianSelectedId: Ref<string>
  tiesuoMode: Ref<boolean>
  tiesuoTargets: Ref<number[]>
  jiedaoMode: Ref<boolean>
  jiedaoWeaponHolder: Ref<number | null>
  jiedaoShaTarget: Ref<number | null>
  fangtianMode: Ref<boolean>
  fangtianTargets: Ref<number[]>

  // ===== 函数 =====
  hasMySkill: (skillId: string) => boolean
  isRedCard: (card: YzsCard | null | undefined) => boolean
  isBlackCard: (card: YzsCard | null | undefined) => boolean
  isDiamondCard: (card: YzsCard | null | undefined) => boolean
  cardPlaysAsSha: (card: YzsCard | null | undefined) => boolean
  cardPlaysAsShan: (card: YzsCard | null | undefined) => boolean
  cardPlaysAsTao: (card: YzsCard | null | undefined) => boolean
  cardPlaysAsWuxiek: (card: YzsCard | null | undefined) => boolean
  cardValidForShuangxiong: (card: YzsCard | null | undefined) => boolean
  clearTargeting: () => void
  seatAt: (seat: number) => YzsPlayer | undefined

  // ===== 出牌相关 =====
  canPlayCard: (card: YzsCard | null | undefined) => boolean
  canTargetOpponentWith: (card: YzsCard | null | undefined) => boolean
  needsOpponentTarget: (card: YzsCard | null | undefined) => boolean
  needsSelfTarget: (card: YzsCard | null | undefined) => boolean
  isSkillActivatable: (skill: YzsSkillMeta) => boolean
  clearOtherModes: () => void

  // ===== API 桥接 =====
  act: (fn: () => Promise<YuzhoushaState>, opts?: { allowAnimating?: boolean }) => Promise<void>
}
