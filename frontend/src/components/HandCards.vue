<template>
  <div class="hand-cards">
    <TransitionGroup name="card-draw">
      <div
        v-for="card in cards"
        :key="card.id"
        class="card-slot"
        :class="[
          `card--${cardKind(card.name)}`,
          selectedIds.includes(card.id) ? 'card--selected' : '',
          card.suit.includes('♥') || card.suit.includes('♦') ? 'card--red' : 'card--black',
        ]"
        @click="$emit('toggle', card.id)"
      >
        <!-- 花色角标 -->
        <span class="card__corner">
          <span class="card__label">{{ cardNumber(card.number) }}</span>
          <span class="card__pip">{{ card.suit }}</span>
        </span>
        <!-- 牌名 -->
        <span class="card__kind">{{ card.name }}</span>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import type { CardInfo } from '../types/game'

defineProps<{ cards: CardInfo[]; selectedIds: number[] }>()
defineEmits<{ toggle: [cardId: number] }>()

const CARD_KIND_MAP: Record<string, string> = {
  '杀': 'sha', '闪': 'shan', '桃': 'tao', '酒': 'jiu',
  '诸葛连弩': 'weapon', '青釭剑': 'weapon', '丈八蛇矛': 'weapon',
  '贯石斧': 'weapon', '青龙偃月刀': 'weapon', '雌雄双股剑': 'weapon', '寒冰剑': 'weapon',
  '八卦阵': 'armor', '仁王盾': 'armor',
  '的卢': 'horse-plus', '绝影': 'horse-plus', '爪黄飞电': 'horse-plus', '骅骝': 'horse-plus',
  '大宛': 'horse-minus', '紫骍': 'horse-minus', '赤兔': 'horse-minus',
  '南蛮入侵': 'trick-aoe', '万箭齐发': 'trick-aoe',
}

function cardKind(name: string): string {
  return CARD_KIND_MAP[name] || 'trick'
}

function cardNumber(n: number): string {
  const map: Record<number, string> = { 1: 'A', 11: 'J', 12: 'Q', 13: 'K' }
  return map[n] || String(n)
}

function suitColor(suit: string): string {
  if (!suit) return 'black'
  return (suit.includes('♥') || suit.includes('♦')) ? 'red' : 'black'
}
</script>

<style scoped>
/* ===== 基础卡牌（参考 yzs-card） ===== */
.card-slot {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  justify-content: space-between;
  width: 60px;
  height: 84px;
  padding: 6px 8px 5px;
  border-radius: 9px;
  border: 1px solid rgba(15, 23, 42, 0.14);
  background: #fff;
  color: #0f172a;
  cursor: pointer;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.12);
  transition: transform 0.12s ease, box-shadow 0.12s ease, border-color 0.12s ease;
  text-align: left;
  flex-shrink: 0;
}

.card-slot:hover {
  transform: translateY(-6px);
  box-shadow: 0 6px 16px rgba(15, 23, 42, 0.2);
}

.card-slot.card--red {
  color: #dc2626;
}
.card-slot.card--black {
  color: #0f172a;
}

/* ===== 花色角标 ===== */
.card__corner {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  line-height: 1.05;
  gap: 1px;
}

.card__label {
  font-size: 16px;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.card__pip {
  font-size: 13px;
  line-height: 1;
}

/* ===== 牌名标签 ===== */
.card__kind {
  align-self: center;
  margin-top: auto;
  padding: 2px 6px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  line-height: 1.2;
  color: inherit;
  background: rgba(15, 23, 42, 0.06);
  white-space: nowrap;
}

/* ---- 牌种着色 ---- */
.card--sha  .card__kind { background: rgba(220,38,38,0.12); color: #991b1b; }   /* 杀-红 */
.card--shan .card__kind { background: rgba(37,99,235,0.12); color: #1e40af; }    /* 闪-蓝 */
.card--tao  .card__kind { background: rgba(22,163,74,0.12); color: #166534; }    /* 桃-绿 */
.card--jiu  .card__kind { background: rgba(245,158,11,0.16); color: #b45309; }   /* 酒-橙 */
.card--weapon .card__kind { background: rgba(126,58,22,0.12); color: #78350f; }  /* 武器-棕 */
.card--armor .card__kind { background: rgba(71,85,105,0.12); color: #334155; }   /* 防具-灰 */
.card--horse-plus .card__kind { background: rgba(22,163,74,0.12); color: #166534; }
.card--horse-minus .card__kind { background: rgba(220,38,38,0.12); color: #991b1b; }
.card--trick-aoe .card__kind { background: rgba(168,85,247,0.12); color: #7e22ce; }
.card--trick .card__kind { background: rgba(14,165,233,0.12); color: #0e7490; }  /* 锦囊-青 */

/* ===== 选中状态 ===== */
.card-slot.card--selected {
  transform: translateY(-14px);
  border-color: #2563eb;
  box-shadow: 0 0 0 2px rgba(37,99,235,0.3), 0 8px 24px rgba(37,99,235,0.2);
}

/* ===== 摸牌进入动画（参考 yzs-card-draw-in） ===== */
.card-draw-enter-active {
  animation: card-draw-in 0.34s ease-out both;
}

@keyframes card-draw-in {
  0%   { opacity: 0; transform: translateY(-28px) scale(0.96); }
  65%  { opacity: 1; transform: translateY(3px)  scale(1.01); }
  100% { opacity: 1; transform: translateY(0)    scale(1); }
}

.hand-cards {
  display: flex;
  gap: 0.25rem;
  flex-wrap: wrap;
  justify-content: center;
  align-items: flex-end;
}
</style>
