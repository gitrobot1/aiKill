<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { CardDef } from '../../engine/card'
import type { PlayerState } from '../../engine/player'
import { numberLabel } from '../../engine/card'

export interface PickerOption {
  zone: string
  card: CardDef
}

const props = defineProps<{
  title?: string
  player: PlayerState | null
  multi?: boolean
  maxSelect?: number
  showActions?: boolean
  confirmText?: string
  cancelText?: string
  visible: boolean
  /** noname: true=显示手牌真实牌面，false=牌背（盲选） */
  showHand?: boolean
}>()

const emit = defineEmits<{
  confirm: [selections: PickerOption[]]
  cancel: []
}>()

const selectedIds = ref<Set<string>>(new Set())

watch(() => props.visible, (v) => {
  if (!v) selectedIds.value = new Set()
})

function isSelected(cardId: string) { return selectedIds.value.has(cardId) }

function toggleOption(option: PickerOption) {
  if (props.multi) {
    const next = new Set(selectedIds.value)
    if (next.has(option.card.id)) next.delete(option.card.id)
    else {
      if (props.maxSelect && next.size >= props.maxSelect) return
      next.add(option.card.id)
    }
    selectedIds.value = next
  } else {
    selectedIds.value = new Set([option.card.id])
  }
}

function onConfirm() {
  const result: PickerOption[] = []
  for (const id of selectedIds.value) {
    const opt = allOptions.value.find(o => o.card.id === id)
    if (opt) result.push(opt)
  }
  emit('confirm', result)
}

function suitSymbol(suit: string): string {
  const map: Record<string, string> = { S: '♠', H: '♥', C: '♣', D: '♦' }
  return map[suit] || suit
}

// 手牌选项（noname: 盲选，显示牌背）
const handCards = computed<PickerOption[]>(() => {
  if (!props.player) return []
  if (props.showHand) {
    return props.player.handCards.map(c => ({ zone: 'hand', card: c }))
  }
  // noname: 盲选模式，显示牌背但用真实 id 关联
  // UI 渲染用 hand_back，但回调通过 id 找回真实牌
  return props.player.handCards.map((c) => ({
    zone: 'hand',
    card: c, // 保留真实数据，UI 层用 v-if 判断渲染牌背
  }))
})

// 装备区选项
const equipCards = computed<PickerOption[]>(() => {
  if (!props.player) return []
  const result: PickerOption[] = []
  const eq = props.player.equipment
  if (eq.weapon) result.push({ zone: 'weapon', card: eq.weapon })
  if (eq.armor) result.push({ zone: 'armor', card: eq.armor })
  if (eq.plusHorse) result.push({ zone: 'plusHorse', card: eq.plusHorse })
  if (eq.minusHorse) result.push({ zone: 'minusHorse', card: eq.minusHorse })
  return result
})

// 判定区选项
const judgeCards = computed<PickerOption[]>(() => {
  if (!props.player) return []
  return props.player.judgeArea.map(c => ({ zone: 'judge', card: c }))
})

const allOptions = computed(() => [...handCards.value, ...equipCards.value, ...judgeCards.value])
</script>

<template>
  <Transition name="yzs-picker-fade">
    <div v-if="visible" class="yzs-picker" @click.self="emit('cancel')">
      <div class="yzs-picker__card">
        <div class="yzs-picker__header">
          <div class="yzs-picker__title">{{ title || '' }}</div>
          <button type="button" class="yzs-picker__close" @click="emit('cancel')">✕</button>
        </div>

        <div class="yzs-picker__section">
          <div class="yzs-picker__section-title">手牌 · {{ handCards.length }}</div>
          <div class="yzs-picker__section-cards">
            <template v-if="handCards.length">
              <!-- noname: showHand=true → 真实牌面；showHand=false → 牌背 -->
              <template v-if="showHand">
                <div
                  v-for="opt in handCards"
                  :key="opt.card.id"
                  class="yzs-card-real"
                  :class="{ 'yzs-card-real--selected': isSelected(opt.card.id) }"
                  @click="toggleOption(opt)"
                >
                  <span class="yzs-card-suit">{{ suitSymbol(opt.card.suit) }}</span>
                  <span class="yzs-card-label">{{ opt.card.name }}</span>
                </div>
              </template>
              <template v-else>
                <div
                  v-for="opt in handCards"
                  :key="opt.card.id"
                  class="yzs-card-back"
                  :class="{ 'yzs-card-back--selected': isSelected(opt.card.id) }"
                  @click="toggleOption(opt)"
                />
              </template>
            </template>
            <div v-else class="yzs-picker__empty">—</div>
          </div>
        </div>

        <div class="yzs-picker__section">
          <div class="yzs-picker__section-title">装备</div>
          <div class="yzs-picker__section-cards">
            <template v-if="equipCards.length">
              <div
                v-for="opt in equipCards"
                :key="opt.card.id"
                class="yzs-card-real"
                :class="{ 'yzs-card-real--selected': isSelected(opt.card.id) }"
                @click="toggleOption(opt)"
              >
                <span class="yzs-card-suit">{{ suitSymbol(opt.card.suit) }}</span>
                <span class="yzs-card-label">{{ opt.card.name }}</span>
              </div>
            </template>
            <div v-else class="yzs-picker__empty">—</div>
          </div>
        </div>

        <div class="yzs-picker__section">
          <div class="yzs-picker__section-title">判定区</div>
          <div class="yzs-picker__section-cards">
            <template v-if="judgeCards.length">
              <div
                v-for="opt in judgeCards"
                :key="opt.card.id"
                class="yzs-card-real yzs-card-real--judge"
                :class="{ 'yzs-card-real--selected': isSelected(opt.card.id) }"
                @click="toggleOption(opt)"
              >
                <span class="yzs-card-label">{{ opt.card.name }}</span>
              </div>
            </template>
            <div v-else class="yzs-picker__empty">—</div>
          </div>
        </div>

        <div v-if="showActions" class="yzs-picker__actions">
          <button type="button" class="yzs-picker__btn yzs-picker__btn--primary" :disabled="selectedIds.size === 0" @click="onConfirm">
            {{ confirmText || '确定' }}
          </button>
          <button type="button" class="yzs-picker__btn yzs-picker__btn--secondary" @click="emit('cancel')">
            {{ cancelText || '取消' }}
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<style scoped>
/* 保持原 Card Hub 的样式不变 */
.yzs-picker { position: fixed; inset: 0; z-index: 900; display: grid; place-items: center; }
.yzs-picker__card { position: relative; width: min(480px, 90vw); max-height: 82vh; padding: 20px 24px 16px; border-radius: 16px; background: #1e1e2e; box-shadow: 0 8px 32px rgba(0,0,0,0.4); overflow-y: auto; animation: yzs-picker-enter 0.3s cubic-bezier(0.16, 1, 0.3, 1); }
@keyframes yzs-picker-enter { from { opacity: 0; transform: translateY(24px) scale(0.96); } to { opacity: 1; transform: translateY(0) scale(1); } }
.yzs-picker__header { display: flex; align-items: center; justify-content: flex-end; margin-bottom: 12px; min-height: 32px; }
.yzs-picker__title { flex: 1; font-size: 1rem; font-weight: 600; color: #e0d5c1; }
.yzs-picker__close { width: 32px; height: 32px; border: none; border-radius: 8px; background: #2a2a3e; color: #888; font-size: 1rem; cursor: pointer; display: flex; align-items: center; justify-content: center; transition: all 0.15s; flex-shrink: 0; }
.yzs-picker__close:hover { background: #ef4444; color: white; }
.yzs-picker__section { margin-bottom: 14px; }
.yzs-picker__section-title { font-size: 0.82rem; font-weight: 700; color: #888; margin-bottom: 8px; padding-bottom: 4px; border-bottom: 1.5px solid #2a2a3e; }
.yzs-picker__section-cards { display: flex; flex-wrap: wrap; gap: 8px; min-height: 54px; padding: 6px; border-radius: 8px; background: #16162a; align-items: flex-start; }
.yzs-picker__empty { width: 100%; text-align: center; color: #555; font-size: 0.85rem; padding: 8px 0; user-select: none; }
.yzs-card-back { width: 64px; height: 90px; border-radius: 6px; background: linear-gradient(135deg, #1a3a6b, #0d2240); border: 2px solid #2a5aaa; cursor: pointer; transition: all 0.15s; position: relative; overflow: hidden; flex-shrink: 0; }
.yzs-card-back::after { content: ''; position: absolute; inset: 3px; border-radius: 3px; border: 1px solid rgba(255,255,255,0.1); background: repeating-linear-gradient(45deg, transparent, transparent 2px, rgba(255,255,255,0.03) 2px, rgba(255,255,255,0.03) 4px); }
.yzs-card-back:hover { border-color: #4a8aee; transform: translateY(-3px); box-shadow: 0 4px 12px rgba(42,90,170,0.3); }
.yzs-card-back--selected { border-color: #f59e0b; background: linear-gradient(135deg, #5a3a0b, #3a2000); box-shadow: 0 0 14px rgba(245,158,11,0.5); transform: translateY(-4px); }
.yzs-card-real { display: flex; flex-direction: column; align-items: center; justify-content: center; width: 64px; height: 90px; padding: 4px; border-radius: 6px; background: #fefce8; border: 2px solid #d4c8a0; cursor: pointer; transition: all 0.15s; flex-shrink: 0; gap: 2px; }
.yzs-card-real:hover { border-color: #2563eb; transform: translateY(-3px); box-shadow: 0 4px 12px rgba(37,99,235,0.25); }
.yzs-card-real--selected { border-color: #f59e0b; background: #fef3c7; box-shadow: 0 0 14px rgba(245,158,11,0.5); transform: translateY(-4px); }
.yzs-card-real--judge { border-color: #a78bfa; background: #f5f3ff; }
.yzs-card-suit { font-size: 1rem; line-height: 1; }
.yzs-card-label { font-size: 0.7rem; font-weight: 700; color: #333; text-align: center; line-height: 1.15; word-break: break-all; }
.yzs-picker__actions { display: flex; gap: 12px; justify-content: center; margin-top: 16px; padding-top: 14px; border-top: 1px solid #2a2a3e; }
.yzs-picker__btn { padding: 10px 28px; border: none; border-radius: 10px; font-size: 0.95rem; font-weight: 600; cursor: pointer; transition: all 0.2s; }
.yzs-picker__btn:disabled { opacity: 0.35; cursor: not-allowed; }
.yzs-picker__btn--primary { background: #3b82f6; color: white; }
.yzs-picker__btn--primary:hover:not(:disabled) { background: #1d4ed8; transform: translateY(-1px); box-shadow: 0 4px 12px rgba(37,99,235,0.3); }
.yzs-picker__btn--secondary { background: #2a2a3e; color: #888; }
.yzs-picker__btn--secondary:hover { background: #3a3a4e; }
.yzs-picker-fade-enter-active, .yzs-picker-fade-leave-active { transition: opacity 0.25s; }
.yzs-picker-fade-enter-from, .yzs-picker-fade-leave-to { opacity: 0; }
</style>
