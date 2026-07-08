<script setup lang="ts">
import { ref, computed } from 'vue'
import type { YzsCharacter } from '@/types/yuzhousha'
import { YZS_KINGDOM_LABELS } from '@/types/yuzhousha'

const props = defineProps<{
  visible: boolean
  characters: YzsCharacter[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
  (e: 'select', char: YzsCharacter): void
}>()

const search = ref('')

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return props.characters
  return props.characters.filter(c =>
    c.name.toLowerCase().includes(q) ||
    c.id.toLowerCase().includes(q) ||
    (c.kingdom && YZS_KINGDOM_LABELS[c.kingdom]?.includes(q)),
  )
})

function selectChar(c: YzsCharacter) {
  emit('select', c)
  close()
}

function close() {
  search.value = ''
  emit('update:visible', false)
}
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="tch-overlay" @click.self="close">
      <div class="tch-panel">
        <div class="tch-header">
          <span>选择武将</span>
          <button class="tch-close" @click="close">✕</button>
        </div>

        <!-- 搜索 -->
        <input
          v-model="search"
          class="tch-search"
          placeholder="搜索武将名称、势力..."
          autofocus
        />

        <!-- 武将列表 -->
        <div class="tch-list">
          <div
            v-for="c in filtered"
            :key="c.id"
            class="tch-item"
            @click="selectChar(c)"
          >
            <div class="tch-item-left">
              <span class="tch-item-name">{{ c.name }}</span>
              <span class="tch-item-meta">
                <span v-if="c.kingdom" class="tch-kingdom" :class="'tch-kingdom--' + c.kingdom">
                  {{ YZS_KINGDOM_LABELS[c.kingdom] ?? c.kingdom }}
                </span>
                <span class="tch-hp">{{ c.max_hp }}血</span>
                <span v-if="c.gender" class="tch-gender">{{ c.gender === 'male' ? '♂' : '♀' }}</span>
              </span>
              <span v-if="c.skills?.length" class="tch-skills">
                <span v-for="sk in c.skills" :key="sk.id" class="tch-skill-tag">{{ sk.name }}</span>
              </span>
            </div>
          </div>
          <div v-if="filtered.length === 0" class="tch-empty">无匹配武将</div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.tch-overlay {
  position: fixed; inset: 0; z-index: 2001;
  background: rgba(0,0,0,.35); display: flex; align-items: center; justify-content: center;
}
.tch-panel {
  background: var(--color-surface); border: 1px solid var(--color-border);
  border-radius: 12px; padding: 20px 24px; width: 400px; max-height: 560px;
  display: flex; flex-direction: column; color: var(--color-text);
  box-shadow: var(--shadow-lg);
}
.tch-header {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 12px; font-size: 15px; font-weight: 600;
}
.tch-close {
  background: none; border: none; color: var(--color-text-muted); font-size: 16px; cursor: pointer;
}
.tch-search {
  padding: 8px 12px; border-radius: 8px; margin-bottom: 12px;
  background: var(--color-surface-soft); border: 1px solid var(--color-border);
  color: var(--color-text); font-size: 13px; outline: none;
}
.tch-search:focus { border-color: var(--color-accent); }
.tch-list {
  flex: 1; overflow-y: auto; display: flex; flex-direction: column; gap: 4px;
}
.tch-item {
  padding: 10px 12px; border-radius: 8px; cursor: pointer;
  border: 1px solid var(--color-border); background: var(--color-surface-soft);
  transition: .15s; display: flex; align-items: center;
}
.tch-item:hover { border-color: var(--color-accent); background: var(--color-accent-soft); }
.tch-item-left { display: flex; flex-direction: column; gap: 3px; }
.tch-item-name { font-size: 14px; font-weight: 600; }
.tch-item-meta { display: flex; align-items: center; gap: 6px; font-size: 12px; }
.tch-kingdom { padding: 1px 5px; border-radius: 3px; font-size: 11px; }
.tch-kingdom--shu { background: #fef3c7; color: #92400e; }
.tch-kingdom--wei { background: #dbeafe; color: #1e40af; }
.tch-kingdom--wu { background: #d1fae5; color: #065f46; }
.tch-kingdom--qun { background: #fef3c7; color: #92400e; }
.tch-kingdom--shen { background: #fce7f3; color: #9d174d; }
.tch-hp { color: var(--color-error); }
.tch-gender { color: var(--color-text-muted); }
.tch-skills { display: flex; flex-wrap: wrap; gap: 3px; margin-top: 2px; }
.tch-skill-tag {
  padding: 1px 6px; border-radius: 3px; font-size: 10px;
  background: var(--color-surface-muted); color: var(--color-text-muted);
}
.tch-empty {
  text-align: center; color: var(--color-text-muted); padding: 20px; font-size: 13px;
}
</style>
