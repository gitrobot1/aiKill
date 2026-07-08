<script setup lang="ts">
import { ref, computed } from 'vue'
import type { YzsCardCatalogEntry, YzsCardSpec } from '@/types/yuzhousha'
import { SUIT_CHAR, rankLabel } from '@/composables/yuzhousha/useTestSandbox'

const props = defineProps<{
  visible: boolean
  catalog: YzsCardCatalogEntry[]
  equipSlot?: string | null // null = 手牌, "weapon"/"armor"/"plus_horse"/"minus_horse" = 装备
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
  (e: 'select', card: YzsCardSpec): void
}>()

const activeCategory = ref<'basic' | 'trick' | 'equip'>('basic')
const selectedKind = ref<string | null>(null)
const selectedSuit = ref<string | null>(null)

// -- 根据 category 过滤卡牌列表 --
const filteredKinds = computed(() => {
  let list = props.catalog.filter(e => e.category === activeCategory.value)
  // 装备模式下进一步只显示对应槽位
  if (props.equipSlot) {
    list = list.filter(e => e.equip_slot === props.equipSlot)
  }
  return list
})

// 当前选中 kind 的详细信息
const currentKind = computed(() =>
  filteredKinds.value.find(e => e.kind === selectedKind.value),
)

// 中立装备模式下自动选中唯一 kind
if (props.equipSlot && filteredKinds.value.length === 1 && !selectedKind.value) {
  // 不在这里做，vue computed 不能在 setup 里 side effect
}

// 花色选择
const suits = ['S', 'H', 'C', 'D'] as const
const ranks = [3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14]

function selectCard(suit: string, rank: number) {
  if (!selectedKind.value) return
  const kind = filteredKinds.value.find(e => e.kind === selectedKind.value)
  if (!kind) return
  emit('select', { kind: kind.kind, suit, rank })
  close()
}

function openForEquipment() {
  if (props.equipSlot) {
    activeCategory.value = 'equip'
    // 如果只有一个匹配项，自动选中
    if (filteredKinds.value.length === 1) {
      selectedKind.value = filteredKinds.value[0].kind
    }
  }
}

function close() {
  selectedKind.value = null
  selectedSuit.value = null
  activeCategory.value = 'basic'
  emit('update:visible', false)
}

// 打开时自动定位装备
defineExpose({ openForEquipment })
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="tcp-overlay" @click.self="close">
      <div class="tcp-panel">
        <div class="tcp-header">
          <span>选择卡牌 {{ equipSlot ? '· 装备槽' : '' }}</span>
          <button class="tcp-close" @click="close">✕</button>
        </div>

        <!-- 分类 Tab -->
        <div class="tcp-tabs">
          <button
            v-for="cat in (['basic','trick','equip'] as const)"
            :key="cat"
            :class="['tcp-tab', { active: activeCategory === cat }]"
            @click="activeCategory = cat; selectedKind = null; selectedSuit = null"
          >
            {{ cat === 'basic' ? '基本牌' : cat === 'trick' ? '锦囊牌' : '装备牌' }}
          </button>
        </div>

        <!-- Kind 列表 -->
        <div class="tcp-kinds">
          <button
            v-for="entry in filteredKinds"
            :key="entry.kind"
            :class="['tcp-kind-btn', { active: selectedKind === entry.kind }]"
            @click="selectedKind = entry.kind; selectedSuit = null"
          >
            {{ entry.label }}
          </button>
        </div>

        <!-- 花色选择 -->
        <div v-if="selectedKind" class="tcp-suits">
          <span class="tcp-label">花色：</span>
          <button
            v-for="s in suits"
            :key="s"
            :class="[
              'tcp-suit-btn',
              { active: selectedSuit === s },
              s === 'S' || s === 'C' ? 'suit-black' : 'suit-red',
            ]"
            @click="selectedSuit = s"
          >
            {{ SUIT_CHAR[s] }}
          </button>
        </div>

        <!-- 点数网格 -->
        <div v-if="selectedSuit" class="tcp-ranks">
          <span class="tcp-label">点数：</span>
          <div class="tcp-rank-grid">
            <button
              v-for="r in ranks"
              :key="r"
              class="tcp-rank-btn"
              @click="selectCard(selectedSuit, r)"
            >
              {{ rankLabel(r) }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.tcp-overlay {
  position: fixed; inset: 0; z-index: 2000;
  background: rgba(0,0,0,.35); display: flex; align-items: center; justify-content: center;
}
.tcp-panel {
  background: var(--color-surface); border: 1px solid var(--color-border);
  border-radius: 12px; padding: 20px 24px; min-width: 360px; max-width: 440px;
  color: var(--color-text); box-shadow: var(--shadow-lg);
}
.tcp-header {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 12px; font-size: 15px; font-weight: 600;
}
.tcp-close {
  background: none; border: none; color: var(--color-text-muted); font-size: 16px; cursor: pointer;
}
.tcp-tabs { display: flex; gap: 6px; margin-bottom: 12px; }
.tcp-tab {
  flex: 1; padding: 6px 0; border-radius: 6px;
  border: 1px solid var(--color-border); background: var(--color-surface-soft);
  color: var(--color-text-secondary); font-size: 13px; cursor: pointer; transition: .15s;
}
.tcp-tab.active {
  background: var(--color-accent-soft); color: var(--color-accent); border-color: var(--color-accent);
}
.tcp-kinds {
  display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 12px;
  max-height: 160px; overflow-y: auto;
}
.tcp-kind-btn {
  padding: 4px 10px; border-radius: 5px;
  border: 1px solid var(--color-border); background: var(--color-surface-soft);
  color: var(--color-text-secondary); font-size: 12px; cursor: pointer; transition: .15s;
}
.tcp-kind-btn.active {
  background: var(--color-success-bg); border-color: var(--color-success); color: var(--color-success);
}
.tcp-suits { display: flex; align-items: center; gap: 8px; margin-bottom: 12px; }
.tcp-label { font-size: 13px; color: var(--color-text-muted); min-width: 40px; }
.tcp-suit-btn {
  width: 36px; height: 36px; border-radius: 6px;
  border: 1px solid var(--color-border); background: var(--color-surface);
  font-size: 18px; cursor: pointer; transition: .15s;
}
.tcp-suit-btn.suit-black { color: var(--color-text); }
.tcp-suit-btn.suit-red { color: var(--color-error); }
.tcp-suit-btn.active { border-color: var(--color-accent); background: var(--color-accent-soft); }
.tcp-rank-grid {
  display: grid; grid-template-columns: repeat(4, 1fr); gap: 6px;
}
.tcp-rank-btn {
  padding: 8px 0; border-radius: 6px; text-align: center;
  border: 1px solid var(--color-border); background: var(--color-surface);
  color: var(--color-text); font-size: 14px; cursor: pointer; transition: .15s;
}
.tcp-rank-btn:hover { border-color: var(--color-accent); background: var(--color-accent-soft); }
</style>
