<template>
  <div class="codex-root">
    <!-- 顶部导航 -->
    <header class="codex-header">
      <div class="codex-header__left">
        <h1 class="codex-title">牌库图鉴</h1>
        <p class="codex-subtitle">标准牌堆 · {{ DECK_TOTAL }} 张 · {{ ALL_CARDS.length }} 种牌型</p>
      </div>
      <button class="codex-back-btn" @click="$emit('close')">← 返回</button>
    </header>

    <!-- 工具栏 -->
    <div class="codex-toolbar">
      <nav class="codex-tabs">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          class="codex-tab"
          :class="{ 'codex-tab--active': activeTab === tab.id }"
          @click="activeTab = tab.id"
        >
          {{ tab.label }}
          <span class="codex-tab-count">{{ tab.count }}</span>
        </button>
      </nav>
      <input
        v-model="search"
        class="codex-search"
        placeholder="搜索名称或效果…"
      />
    </div>

    <!-- 分类统计 -->
    <div class="codex-summary">
      <span class="codex-summary__tag codex-summary__tag--sha">⚔ 杀类 {{ categoryCounts.sha }} 张</span>
      <span class="codex-summary__tag codex-summary__tag--def">🛡 闪/桃/酒 {{ categoryCounts.def }} 张</span>
      <span class="codex-summary__tag codex-summary__tag--trick">📜 锦囊 {{ categoryCounts.trick }} 张</span>
      <span class="codex-summary__tag codex-summary__tag--equip">🏹 装备 {{ categoryCounts.equip }} 张</span>
    </div>

    <!-- 无结果 -->
    <p v-if="displayed.length === 0" class="codex-empty">没有匹配的卡牌</p>

    <!-- 卡牌网格 -->
    <section v-else class="codex-grid">
      <article
        v-for="card in displayed"
        :key="card.kind"
        class="codex-card"
        :class="cardClass(card.kind)"
      >
        <header class="codex-card__head">
          <div class="codex-card__head-left">
            <h2 class="codex-card__name">{{ card.name }}</h2>
            <span class="codex-card__type">{{ card.subtype }}</span>
          </div>
          <span class="codex-card__count" :class="card.count > 1 ? 'codex-card__count--multi' : ''">
            ×{{ card.count }}
          </span>
        </header>

        <!-- 子信息 -->
        <div v-if="card.range != null || card.tag" class="codex-card__meta">
          <span v-if="card.range != null" class="codex-card__badge codex-card__badge--range">距离 {{ card.range }}</span>
          <span v-if="card.tag" class="codex-card__badge codex-card__badge--delay">{{ card.tag }}</span>
        </div>

        <p class="codex-card__effect">{{ card.effect }}</p>
      </article>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  ALL_CARDS, BASIC_CARDS, INSTANT_TRICK_CARDS, DELAY_TRICK_CARDS,
  WEAPON_CARDS, ARMOR_CARDS, PLUS_HORSE_CARDS, MINUS_HORSE_CARDS,
  DECK_TOTAL,
  type CodexCard,
} from '../constants/cardCodex'

defineEmits<{ close: [] }>()

type TabId = 'all' | 'basic' | 'tricks' | 'instant' | 'delay' | 'weapons' | 'armor' | 'horse'

const activeTab = ref<TabId>('all')
const search = ref('')

const tabs = computed(() => [
  { id: 'all' as TabId, label: '全部', count: ALL_CARDS.length },
  { id: 'basic' as TabId, label: '基本牌', count: BASIC_CARDS.length },
  { id: 'tricks' as TabId, label: '锦囊牌', count: INSTANT_TRICK_CARDS.length + DELAY_TRICK_CARDS.length },
  { id: 'weapons' as TabId, label: '武器', count: WEAPON_CARDS.length },
  { id: 'armor' as TabId, label: '防具', count: ARMOR_CARDS.length },
  { id: 'horse' as TabId, label: '坐骑', count: PLUS_HORSE_CARDS.length + MINUS_HORSE_CARDS.length },
])

const matches = (c: CodexCard) => {
  const q = search.value.trim().toLowerCase()
  if (!q) return true
  return (c.name + c.effect + c.subtype + (c.tag ?? '')).toLowerCase().includes(q)
}

const displayed = computed(() => {
  switch (activeTab.value) {
    case 'all': return ALL_CARDS.filter(matches)
    case 'basic': return BASIC_CARDS.filter(matches)
    case 'tricks': return [...INSTANT_TRICK_CARDS, ...DELAY_TRICK_CARDS].filter(matches)
    case 'instant': return INSTANT_TRICK_CARDS.filter(matches)
    case 'delay': return DELAY_TRICK_CARDS.filter(matches)
    case 'weapons': return WEAPON_CARDS.filter(matches)
    case 'armor': return ARMOR_CARDS.filter(matches)
    case 'horse': return [...PLUS_HORSE_CARDS, ...MINUS_HORSE_CARDS].filter(matches)
    default: return ALL_CARDS.filter(matches)
  }
})

const sum = (cards: CodexCard[]) => cards.reduce((s, c) => s + c.count, 0)

const categoryCounts = computed(() => ({
  sha: sum(BASIC_CARDS.filter(c => c.kind === 'sha')),
  def: sum(BASIC_CARDS.filter(c => ['shan', 'tao', 'jiu'].includes(c.kind))),
  trick: sum([...INSTANT_TRICK_CARDS, ...DELAY_TRICK_CARDS]),
  equip: sum([...WEAPON_CARDS, ...ARMOR_CARDS, ...PLUS_HORSE_CARDS, ...MINUS_HORSE_CARDS]),
}))

const cardClass = (kind: string) => {
  if (kind === 'sha') return 'codex-card--sha'
  if (kind === 'shan') return 'codex-card--shan'
  if (kind === 'tao') return 'codex-card--tao'
  if (kind === 'jiu') return 'codex-card--jiu'
  if (['lebu', 'bingliang', 'shandian'].includes(kind)) return 'codex-card--delay'
  if (kind.startsWith('weapon_')) return 'codex-card--weapon'
  if (kind.startsWith('armor_')) return 'codex-card--armor'
  if (kind.startsWith('horse_')) return 'codex-card--horse'
  if (kind === 'wuxiek') return 'codex-card--wuxiek'
  return 'codex-card--trick'
}
</script>

<style scoped>
.codex-root {
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: linear-gradient(135deg, #f5f0e8 0%, #ede4d3 50%, #e8dcc8 100%);
  color: var(--text-primary);
  overflow-y: auto;
  overflow-x: hidden;
}

.codex-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 24px 32px 16px;
  flex-shrink: 0;
}

.codex-title {
  margin: 0;
  font-size: 28px;
  font-weight: 700;
  color: var(--accent-gold);
  text-shadow: 0 1px 4px rgba(240, 194, 123, 0.3);
}

.codex-subtitle {
  margin: 8px 0 0;
  font-size: 14px;
  color: var(--text-secondary);
}

.codex-back-btn {
  padding: 10px 18px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-primary);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s;
}
.codex-back-btn:hover {
  background: rgba(255, 255, 255, 0.12);
}

/* ── 工具栏 ── */
.codex-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
  padding: 0 32px 12px;
  flex-shrink: 0;
}

.codex-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.codex-tab {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 14px;
  border-radius: 999px;
  border: 1px solid var(--border-color);
  background: rgba(255, 255, 255, 0.04);
  color: var(--text-secondary);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.15s;
}
.codex-tab:hover {
  border-color: var(--accent-gold);
  color: var(--accent-gold);
}
.codex-tab--active {
  border-color: var(--accent-gold);
  background: rgba(240, 194, 123, 0.12);
  color: var(--accent-gold);
  font-weight: 600;
}

.codex-tab-count {
  font-size: 11px;
  opacity: 0.7;
}

.codex-search {
  width: 240px;
  padding: 8px 14px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-primary);
  font-size: 13px;
  outline: none;
}
.codex-search:focus {
  border-color: var(--accent-gold);
}
.codex-search::placeholder {
  color: var(--text-secondary);
}

/* ── 统计条 ── */
.codex-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 0 32px 16px;
  flex-shrink: 0;
}

.codex-summary__tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
}
.codex-summary__tag--sha { background: rgba(231, 76, 60, 0.15); color: #f87171; border: 1px solid rgba(231, 76, 60, 0.25); }
.codex-summary__tag--def { background: rgba(39, 174, 96, 0.12); color: #4ade80; border: 1px solid rgba(39, 174, 96, 0.25); }
.codex-summary__tag--trick { background: rgba(168, 85, 247, 0.12); color: #c084fc; border: 1px solid rgba(168, 85, 247, 0.25); }
.codex-summary__tag--equip { background: rgba(240, 194, 123, 0.1); color: var(--accent-gold); border: 1px solid rgba(240, 194, 123, 0.25); }

/* ── 空状态 ── */
.codex-empty {
  text-align: center;
  color: var(--text-secondary);
  padding: 64px 16px;
  font-size: 15px;
}

/* ── 网格 ── */
.codex-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
  gap: 16px;
  padding: 0 32px 32px;
}

/* ── 卡牌卡片 ── */
.codex-card {
  padding: 18px 20px;
  border-radius: 12px;
  border: 1px solid var(--border-color);
  background: rgba(255, 255, 255, 0.04);
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 0.2s, transform 0.15s;
  border-left: 4px solid var(--border-color);
}
.codex-card:hover {
  border-color: var(--accent-gold);
  transform: translateY(-2px);
}

/* 左边框颜色 */
.codex-card--sha { border-left-color: #ef4444; }
.codex-card--shan { border-left-color: #3b82f6; }
.codex-card--tao { border-left-color: #22c55e; }
.codex-card--jiu { border-left-color: #f59e0b; }
.codex-card--wuxiek { border-left-color: #a855f7; }
.codex-card--delay { border-left-color: #c084fc; }
.codex-card--weapon { border-left-color: #d97706; }
.codex-card--armor { border-left-color: #94a3b8; }
.codex-card--horse { border-left-color: #06b6d4; }
.codex-card--trick { border-left-color: #a855f7; }

.codex-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.codex-card__name {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  color: var(--text-primary);
}

.codex-card__type {
  display: block;
  margin-top: 3px;
  font-size: 12px;
  color: var(--text-secondary);
}

.codex-card__count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 30px;
  height: 26px;
  padding: 0 8px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.06);
  font-size: 13px;
  font-weight: 700;
  color: var(--text-secondary);
  flex-shrink: 0;
}
.codex-card__count--multi {
  background: rgba(240, 194, 123, 0.14);
  color: var(--accent-gold);
}

.codex-card__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.codex-card__badge {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 600;
}
.codex-card__badge--range {
  background: rgba(240, 194, 123, 0.1);
  color: var(--accent-gold);
}
.codex-card__badge--delay {
  background: rgba(168, 85, 247, 0.12);
  color: #c084fc;
}

.codex-card__effect {
  margin: 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--text-secondary);
  flex: 1;
}
</style>
