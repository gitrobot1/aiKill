/**
 * Card - 移植自 noname/library/element/card.js
 * 
 * 只保留数据模型，去掉所有 DOM 操作（Vue 替代）
 * 牌堆管理参考 noname library/element/content.js 中的牌堆操作
 */

// ============================================================
// 卡牌类型定义（对应 noname card.init() 行 276-278）
// ============================================================

/** 花色 */
export type Suit = 'spade' | 'heart' | 'club' | 'diamond'
/** 花色缩写: S/H/C/D */
export type SuitAbbr = 'S' | 'H' | 'C' | 'D'

/** 花色 → 缩写 */
export const SUIT_MAP: Record<Suit, SuitAbbr> = {
  spade: 'S', heart: 'H', club: 'C', diamond: 'D'
}

/** 缩写 → 花色 */
export const SUIT_MAP_REVERSE: Record<SuitAbbr, Suit> = {
  S: 'spade', H: 'heart', C: 'club', D: 'diamond'
}

/** 花色 → 颜色 */
export function suitColor(suit: SuitAbbr | Suit): 'red' | 'black' {
  const s = suit.length === 1 ? suit : SUIT_MAP[suit as Suit]
  return (s === 'H' || s === 'D') ? 'red' : 'black'
}

/** 卡牌类型 */
export type CardType = 'basic' | 'trick' | 'delay' | 'equip'

/** 装备子类型 */
export type EquipSubtype = 'equip1' | 'equip2' | 'equip3' | 'equip4' | 'equip5' | 'equip6'

/** 卡牌定义 */
export interface CardDef {
  id: string
  name: string       // 牌名: 'sha' | 'shan' | 'tao' | 'guohe' | ...
  type: CardType
  suit: SuitAbbr     // S/H/C/D
  number: number     // 1-13 (A=1, J=11, Q=12, K=13)
  nature?: string    // fire/thunder/ice/poison（属性杀）
  subtype?: EquipSubtype
}

// ============================================================
// 点数显示（对应 noname get/index.js 中的 number 转换）
// ============================================================

export function numberLabel(n: number): string {
  if (n === 1) return 'A'
  if (n === 11) return 'J'
  if (n === 12) return 'Q'
  if (n === 13) return 'K'
  return String(n)
}

// ============================================================
// 牌堆管理
// ============================================================

/** 标准牌堆（参考 noname card/standard.js 中的牌堆定义） */
export function buildStandardDeck(): CardDef[] {
  const deck: CardDef[] = []
  let id = 0

  const add = (suit: SuitAbbr, num: number, name: string, nature?: string) => {
    deck.push({ id: String(++id), name, type: 'basic', suit, number: num, nature })
  }

  // 杀: 30张
  // ♠: 7,8,8,9,9,10,10
  for (const n of [7, 8, 8, 9, 9, 10, 10]) add('S', n, 'sha')
  // ♥: 10,10,J
  for (const n of [10, 10, 11]) add('H', n, 'sha')
  // ♣: 2,3,4,5,6,7,8,8,9,9,10,10,J,J
  for (const n of [2, 3, 4, 5, 6, 7, 8, 8, 9, 9, 10, 10, 11, 11]) add('C', n, 'sha')
  // ♦: 6,7,8,9,10,K
  for (const n of [6, 7, 8, 9, 10, 13]) add('D', n, 'sha')

  // 闪: 15张
  for (const n of [2, 2, 13]) add('H', n, 'shan')
  for (const n of [2, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 11]) add('D', n, 'shan')

  // 桃: 8张
  for (const n of [3, 4, 6, 7, 8, 9, 12]) add('H', n, 'tao')
  add('D', 12, 'tao')

  // 锦囊牌（noname card/standard.js）
  const addTrick = (suit: SuitAbbr, num: number, name: string) => {
    deck.push({ id: String(++id), name, type: 'trick', suit, number: num })
  }
  // 无中生有: 4张 (♥7,♥8,♥9,♥J)
  for (const n of [7, 8, 9, 11]) addTrick('H', n, 'wuzhong')
  // 过河拆桥: 5张 (♠3,♠4,♠Q,♥Q,♣3,♣4) — noname实际6张
  for (const n of [3, 4, 12]) addTrick('S', n, 'guohe')
  addTrick('H', 12, 'guohe')
  for (const n of [3, 4]) addTrick('C', n, 'guohe')
  // 顺手牵羊: 5张 (♠3,♠4,♠J,♦3,♦4)
  for (const n of [3, 4, 11]) addTrick('S', n, 'shunshou')
  for (const n of [3, 4]) addTrick('D', n, 'shunshou')
  // 决斗: 3张 (♠A,♣A,♦A)
  for (const s of ['S', 'C', 'D'] as SuitAbbr[]) addTrick(s, 1, 'juedou')
  // 南蛮入侵: 3张 (♠7,♠K,♣7)
  for (const n of [7, 13]) addTrick('S', n, 'nanman')
  addTrick('C', 7, 'nanman')
  // 万箭齐发: 1张 (♥A)
  addTrick('H', 1, 'wanjian')
  // 五谷丰登: 2张 (♥3,♥4)
  for (const n of [3, 4]) addTrick('H', n, 'wugu')
  // 桃园结义: 1张 (♥A) — noname用A
  addTrick('H', 1, 'taoyuan')
  // 借刀杀人: 2张 (♣Q,♣K)
  for (const n of [12, 13]) addTrick('C', n, 'jiedao')
  // 无懈可击: 3张 (♠J,♣Q,♣K) — noname实际在标准包里
  addTrick('S', 11, 'wuxie')
  for (const n of [12, 13]) addTrick('C', n, 'wuxie')

  return deck
}

/** Fisher-Yates 洗牌 */
export function shuffle<T>(arr: T[]): T[] {
  for (let i = arr.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[arr[i], arr[j]] = [arr[j], arr[i]]
  }
  return arr
}

// ============================================================
// 牌堆类
// ============================================================

export class CardPile {
  drawPile: CardDef[] = []
  discardPile: CardDef[] = []

  constructor() {
    this.drawPile = shuffle(buildStandardDeck())
  }

  /** 从牌堆顶摸 count 张牌 */
  draw(count: number): CardDef[] {
    const result: CardDef[] = []
    for (let i = 0; i < count; i++) {
      if (this.drawPile.length === 0) this._reshuffle()
      if (this.drawPile.length === 0) break
      result.push(this.drawPile.pop()!)
    }
    return result
  }

  /** 弃牌堆洗入牌堆 */
  private _reshuffle(): void {
    if (this.discardPile.length === 0) return
    this.drawPile = shuffle(this.discardPile)
    this.discardPile = []
  }

  /** 将牌放入弃牌堆 */
  discard(cards: CardDef[]): void {
    this.discardPile.push(...cards)
  }
}
