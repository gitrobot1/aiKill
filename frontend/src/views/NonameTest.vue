<template>
  <div class="noname-test">
    <div class="status-bar">
      <span>无名杀引擎: {{ engineStatus }}</span>
      <span>｜全局对象: {{ globalObjects }}</span>
    </div>
    <div class="game-area" ref="gameContainer">
      <!-- 无名杀会把 UI 渲染到这里 -->
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

const engineStatus = ref('加载中...')
const globalObjects = ref('检查中...')

onMounted(() => {
  // 等无名杀初始化完成
  const checkReady = () => {
    const w = window as any
    const objs: string[] = []
    if (typeof w.lib !== 'undefined') objs.push('lib')
    if (typeof w.game !== 'undefined') objs.push('game')
    if (typeof w.ui !== 'undefined') objs.push('ui')
    if (typeof w.get !== 'undefined') objs.push('get')
    if (typeof w._status !== 'undefined') objs.push('_status')

    if (objs.length >= 4) {
      engineStatus.value = '✅ 就绪'
      globalObjects.value = objs.join(', ')
      console.log('无名杀引擎就绪:', objs)
    } else {
      engineStatus.value = `等待中 (${objs.length}/5)`
      globalObjects.value = objs.join(', ') || '无'
      setTimeout(checkReady, 500)
    }
  }

  if ((window as any).__nonameReady) {
    checkReady()
  } else {
    window.addEventListener('noname-ready', () => checkReady())
    // 也尝试直接检查
    setTimeout(checkReady, 2000)
  }
})
</script>

<style scoped>
.noname-test {
  width: 100%;
  height: 100%;
  background: #1a1a2e;
}
.status-bar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
  padding: 8px 16px;
  background: rgba(0,0,0,0.8);
  color: #4caf50;
  font-size: 14px;
  font-family: monospace;
}
.game-area {
  width: 100%;
  height: 100%;
}
</style>
