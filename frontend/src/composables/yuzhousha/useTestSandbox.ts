import { ref, computed, shallowRef } from 'vue'
import type { YzsSeatConfig, YzsCardSpec, YzsSandboxConfig, YzsCardCatalogEntry, YzsDeckProfileInfo, YzsCharacter } from '@/types/yuzhousha'
import * as api from '@/api/games'

/**
 * 测试沙盒状态管理。
 *
 * 管理：场景名、牌堆选择、座位列表、卡牌目录、已保存场景列表。
 * 提供：座位增删改、手牌/装备增删、场景存取、启动游戏。
 */
export function useTestSandbox() {
  // -------- 基础状态 --------
  const scenarioName = ref('')
  const selectedDeckProfile = ref('legacy')
  const seats = ref<YzsSeatConfig[]>([])

  // -------- 远程数据 --------
  const catalog = shallowRef<YzsCardCatalogEntry[]>([])
  const deckProfiles = shallowRef<YzsDeckProfileInfo[]>([])
  const savedScenarios = shallowRef<string[]>([])
  const characterCache = shallowRef<YzsCharacter[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  // -------- 计算 --------
  const canStart = computed(() => {
    if (seats.value.length < 2) return false
    return seats.value.every(s => s.character_id && s.hp > 0)
  })

  // -------- 座位 CRUD --------
  function nextSeat(): number {
    const used = new Set(seats.value.map(s => s.seat))
    for (let i = 0; i < 8; i++) {
      if (!used.has(i)) return i
    }
    return seats.value.length // fallback
  }

  function addSeat() {
    if (seats.value.length >= 8) return
    seats.value = [...seats.value, emptySeat(nextSeat())]
  }

  function removeSeat(index: number) {
    seats.value = seats.value.filter((_, i) => i !== index)
  }

  function updateSeat(index: number, patch: Partial<YzsSeatConfig>) {
    seats.value = seats.value.map((s, i) => (i === index ? { ...s, ...patch } : s))
  }

  // -------- 手牌/装备 CRUD --------
  function addHandCard(seatIndex: number, card: YzsCardSpec) {
    const s = seats.value[seatIndex]
    if (!s) return
    seats.value = seats.value.map((seat, i) =>
      i === seatIndex ? { ...seat, hand_cards: [...seat.hand_cards, card] } : seat,
    )
  }

  function removeHandCard(seatIndex: number, cardIndex: number) {
    const s = seats.value[seatIndex]
    if (!s) return
    seats.value = seats.value.map((seat, i) =>
      i === seatIndex
        ? { ...seat, hand_cards: seat.hand_cards.filter((_, ci) => ci !== cardIndex) }
        : seat,
    )
  }

  function setEquipment(seatIndex: number, slot: string, card: YzsCardSpec | null) {
    const patch: Record<string, YzsCardSpec | null> = {}
    patch[slot] = card
    updateSeat(seatIndex, patch as Partial<YzsSeatConfig>)
  }

  // -------- 数据加载 --------
  async function loadRemoteData() {
    loading.value = true
    error.value = null
    try {
      const [cat, decks] = await Promise.all([
        api.fetchCardCatalog(),
        api.fetchDeckProfiles(),
      ])
      catalog.value = cat.catalog
      deckProfiles.value = decks.profiles
    } catch (e: any) {
      error.value = e.message || '加载失败'
    } finally {
      loading.value = false
    }
  }

  async function refreshScenarios() {
    try {
      const res = await api.fetchSandboxScenarios()
      savedScenarios.value = res.scenarios
    } catch { /* 场景列表加载失败不影响其他功能 */ }
  }

  async function refreshCharacters() {
    try {
      const res = await api.fetchYuzhoushaHeroes({ page_size: 100 })
      characterCache.value = res.heroes
    } catch { /* 加载失败不影响其他功能 */ }
  }

  // -------- 场景存取 --------
  function buildConfig(): YzsSandboxConfig {
    return {
      name: scenarioName.value || '未命名',
      version: 1,
      deck_profile: selectedDeckProfile.value,
      seats: seats.value,
    }
  }

  async function doSaveScenario() {
    const cfg = buildConfig()
    await api.saveSandboxScenario(cfg)
    await refreshScenarios()
  }

  async function doLoadScenario(name: string) {
    const cfg = await api.loadSandboxScenario(name)
    scenarioName.value = cfg.name
    selectedDeckProfile.value = cfg.deck_profile || 'legacy'
    seats.value = cfg.seats || []
  }

  async function doDeleteScenario(name: string) {
    await api.deleteSandboxScenario(name)
    await refreshScenarios()
  }

  // -------- 启动 --------
  async function doStart(): Promise<string> {
    const cfg = buildConfig()
    const res = await api.startSandboxGame(cfg)
    return res.game_id
  }

  return {
    // state
    scenarioName,
    selectedDeckProfile,
    seats,
    catalog,
    deckProfiles,
    savedScenarios,
    characterCache,
    loading,
    error,
    canStart,
    // seat ops
    addSeat,
    removeSeat,
    updateSeat,
    // card ops
    addHandCard,
    removeHandCard,
    setEquipment,
    // data ops
    loadRemoteData,
    refreshScenarios,
    refreshCharacters,
    // scenario ops
    doSaveScenario,
    doLoadScenario,
    doDeleteScenario,
    // start
    doStart,
  }
}

// ============================================================
// 工具函数
// ============================================================

function emptySeat(seat: number): YzsSeatConfig {
  return {
    seat,
    character_id: '',
    hp: 0,
    max_hp: 0,
    hand_cards: [],
    weapon: null,
    armor: null,
    plus_horse: null,
    minus_horse: null,
    skip_phases: [],
  }
}

/** 花色符号映射 */
export const SUIT_CHAR: Record<string, string> = {
  S: '♠', H: '♥', C: '♣', D: '♦',
}

/** 点数标签映射 */
export function rankLabel(rank: number): string {
  if (rank <= 10) return String(rank)
  if (rank === 11) return 'J'
  if (rank === 12) return 'Q'
  if (rank === 13) return 'K'
  if (rank === 14) return 'A'
  return String(rank)
}

/** 卡牌规格 → 显示文本（如 "杀♠7"） */
export function cardSpecLabel(cat: YzsCardCatalogEntry[], spec: YzsCardSpec): string {
  const entry = cat.find(e => e.kind === spec.kind)
  const label = entry?.label ?? spec.kind
  return `${label}${SUIT_CHAR[spec.suit] ?? spec.suit}${rankLabel(spec.rank)}`
}
