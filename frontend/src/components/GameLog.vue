<template>
  <!-- 战报：fixed 右侧面板，可折叠（参考 YzsGameLog） -->
  <aside
    v-if="logs.length > 0"
    class="game-log"
    :class="{ 'game-log--collapsed': collapsed }"
  >
    <button
      type="button"
      class="game-log__toggle"
      @click="collapsed = !collapsed"
      :title="collapsed ? '展开战报' : '折叠战报'"
    >
      {{ collapsed ? '📋' : '📋 战报' }}
    </button>

    <div v-if="!collapsed" class="game-log__body">
      <div ref="listRef" class="game-log__list">
        <div
          v-for="(entry, idx) in reversedLogs"
          :key="idx"
          class="game-log__entry"
          :class="{ 'game-log__entry--turn': entry.startsWith('———') }"
        >
          <span class="game-log__idx">{{ logs.length - idx }}</span>
          <span class="game-log__msg">{{ entry }}</span>
        </div>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref, watch, nextTick } from 'vue'
import { useGameStore } from '../stores/gameStore'

const gameStore = useGameStore()
const collapsed = ref(false)
const listRef = ref<HTMLElement | null>(null)

const logs = computed(() => gameStore.gameState?.game_log || [])

// 倒序显示（最新在上）
const reversedLogs = computed(() => [...logs.value].reverse())

// 新条目时自动滚动
watch(() => logs.value.length, async () => {
  await nextTick()
  if (listRef.value) {
    listRef.value.scrollTop = listRef.value.scrollHeight
  }
})
</script>

<style scoped>
.game-log {
  position: fixed;
  right: 0;
  top: 60px;
  max-height: 45vh;
  width: 200px;
  z-index: 700;
  display: flex;
  flex-direction: column;
  background: rgba(255, 255, 255, 0.96);
  backdrop-filter: blur(8px);
  border-left: 1px solid #e5e7eb;
  border-bottom: 1px solid #e5e7eb;
  border-radius: 0 0 0 8px;
  box-shadow: -2px 0 12px rgba(0,0,0,0.06);
  transition: transform 0.25s ease, width 0.25s ease;
}

.game-log--collapsed {
  width: auto;
  right: 0;
}

.game-log__toggle {
  flex-shrink: 0;
  padding: 6px 12px;
  border: none;
  border-bottom: 1px solid #f0f0f0;
  background: #fafafa;
  color: #333;
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  text-align: left;
  transition: background 0.15s;
}

.game-log__toggle:hover {
  background: #f0f0f0;
}

.game-log--collapsed .game-log__toggle {
  padding: 6px 8px;
  border-radius: 0 0 0 6px;
  border-bottom: none;
  border-left: 1px solid #e5e7eb;
  border-bottom: 1px solid #e5e7eb;
}

.game-log__body {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.game-log__list {
  flex: 1;
  overflow-y: auto;
  padding: 6px 8px;
  display: flex;
  flex-direction: column;
}

.game-log__list::-webkit-scrollbar {
  width: 4px;
}
.game-log__list::-webkit-scrollbar-thumb {
  background: #ccc;
  border-radius: 2px;
}

.game-log__entry {
  display: flex;
  gap: 4px;
  padding: 3px 0;
  font-size: 0.72rem;
  line-height: 1.45;
  color: #374151;
  border-bottom: 1px solid #f3f4f6;
}

.game-log__entry--turn {
  color: #9ca3af;
  font-weight: 600;
  font-size: 0.65rem;
  border-bottom-color: #e5e7eb;
  padding: 5px 0 2px;
}

.game-log__idx {
  flex-shrink: 0;
  width: 18px;
  text-align: right;
  color: #cbd5e1;
  font-size: 0.6rem;
  font-variant-numeric: tabular-nums;
}

.game-log__msg {
  flex: 1;
  word-break: break-all;
}
</style>
