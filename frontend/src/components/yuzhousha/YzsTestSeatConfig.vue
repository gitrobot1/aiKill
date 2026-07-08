<script setup lang="ts">
import { computed, ref } from 'vue'
import type { YzsSeatConfig, YzsCardSpec, YzsCardCatalogEntry, YzsCharacter } from '@/types/yuzhousha'
import { YZS_KINGDOM_LABELS } from '@/types/yuzhousha'
import { SUIT_CHAR, rankLabel } from '@/composables/yuzhousha/useTestSandbox'
import YzsTestCardPicker from './YzsTestCardPicker.vue'
import YzsTestCharPicker from './YzsTestCharPicker.vue'

const props = defineProps<{
  seat: YzsSeatConfig
  catalog: YzsCardCatalogEntry[]
  characters: YzsCharacter[]
}>()

const emit = defineEmits<{
  (e: 'update', patch: Partial<YzsSeatConfig>): void
  (e: 'delete'): void
  (e: 'addHandCard', card: YzsCardSpec): void
  (e: 'removeHandCard', idx: number): void
  (e: 'setEquip', slot: string, card: YzsCardSpec | null): void
}>()

// 卡牌选择器状态
const cardPickerVisible = ref(false)
const cardPickerSlot = ref<string | null>(null)

// 武将选择器状态
const charPickerVisible = ref(false)

const EQUIP_SLOTS = [
  { key: 'weapon', label: '武器' },
  { key: 'armor', label: '防具' },
  { key: 'plus_horse', label: '+1马' },
  { key: 'minus_horse', label: '-1马' },
] as const

const SKIP_OPTIONS = [
  { key: 'prepare', label: '准备' },
  { key: 'judge', label: '判定' },
  { key: 'draw', label: '摸牌' },
  { key: 'play', label: '出牌' },
  { key: 'discard', label: '弃牌' },
  { key: 'finish', label: '结束' },
] as const

// 当前选中的武将对象（用于展示细节）
const selectedChar = computed(() =>
  props.characters.find(c => c.id === props.seat.character_id) ?? null,
)

function openCardPicker(slot: string | null) {
  cardPickerSlot.value = slot
  cardPickerVisible.value = true
}

function onCardSelected(card: YzsCardSpec) {
  if (cardPickerSlot.value) {
    emit('setEquip', cardPickerSlot.value, card)
  } else {
    emit('addHandCard', card)
  }
}

function onCharSelected(char: YzsCharacter) {
  emit('update', {
    character_id: char.id,
    hp: char.max_hp,
    max_hp: char.max_hp,
  })
}

function getEquipCard(slot: string): YzsCardSpec | null {
  switch (slot) {
    case 'weapon': return props.seat.weapon ?? null
    case 'armor': return props.seat.armor ?? null
    case 'plus_horse': return props.seat.plus_horse ?? null
    case 'minus_horse': return props.seat.minus_horse ?? null
  }
  return null
}

function cardTag(spec: YzsCardSpec): string {
  const entry = props.catalog.find(e => e.kind === spec.kind)
  const label = entry?.label ?? spec.kind
  return `${label}${SUIT_CHAR[spec.suit] ?? spec.suit}${rankLabel(spec.rank)}`
}
</script>

<template>
  <div class="seat-card">
    <!-- 头部 -->
    <div class="seat-header">
      <span class="seat-badge">座号 {{ seat.seat }}</span>
      <button class="btn-del" @click="emit('delete')">✕</button>
    </div>

    <!-- 武将选择 -->
    <div class="seat-row">
      <label class="seat-label">武将</label>
      <button class="char-btn" @click="charPickerVisible = true">
        <template v-if="selectedChar">
          <span class="char-btn-name">{{ selectedChar.name }}</span>
          <span v-if="selectedChar.kingdom" class="char-btn-kingdom" :class="'kingdom--' + selectedChar.kingdom">
            {{ YZS_KINGDOM_LABELS[selectedChar.kingdom] ?? selectedChar.kingdom }}
          </span>
          <span class="char-btn-hp">{{ selectedChar.max_hp }}血</span>
        </template>
        <span v-else class="char-btn-empty">点击选择武将</span>
      </button>
      <YzsTestCharPicker
        :visible="charPickerVisible"
        :characters="characters"
        @update:visible="charPickerVisible = false"
        @select="onCharSelected"
      />
    </div>

    <!-- HP 配置 -->
    <div class="seat-row">
      <label class="seat-label">HP</label>
      <input
        type="number" min="0" max="20" class="seat-input hp-input"
        :value="seat.hp" @input="emit('update', { hp: +($event.target as HTMLInputElement).value })"
      /> / <input
        type="number" min="0" max="20" class="seat-input hp-input"
        :value="seat.max_hp" @input="emit('update', { max_hp: +($event.target as HTMLInputElement).value })"
      />
    </div>

    <!-- 跳过阶段 -->
    <div class="seat-row">
      <label class="seat-label">跳阶段</label>
      <div class="skip-checks">
        <label v-for="ph in SKIP_OPTIONS" :key="ph.key" class="skip-check">
          <input
            type="checkbox"
            :checked="(seat.skip_phases ?? []).includes(ph.key)"
            @change="(e: Event) => {
              const checked = (e.target as HTMLInputElement).checked
              const cur = [...(seat.skip_phases ?? [])]
              if (checked) { cur.push(ph.key) } else { const i = cur.indexOf(ph.key); if (i>=0) cur.splice(i,1) }
              emit('update', { skip_phases: cur })
            }"
          />
          {{ ph.label }}
        </label>
      </div>
    </div>

    <!-- 手牌 -->
    <div class="seat-row">
      <label class="seat-label">手牌</label>
      <div class="card-tags">
        <span v-for="(c, ci) in seat.hand_cards" :key="ci" class="card-tag">
          {{ cardTag(c) }}
          <button class="tag-x" @click="emit('removeHandCard', ci)">×</button>
        </span>
        <button class="tag-add" @click="openCardPicker(null)">+ 添加手牌</button>
      </div>
    </div>

    <!-- 装备区 -->
    <div class="equip-grid">
      <div v-for="slot in EQUIP_SLOTS" :key="slot.key" class="equip-slot">
        <span class="equip-label">{{ slot.label }}</span>
        <template v-if="getEquipCard(slot.key)">
          <span class="card-tag equip-tag">
            {{ cardTag(getEquipCard(slot.key)!) }}
            <button class="tag-x" @click="emit('setEquip', slot.key, null)">×</button>
          </span>
        </template>
        <button v-else class="equip-empty" @click="openCardPicker(slot.key)">+</button>
      </div>
    </div>

    <!-- 卡牌选择器 -->
    <YzsTestCardPicker
      :visible="cardPickerVisible"
      :catalog="catalog"
      :equip-slot="cardPickerSlot"
      @update:visible="cardPickerVisible = false"
      @select="onCardSelected"
    />
  </div>
</template>

<style scoped>
.seat-card {
  background: var(--color-surface); border: 1px solid var(--color-border);
  border-radius: 10px; padding: 14px 16px; margin-bottom: 10px;
  color: var(--color-text);
}
.seat-header {
  display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px;
}
.seat-badge {
  font-size: 14px; font-weight: 700; color: var(--color-accent);
}
.btn-del {
  background: none; border: 1px solid var(--color-border); color: var(--color-error);
  border-radius: 4px; width: 24px; height: 24px; cursor: pointer;
  font-size: 12px; display: flex; align-items: center; justify-content: center;
}
.seat-row {
  display: flex; align-items: center; gap: 8px; margin-bottom: 8px; flex-wrap: wrap;
}
.seat-label { font-size: 12px; color: var(--color-text-muted); min-width: 36px; flex-shrink: 0; }

/* 武将选择按钮 */
.char-btn {
  flex: 1; padding: 8px 12px; border-radius: 8px; cursor: pointer;
  background: var(--color-surface-soft); border: 1px solid var(--color-border);
  color: var(--color-text); display: flex; align-items: center; gap: 8px;
  font-size: 13px; transition: .15s;
}
.char-btn:hover { border-color: var(--color-accent); }
.char-btn-empty { color: var(--color-text-muted); font-size: 12px; }
.char-btn-name { font-weight: 700; }
.char-btn-hp { color: var(--color-error); font-size: 12px; }
.char-btn-kingdom { padding: 1px 5px; border-radius: 3px; font-size: 11px; }
.kingdom--shu { background: #fef3c7; color: #92400e; }
.kingdom--wei { background: #dbeafe; color: #1e40af; }
.kingdom--wu { background: #d1fae5; color: #065f46; }
.kingdom--qun { background: #fef3c7; color: #92400e; }
.kingdom--shen { background: #fce7f3; color: #9d174d; }

.seat-input {
  width: 48px; padding: 4px 6px; border-radius: 5px;
  background: var(--color-surface); border: 1px solid var(--color-border);
  color: var(--color-text); font-size: 13px; text-align: center;
}
.hp-input { width: 42px; }

.skip-checks { display: flex; flex-wrap: wrap; gap: 6px; }
.skip-check {
  display: flex; align-items: center; gap: 3px; font-size: 11px;
  color: var(--color-text-secondary); cursor: pointer;
}

.card-tags { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; }
.card-tag {
  display: inline-flex; align-items: center; gap: 2px;
  padding: 2px 6px; border-radius: 4px; font-size: 12px;
  background: var(--color-surface-soft); border: 1px solid var(--color-border); color: var(--color-text);
}
.tag-x {
  background: none; border: none; color: var(--color-error); cursor: pointer;
  font-size: 11px; padding: 0 2px;
}
.tag-add {
  padding: 2px 8px; border-radius: 4px; font-size: 11px;
  background: var(--color-success-bg); border: 1px dashed var(--color-success);
  color: var(--color-success); cursor: pointer;
}

.equip-grid {
  display: grid; grid-template-columns: 1fr 1fr; gap: 6px; margin-top: 4px;
}
.equip-slot { display: flex; align-items: center; gap: 6px; }
.equip-label { font-size: 11px; color: var(--color-text-muted); min-width: 32px; }
.equip-empty {
  width: 28px; height: 24px; border-radius: 4px;
  border: 1px dashed var(--color-border); background: var(--color-surface);
  color: var(--color-text-muted); cursor: pointer; font-size: 14px;
  display: flex; align-items: center; justify-content: center;
}
</style>
