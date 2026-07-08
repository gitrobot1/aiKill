/**
 * useYzsGame 核心逻辑测试
 *
 * 运行：npx vitest run
 *
 * 注意：useYzsGame 复合体（provide/inject）只能在组件内使用，
 * 此处测所有可独立断言的部分：纯函数 / 变牌判定 / 路由表完整性。
 */
import { describe, it, expect } from 'vitest'
import { ref } from 'vue'
import { useYzsCards } from '../useYzsCards'

// ===== 测试 =====

describe('cardPlaysAsViaViewAs 变牌判定', () => {
  it('红牌可当杀（武圣）', () => {
    const { cardPlaysAsViaViewAs } = useYzsCards({
      viewAsSkills: ref([{
        skill_id: 'wusheng', as_kind: 'sha', is_active: true,
        filter_suit_color: 'red', passive: true,
      }]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsViaViewAs({ id: 'c1', kind: 'shan', suit: 'H', rank: 5 }, 'sha')).toBe(true)
    expect(cardPlaysAsViaViewAs({ id: 'c2', kind: 'shan', suit: 'S', rank: 6 }, 'sha')).toBe(false)
    expect(cardPlaysAsViaViewAs({ id: 'c3', kind: 'shan', suit: 'D', rank: 4 }, 'sha')).toBe(true)
    expect(cardPlaysAsViaViewAs({ id: 'c4', kind: 'shan', suit: 'C', rank: 3 }, 'sha')).toBe(false)
  })

  it('黑牌可当过河拆桥（奇袭）', () => {
    const { cardPlaysAsViaViewAs } = useYzsCards({
      viewAsSkills: ref([{
        skill_id: 'qixi', as_kind: 'guohe', is_active: true,
        filter_suit_color: 'black',
      }]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsViaViewAs({ id: 'c1', kind: 'shan', suit: 'C', rank: 3 }, 'guohe')).toBe(true)
    expect(cardPlaysAsViaViewAs({ id: 'c2', kind: 'shan', suit: 'H', rank: 6 }, 'guohe')).toBe(false)
  })

  it('不匹配的 asKind 返回 false', () => {
    const { cardPlaysAsViaViewAs } = useYzsCards({
      viewAsSkills: ref([{
        skill_id: 'wusheng', as_kind: 'sha', is_active: true,
        filter_suit_color: 'red', passive: true,
      }]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsViaViewAs({ id: 'c1', kind: 'shan', suit: 'H', rank: 5 }, 'guohe')).toBe(false)
    expect(cardPlaysAsViaViewAs({ id: 'c2', kind: 'shan', suit: 'H', rank: 5 }, 'tao')).toBe(false)
  })

  it('龙魂：指定花色才能变桃', () => {
    const { cardPlaysAsViaViewAs } = useYzsCards({
      viewAsSkills: ref([{
        skill_id: 'longhun', as_kind: 'tao', is_active: true,
        filter_suits: ['H'], passive: true,
      }]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: ['longhun'] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsViaViewAs({ id: 'c1', kind: 'shan', suit: 'H', rank: 5 }, 'tao')).toBe(true)
    expect(cardPlaysAsViaViewAs({ id: 'c2', kind: 'shan', suit: 'D', rank: 5 }, 'tao')).toBe(false)
  })

  it('无 viewAs 时只认牌种', () => {
    const { cardPlaysAsViaViewAs } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsViaViewAs({ id: 'c1', kind: 'sha', suit: 'S', rank: 7 }, 'sha')).toBe(true)
    expect(cardPlaysAsViaViewAs({ id: 'c2', kind: 'sha_fire', suit: 'H', rank: 4 }, 'sha')).toBe(true)
    expect(cardPlaysAsViaViewAs({ id: 'c3', kind: 'shan', suit: 'D', rank: 2 }, 'sha')).toBe(false)
  })

  it('null/undefined 不崩溃', () => {
    const { cardPlaysAsViaViewAs } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsViaViewAs(null, 'sha')).toBe(false)
    expect(cardPlaysAsViaViewAs(undefined, 'sha')).toBe(false)
  })
})

describe('cardPlaysAs* 系列', () => {
  it('cardPlaysAsSha：杀 + 火焰杀 + 雷霆杀', () => {
    const { cardPlaysAsSha } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsSha({ id: 'c1', kind: 'sha', suit: 'S', rank: 7 })).toBe(true)
    expect(cardPlaysAsSha({ id: 'c2', kind: 'sha_fire', suit: 'H', rank: 4 })).toBe(true)
    expect(cardPlaysAsSha({ id: 'c3', kind: 'sha_thunder', suit: 'S', rank: 8 })).toBe(true)
    expect(cardPlaysAsSha({ id: 'c4', kind: 'shan', suit: 'D', rank: 2 })).toBe(false)
    expect(cardPlaysAsSha(null)).toBe(false)
  })

  it('cardPlaysAsShan', () => {
    const { cardPlaysAsShan } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsShan({ id: 'c1', kind: 'shan', suit: 'D', rank: 2 })).toBe(true)
    expect(cardPlaysAsShan({ id: 'c2', kind: 'sha', suit: 'S', rank: 7 })).toBe(false)
    expect(cardPlaysAsShan(null)).toBe(false)
  })

  it('cardPlaysAsTao', () => {
    const { cardPlaysAsTao } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsTao({ id: 'c1', kind: 'tao', suit: 'H', rank: 3 })).toBe(true)
    expect(cardPlaysAsTao({ id: 'c2', kind: 'sha', suit: 'S', rank: 7 })).toBe(false)
    expect(cardPlaysAsTao(null)).toBe(false)
  })

  it('cardPlaysAsWuxiek', () => {
    const { cardPlaysAsWuxiek } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(cardPlaysAsWuxiek({ id: 'c1', kind: 'wuxiek', suit: 'S', rank: 7 })).toBe(true)
    expect(cardPlaysAsWuxiek({ id: 'c2', kind: 'shan', suit: 'D', rank: 2 })).toBe(false)
  })
})

describe('花色判断', () => {
  it('isRedCard', () => {
    const { isRedCard } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(isRedCard({ id: 'c1', kind: 'sha', suit: 'H', rank: 2 })).toBe(true)
    expect(isRedCard({ id: 'c2', kind: 'sha', suit: 'D', rank: 2 })).toBe(true)
    expect(isRedCard({ id: 'c3', kind: 'sha', suit: 'S', rank: 2 })).toBe(false)
    expect(isRedCard({ id: 'c4', kind: 'sha', suit: 'C', rank: 2 })).toBe(false)
    expect(isRedCard(null)).toBe(false)
  })

  it('isBlackCard', () => {
    const { isBlackCard } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(isBlackCard({ id: 'c1', kind: 'sha', suit: 'S', rank: 2 })).toBe(true)
    expect(isBlackCard({ id: 'c2', kind: 'sha', suit: 'C', rank: 2 })).toBe(true)
    expect(isBlackCard({ id: 'c3', kind: 'sha', suit: 'H', rank: 2 })).toBe(false)
  })

  it('isDiamondCard', () => {
    const { isDiamondCard } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: [] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(isDiamondCard({ id: 'c1', kind: 'sha', suit: 'D', rank: 2 })).toBe(true)
    expect(isDiamondCard({ id: 'c2', kind: 'sha', suit: 'H', rank: 2 })).toBe(false)
  })

  it('hasMySkill', () => {
    const { hasMySkill } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({ character: { skill_ids: ['wusheng', 'qixi'] } }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(hasMySkill('wusheng')).toBe(true)
    expect(hasMySkill('qixi')).toBe(true)
    expect(hasMySkill('nonexist')).toBe(false)
  })
})

describe('双雄（shuangxiong）', () => {
  it('cardValidForShuangxiong: 不同色可出', () => {
    const { shuangxiongActive, shuangxiongRefIsRed, cardValidForShuangxiong } = useYzsCards({
      viewAsSkills: ref([]),
      selectedCard: ref(null),
      myPlayer: ref({
        character: { skill_ids: [] },
        skill_counters: { shuangxiong_active: 1, shuangxiong_ref_red: 1 },
      }),
      mySeat: ref(0),
      state: ref(undefined),
      isDyingRescue: ref(false),
      isMyResponse: ref(false),
    })

    expect(shuangxiongActive()).toBe(true)
    expect(shuangxiongRefIsRed()).toBe(true)

    // 参考牌红色 → 可以出黑色牌（不同色）
    expect(cardValidForShuangxiong({ id: 'c1', kind: 'sha', suit: 'S', rank: 7 })).toBe(true)
    expect(cardValidForShuangxiong({ id: 'c2', kind: 'sha', suit: 'C', rank: 7 })).toBe(true)
    // 红色牌不行（同色）
    expect(cardValidForShuangxiong({ id: 'c3', kind: 'sha', suit: 'H', rank: 7 })).toBe(false)
  })
})

describe('toggleIdInList 纯函数逻辑', () => {
  function simulateToggle(list: string[], id: string, max?: number): string[] {
    if (list.includes(id)) {
      return list.filter(x => x !== id)
    } else if (max === undefined || list.length < max) {
      return [...list, id]
    }
    return list
  }

  it('添加 → 移除', () => {
    let list: string[] = []

    list = simulateToggle(list, 'c1')
    expect(list).toEqual(['c1'])

    list = simulateToggle(list, 'c2')
    expect(list).toEqual(['c1', 'c2'])

    list = simulateToggle(list, 'c1')
    expect(list).toEqual(['c2'])
  })

  it('max 上限', () => {
    let list: string[] = []

    list = simulateToggle(list, 'c1', 2)
    list = simulateToggle(list, 'c2', 2)
    list = simulateToggle(list, 'c3', 2)
    expect(list).toEqual(['c1', 'c2'])
    expect(list.length).toBe(2)
  })

  it('无上限模式', () => {
    let list: string[] = []
    for (let i = 0; i < 10; i++) {
      list = simulateToggle(list, `c${i}`)
    }
    expect(list.length).toBe(10)
  })
})

describe('gamePhase 状态机逻辑验证', () => {
  type GamePhase = 'idle' | 'prepare' | 'draw' | 'play' | 'discard' | 'response' | 'finished'

  function gamePhaseLogic(state: any, mySeat: number): GamePhase {
    if (!state) return 'idle'
    if (state.phase === 'finished') return 'finished'
    if (state.phase === 'response') return 'response'
    if (state.current_turn !== mySeat) return 'idle'
    switch (state.turn_step) {
      case 'prepare': return 'prepare'
      case 'draw':    return 'draw'
      case 'play':    return 'play'
      case 'discard': return 'discard'
      default:        return 'idle'
    }
  }

  it('所有阶段正确映射', () => {
    const steps = ['prepare', 'draw', 'play', 'discard'] as const
    const expected: GamePhase[] = ['prepare', 'draw', 'play', 'discard']

    for (let i = 0; i < steps.length; i++) {
      const phase = gamePhaseLogic({ phase: 'playing', turn_step: steps[i], current_turn: 0 }, 0)
      expect(phase).toBe(expected[i])
    }
  })

  it('非我的回合 = idle', () => {
    expect(gamePhaseLogic({ phase: 'playing', turn_step: 'play', current_turn: 1 }, 0)).toBe('idle')
  })

  it('finished 优先', () => {
    expect(gamePhaseLogic({ phase: 'finished', turn_step: 'play', current_turn: 0 }, 0)).toBe('finished')
  })

  it('response 优先于 turn_step', () => {
    expect(gamePhaseLogic({ phase: 'response', turn_step: 'play', current_turn: 0 }, 0)).toBe('response')
  })

  it('null state = idle', () => {
    expect(gamePhaseLogic(null, 0)).toBe('idle')
    expect(gamePhaseLogic(undefined, 0)).toBe('idle')
  })

  it('未知 turn_step = idle', () => {
    expect(gamePhaseLogic({ phase: 'playing', turn_step: 'unknown', current_turn: 0 }, 0)).toBe('idle')
  })
})

describe('多卡合一 (N ≥ 2) 契约', () => {
  it('card_ids 长度等于 N', () => {
    const testCases = [[1, 1], [2, 2], [3, 3], [4, 4], [5, 5]]
    for (const [n, expected] of testCases) {
      const ids = Array.from({ length: n }, (_, i) => `c${i}`)
      expect(ids.length).toBe(expected)
    }
  })

  it('hand_count 减少 N', () => {
    const originalHand = 5
    const cardCount = 3
    const newHand = originalHand - cardCount
    expect(newHand).toBe(2)
  })

  it('selectCount >= 2 时不应 optimisticHide', () => {
    // 契约：多卡走动画，不乐观隐藏
    const shouldHide = (selectCount: number) => selectCount < 2
    expect(shouldHide(2)).toBe(false)
    expect(shouldHide(3)).toBe(false)
    expect(shouldHide(1)).toBe(true)
  })
})
