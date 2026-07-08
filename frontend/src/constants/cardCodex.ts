/** 图鉴卡牌条目 */
export interface CodexCard {
  kind: string
  name: string
  effect: string
  /** 武器 / 防具 / 坐骑 子类 */
  subtype: string
  /** 武器攻击距离 */
  range?: number
  /** 延时锦囊 等标签 */
  tag?: string
  /** 牌堆中该卡牌数量 */
  count: number
}

// ============================================================
// 牌堆组成（与后端 BuildDeck 一致，共 110 张）
// ============================================================

export const DECK_TOTAL = 110

/** 基本牌 */
export const BASIC_CARDS: CodexCard[] = [
  {
    kind: 'sha', name: '杀', subtype: '基本牌',
    effect: '出牌阶段，对攻击范围内的一名其他角色使用。目标需打出一张【闪】，否则受到 1 点伤害。每回合限一次（不含武器/技能提供的额外次数）。',
    count: 30,
  },
  {
    kind: 'shan', name: '闪', subtype: '基本牌',
    effect: '当你成为【杀】或【万箭齐发】的目标时，可打出以抵消其效果。',
    count: 15,
  },
  {
    kind: 'tao', name: '桃', subtype: '基本牌',
    effect: '出牌阶段，若你已受伤可对自己使用回复 1 点体力；或当一名角色处于濒死状态时可对其使用，令其回复 1 点体力。',
    count: 8,
  },
  {
    kind: 'jiu', name: '酒', subtype: '基本牌',
    effect: '出牌阶段对自己使用，本回合下一张【杀】伤害 +1；或当你处于濒死状态时可对自己使用，回复 1 点体力。',
    count: 3,
  },
]

/** 普通锦囊牌 */
export const INSTANT_TRICK_CARDS: CodexCard[] = [
  {
    kind: 'guohe', name: '过河拆桥', subtype: '锦囊牌',
    effect: '出牌阶段，对一名有牌的其他角色使用，弃置其区域内的一张牌。',
    count: 6,
  },
  {
    kind: 'tannang', name: '顺手牵羊', subtype: '锦囊牌',
    effect: '出牌阶段，对距离 1 以内的一名有牌的其他角色使用，获得其区域内的一张牌。',
    count: 3,
  },
  {
    kind: 'wuzhong', name: '无中生有', subtype: '锦囊牌',
    effect: '出牌阶段对自己使用，摸两张牌。',
    count: 4,
  },
  {
    kind: 'wugu', name: '五谷丰登', subtype: '锦囊牌',
    effect: '出牌阶段使用。从牌堆顶亮出等于目标角色数的牌，每名角色按行动顺序依次选择并获得其中一张。',
    count: 2,
  },
  {
    kind: 'taoyuan', name: '桃园结义', subtype: '锦囊牌',
    effect: '出牌阶段使用，所有角色各回复 1 点体力。',
    count: 1,
  },
  {
    kind: 'nanman', name: '南蛮入侵', subtype: '锦囊牌',
    effect: '出牌阶段对所有其他角色使用，每名目标需依次打出一张【杀】，否则受到 1 点伤害。',
    count: 3,
  },
  {
    kind: 'wanjian', name: '万箭齐发', subtype: '锦囊牌',
    effect: '出牌阶段对所有其他角色使用，每名目标需依次打出一张【闪】，否则受到 1 点伤害。',
    count: 1,
  },
  {
    kind: 'juedou', name: '决斗', subtype: '锦囊牌',
    effect: '出牌阶段，对一名其他角色使用。由目标开始，双方轮流打出一张【杀】，首先无法打出的角色受到对方造成的 1 点伤害。',
    count: 3,
  },
  {
    kind: 'jiedao', name: '借刀杀人', subtype: '锦囊牌',
    effect: '出牌阶段，对一名装备区有武器且攻击范围内有其他角色的角色使用。该角色需对你指定的一名角色使用一张【杀】，否则将其武器交给你。',
    count: 2,
  },
  {
    kind: 'wuxiek', name: '无懈可击', subtype: '锦囊牌',
    effect: '当一张锦囊牌生效前，可打出以抵消该锦囊对一名角色的效果。可以连锁使用互相抵消。',
    count: 7,
  },
]

/** 延时锦囊牌 */
export const DELAY_TRICK_CARDS: CodexCard[] = [
  {
    kind: 'lebu', name: '乐不思蜀', subtype: '延时锦囊',
    tag: '延时',
    effect: '出牌阶段，对一名其他角色使用并置入其判定区。该角色判定阶段进行判定，若结果不为红桃，则跳过其出牌阶段。',
    count: 3,
  },
  {
    kind: 'bingliang', name: '兵粮寸断', subtype: '延时锦囊',
    tag: '延时',
    effect: '出牌阶段，对距离 1 以内的一名其他角色使用并置入其判定区。该角色判定阶段进行判定，若结果不为梅花，则跳过其摸牌阶段。',
    count: 2,
  },
  {
    kind: 'shandian', name: '闪电', subtype: '延时锦囊',
    tag: '延时',
    effect: '出牌阶段对自己使用并置入判定区。判定阶段进行判定，若结果为黑桃 2~9 则受到 3 点雷电伤害，否则移至下家判定区。',
    count: 2,
  },
]

/** 武器牌 */
export const WEAPON_CARDS: CodexCard[] = [
  {
    kind: 'weapon_1', name: '诸葛连弩', subtype: '武器',
    range: 1,
    effect: '锁定技，你于出牌阶段使用【杀】无次数限制。',
    count: 2,
  },
  {
    kind: 'weapon_2', name: '青釭剑', subtype: '武器',
    range: 2,
    effect: '锁定技，当你使用【杀】指定目标后，你无视其防具。',
    count: 1,
  },
  {
    kind: 'weapon_3', name: '丈八蛇矛', subtype: '武器',
    range: 3,
    effect: '你可以将两张手牌当一张【杀】使用或打出。',
    count: 1,
  },
  {
    kind: 'weapon_4', name: '贯石斧', subtype: '武器',
    range: 3,
    effect: '当你使用的【杀】被目标【闪】抵消后，你可以弃置两张牌，令此【杀】依然造成伤害。',
    count: 1,
  },
  {
    kind: 'weapon_5', name: '青龙偃月刀', subtype: '武器',
    range: 3,
    effect: '当你使用的【杀】被目标【闪】抵消后，你可以对相同的目标再使用一张【杀】。',
    count: 1,
  },
  {
    kind: 'weapon_8', name: '雌雄双股剑', subtype: '武器',
    range: 2,
    effect: '当你使用【杀】指定异性目标后，你可以令其选择一项：1.弃置一张手牌；2.令你摸一张牌。',
    count: 1,
  },
  {
    kind: 'weapon_7', name: '寒冰剑', subtype: '武器',
    range: 2,
    effect: '当你使用【杀】对目标角色造成伤害时，你可以防止此伤害并改为弃置其两张牌。',
    count: 1,
  },
]

/** 防具牌 */
export const ARMOR_CARDS: CodexCard[] = [
  {
    kind: 'armor_1', name: '八卦阵', subtype: '防具',
    effect: '当你需要使用或打出一张【闪】时，你可以进行判定：若结果为红色，则视为你使用或打出了一张【闪】。',
    count: 2,
  },
  {
    kind: 'armor_2', name: '仁王盾', subtype: '防具',
    effect: '锁定技，黑色的【杀】对你无效。',
    count: 1,
  },
]

/** +1 马（防御坐骑） */
export const PLUS_HORSE_CARDS: CodexCard[] = [
  { kind: 'horse_plus_1', name: '的卢', subtype: '坐骑·+1', effect: '其他角色计算与你的距离 +1。', count: 1 },
  { kind: 'horse_plus_2', name: '绝影', subtype: '坐骑·+1', effect: '其他角色计算与你的距离 +1。', count: 1 },
  { kind: 'horse_plus_3', name: '爪黄飞电', subtype: '坐骑·+1', effect: '其他角色计算与你的距离 +1。', count: 1 },
  { kind: 'horse_plus_4', name: '骅骝', subtype: '坐骑·+1', effect: '其他角色计算与你的距离 +1。', count: 1 },
]

/** -1 马（进攻坐骑） */
export const MINUS_HORSE_CARDS: CodexCard[] = [
  { kind: 'horse_minus_1', name: '大宛', subtype: '坐骑·-1', effect: '你计算与其他角色的距离 -1。', count: 1 },
  { kind: 'horse_minus_2', name: '紫骍', subtype: '坐骑·-1', effect: '你计算与其他角色的距离 -1。', count: 1 },
  { kind: 'horse_minus_3', name: '赤兔', subtype: '坐骑·-1', effect: '你计算与其他角色的距离 -1。', count: 1 },
]

/** 全部卡牌合并 */
export const ALL_CARDS: CodexCard[] = [
  ...BASIC_CARDS,
  ...INSTANT_TRICK_CARDS,
  ...DELAY_TRICK_CARDS,
  ...WEAPON_CARDS,
  ...ARMOR_CARDS,
  ...PLUS_HORSE_CARDS,
  ...MINUS_HORSE_CARDS,
]
