<template>
  <!-- 竖长角色卡片（参考 yzs__hero-card）：左血量竖排 + 右武将名/装备 -->
  <div
    class="player-area"
    :class="{
      'is-current': player.seat === gameStore.gameState?.turn_seat,
      'is-dead': !player.alive,
      'is-targetable': targetable,
      'is-targeted': targeted,
      'is-chained': player.chained,
    }"
    @click="$emit('click')"
  >
    <!-- 左侧：血量竖排 + 手牌数 -->
    <div class="pa-left">
      <div class="pa-hp-col">
        <span
          v-for="i in player.max_hp" :key="i"
          class="hp-dot" :class="{ lost: i > player.hp }"
        />
      </div>
      <span class="pa-hand-tag">{{ player.hand_count }}</span>
    </div>

    <!-- 右侧：武将名 + 装备区 -->
    <div class="pa-right">
      <!-- 武将名 -->
      <div class="pa-name">{{ player.name }}</div>

      <!-- 装备区（4行固定占位） -->
      <div class="pa-equips">
        <div class="equip-line" :class="{ filled: !!player.equip_weapon }" :title="player.equip_weapon || '武器'">
          <span v-if="player.equip_weapon" class="equip-name">{{ player.equip_weapon }}</span>
          <span v-else class="equip-placeholder">武器</span>
        </div>
        <div class="equip-line" :class="{ filled: !!player.equip_armor }" :title="player.equip_armor || '防具'">
          <span v-if="player.equip_armor" class="equip-name">{{ player.equip_armor }}</span>
          <span v-else class="equip-placeholder">防具</span>
        </div>
        <div class="equip-line" :class="{ filled: !!player.equip_plus_horse }" :title="player.equip_plus_horse || '+1马'">
          <span v-if="player.equip_plus_horse" class="equip-name">{{ player.equip_plus_horse }}</span>
          <span v-else class="equip-placeholder">+1马</span>
        </div>
        <div class="equip-line" :class="{ filled: !!player.equip_minus_horse }" :title="player.equip_minus_horse || '-1马'">
          <span v-if="player.equip_minus_horse" class="equip-name">{{ player.equip_minus_horse }}</span>
          <span v-else class="equip-placeholder">-1马</span>
        </div>
      </div>
    </div>

    <!-- 状态标记 -->
    <div class="pa-status" v-if="player.chained || player.turned_over">
      <span v-if="player.chained" class="status-tag chain">⛓</span>
      <span v-if="player.turned_over" class="status-tag turned">翻面</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useGameStore } from '../stores/gameStore'
import type { PlayerSnapshot } from '../types/game'

defineProps<{
  player: PlayerSnapshot
  targetable?: boolean
  targeted?: boolean
}>()

defineEmits<{ click: [] }>()

const gameStore = useGameStore()
</script>

<style scoped>
/* ===== 竖长角色卡片（参考 yzs__hero-card） ===== */
.player-area {
  position: relative;
  display: flex;
  flex-direction: row;
  gap: 4px;
  width: 130px;
  height: 165px;
  padding: 6px;
  background: #fff;
  border: 2px solid #e5e7eb;
  border-radius: 10px;
  box-shadow: 0 1px 4px rgba(0,0,0,0.06);
  transition: border-color 0.2s, box-shadow 0.2s, transform 0.15s;
  cursor: default;
}

/* 当前回合高亮 */
.player-area.is-current {
  border-color: #f59e0b;
  box-shadow: 0 0 8px rgba(245, 158, 11, 0.2);
}

/* 死亡灰显 */
.player-area.is-dead {
  opacity: 0.5;
  filter: grayscale(0.4);
  pointer-events: none;
}

/* 可选目标 */
.player-area.is-targetable {
  cursor: pointer;
  border-color: #3b82f6;
}
.player-area.is-targetable:hover {
  border-color: #2563eb;
  box-shadow: 0 0 0 2px rgba(37, 99, 235, 0.15);
  transform: translateY(-2px);
}

/* 已选中目标 */
.player-area.is-targeted {
  border-color: #dc2626;
  box-shadow: 0 0 0 3px rgba(220, 38, 38, 0.25);
  background: linear-gradient(135deg, rgba(254, 202, 202, 0.15), rgba(252, 165, 165, 0.1));
}

/* 铁索连环 */
.player-area.is-chained {
  border-color: #374151;
  box-shadow: 0 0 0 2px rgba(55, 65, 81, 0.2);
}

/* ===== 左侧：血量 + 手牌数 ===== */
.pa-left {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: space-between;
  width: 16px;
  flex-shrink: 0;
  padding: 2px 0;
}

.pa-hp-col {
  display: flex;
  flex-direction: column;
  gap: 3px;
  align-items: center;
}

.hp-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #dc2626;
  transition: background 0.2s;
}

.hp-dot.lost {
  background: #d1d5db;
}

.pa-hand-tag {
  font-size: 0.65rem;
  font-weight: 700;
  color: #6b7280;
  background: #f3f4f6;
  border-radius: 4px;
  padding: 1px 4px;
  min-width: 16px;
  text-align: center;
}

/* ===== 右侧：武将名 + 装备 ===== */
.pa-right {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.pa-name {
  font-size: 0.8rem;
  font-weight: 700;
  color: #1f2937;
  text-align: center;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  padding: 2px 0;
  border-bottom: 1px solid #f3f4f6;
}

.pa-equips {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
}

.equip-line {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2px 4px;
  border-radius: 4px;
  background: #f9fafb;
  min-height: 18px;
}

.equip-line.filled {
  background: rgba(245, 158, 11, 0.08);
  border: 1px solid rgba(245, 158, 11, 0.2);
}

.equip-name {
  font-size: 0.62rem;
  font-weight: 600;
  color: #374151;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.equip-placeholder {
  font-size: 0.58rem;
  color: #cbd5e1;
}

/* ===== 状态标记 ===== */
.pa-status {
  position: absolute;
  top: 2px;
  right: 4px;
  display: flex;
  gap: 2px;
}

.status-tag {
  font-size: 0.55rem;
  padding: 1px 4px;
  border-radius: 3px;
  font-weight: 600;
}
.status-tag.chain {
  color: #6b21a8;
  font-size: 10px;
  padding: 0;
}
.status-tag.turned {
  background: #dc2626;
  color: white;
}
</style>
