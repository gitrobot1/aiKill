// 游戏核心类型定义

/** 游戏阶段 */
export type GamePhase = '准备阶段' | '判定阶段' | '摸牌阶段' | '出牌阶段' | '弃牌阶段' | '结束阶段' | '无阶段'

/** 身份 */
export type Role = '主公' | '忠臣' | '反贼' | '内奸' | '未知'

/** 卡牌信息 */
export interface CardInfo {
  id: number
  name: string
  suit: string
  number: number
  type: number
}

/** 玩家快照 */
export interface PlayerSnapshot {
  id: number
  name: string
  seat: number
  hp: number
  max_hp: number
  alive: boolean
  hand_count: number
  chained: boolean
  turned_over: boolean
  equip_weapon: string
  equip_armor: string
  equip_plus_horse: string
  equip_minus_horse: string
  equip_treasure: string
  judge_cards: string[]
}

/** 游戏状态快照 */
export interface GameState {
  players: PlayerSnapshot[]
  phase: GamePhase
  phase_step: number
  round_number: number
  turn_seat: number
  draw_count: number
  discard_count: number
  over: boolean
  winner: string
  game_log: string[]
  // 个人专属
  my_hand: CardInfo[]
  my_id: number
  my_role: Role
  prompt?: PromptInfo | null
}

/** 操作提示 */
export interface PromptInfo {
  type: string
  player_id: number
  options: CardOption[]
  min_count: number
  max_count: number
  message: string
}

/** 可选卡牌选项 */
export interface CardOption {
  id: number
  name: string
  suit: string
  number: number
}

/** 房间玩家 */
export interface RoomPlayer {
  id: number
  name: string
  seat: number
  ready: boolean
  is_ai: boolean
}

/** 房间信息 */
export interface RoomInfo {
  room_id: string
  players: RoomPlayer[]
  max: number
  started: boolean
  mode: string
}

/** 房间列表项 */
export interface RoomListItem {
  room_id: string
  player_count: number
  max_players: number
  status: string
}
