<template>
  <main class="yzs-lobby">
    <header class="yzs-lobby__header">
      <h1>AI 杀</h1>
      <p class="yzs-lobby__subtitle">三国杀</p>
      <button class="yzs-lobby__logout" @click="doLogout">退出登录</button>
    </header>

    <!-- Tab 栏 -->
    <nav class="yzs-tabs">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="yzs-tabs__btn"
        :class="{ 'yzs-tabs__btn--active': activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        {{ tab.icon }} {{ tab.label }}
      </button>
    </nav>

    <!-- 人机 Tab -->
    <section v-if="activeTab === 'bot'" class="yzs-content">
      <div class="game-grid">
        <div
          v-for="mode in botModes"
          :key="mode.key"
          class="game-card"
          @click="startSolo(mode)"
        >
          <div class="game-card__header">
            <span class="game-card__tag">{{ mode.tag }}</span>
            <span class="game-card__players">{{ mode.players }}</span>
          </div>
          <h3 class="game-card__title">{{ mode.title }}</h3>
          <p class="game-card__desc">{{ mode.desc }}</p>
        </div>
      </div>
    </section>

    <!-- 联机 Tab -->
    <section v-if="activeTab === 'online'" class="yzs-content">
      <div class="game-grid">
        <div
          v-for="mode in onlineModes"
          :key="mode.key"
          class="game-card"
          @click="startOnline(mode)"
        >
          <div class="game-card__header">
            <span class="game-card__tag">{{ mode.tag }}</span>
            <span class="game-card__players">{{ mode.players }}</span>
          </div>
          <h3 class="game-card__title">{{ mode.title }}</h3>
          <p class="game-card__desc">{{ mode.desc }}</p>
        </div>
      </div>
    </section>

    <!-- 图鉴 Tab -->
    <section v-if="activeTab === 'codex'" class="yzs-content">
      <div class="game-grid">
        <div class="game-card game-card--codex" @click="openCodex('heroes')">
          <h3 class="game-card__title">🎭 武将图鉴</h3>
          <p class="game-card__desc">查看所有武将技能与属性</p>
        </div>
        <div class="game-card game-card--codex" @click="openCodex('cards')">
          <h3 class="game-card__title">🃏 卡牌图鉴</h3>
          <p class="game-card__desc">查看所有卡牌类型与效果</p>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const activeTab = ref('bot')

const tabs = [
  { key: 'bot', label: '人机', icon: '🤖' },
  { key: 'online', label: '联机', icon: '🎮' },
  { key: 'codex', label: '图鉴', icon: '📖' },
]

const botModes = [
  { key: '1v1', tag: '人机', title: '1v1 对战', desc: '与 AI 进行一对一决斗', players: '2人' },
  { key: 'identity5', tag: '人机', title: '5人身份局', desc: '1主1忠2反1内，AI 补齐', players: '5人' },
  { key: 'identity8', tag: '人机', title: '8人身份局', desc: '1主2忠4反1内，AI 补齐', players: '8人' },
  { key: '2v2', tag: '人机', title: '2v2 对战', desc: '2v2 组队对战，AI 补齐', players: '4人' },
]

const onlineModes = [
  { key: '1v1', tag: '联机', title: '1v1 真人对战', desc: '与好友一对一决斗', players: '2人' },
  { key: '2v2', tag: '联机', title: '十字阵 2v2', desc: '四人组队对战', players: '4人' },
  { key: '3p', tag: '联机', title: '杀上保下', desc: '三人特殊规则', players: '3人' },
  { key: '3v3', tag: '联机', title: '3v3 竞技', desc: '六人组队竞技', players: '6人' },
  { key: 'identity5', tag: '联机', title: '5人身份局', desc: '经典五人身份', players: '5人' },
  { key: 'identity8', tag: '联机', title: '8人身份局', desc: '经典八人身份', players: '8人' },
]

function startSolo(mode: { key: string }) {
  router.push(`/game/solo/${mode.key}`)
}

function startOnline(mode: { key: string }) {
  router.push(`/game/online/${mode.key}`)
}

function openCodex(type: string) {
  router.push(`/codex/${type}`)
}

function doLogout() {
  localStorage.removeItem('aikill_user')
  router.push('/')
}
</script>

<style scoped>
/* ===== 大厅容器 ===== */
.yzs-lobby {
  min-height: 100vh;
  background: #ffffff;
  padding-bottom: 40px;
}

.yzs-lobby__header {
  text-align: center;
  padding: 32px 24px 0;
  position: relative;
}

.yzs-lobby__header h1 {
  font-size: 2.2rem;
  color: #1a1a1a;
  margin: 0;
  font-weight: 700;
}

.yzs-lobby__subtitle {
  color: #666666;
  font-size: 15px;
  margin: 4px 0 0;
}

.yzs-lobby__logout {
  position: absolute;
  right: 24px;
  top: 32px;
  padding: 8px 16px;
  border-radius: 8px;
  border: 1px solid #e0e0e0;
  background: #ffffff;
  color: #666666;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.yzs-lobby__logout:hover {
  border-color: #dc2626;
  color: #dc2626;
}

/* ===== Tab 栏 ===== */
.yzs-tabs {
  display: flex;
  gap: 12px;
  padding: 0 24px;
  margin: 24px 0 20px;
  justify-content: center;
}

.yzs-tabs__btn {
  min-width: 120px;
  padding: 10px 20px;
  border: 2px solid #e0e0e0;
  border-radius: 10px;
  background: #ffffff;
  color: #666666;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.yzs-tabs__btn:hover {
  border-color: #2563eb;
  color: #2563eb;
}

.yzs-tabs__btn--active {
  border-color: #c0392b;
  background: #c0392b;
  color: #ffffff;
  box-shadow: 0 2px 8px rgba(192, 57, 43, 0.35);
}

/* ===== 内容区 ===== */
.yzs-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 0 24px;
}

/* ===== 模式卡片网格 ===== */
.game-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}

/* ===== 卡片 ===== */
.game-card {
  padding: 20px;
  border-radius: 14px;
  border: 1px solid #e0e0e0;
  background: #ffffff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06);
  cursor: pointer;
  transition: all 0.2s;
}

.game-card:hover {
  transform: translateY(-2px);
  border-color: #2563eb;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
}

.game-card--codex {
  border-color: #fcd34d;
  background: #fffbeb;
}

.game-card--codex:hover {
  border-color: #f59e0b;
}

.game-card__header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.game-card__tag {
  padding: 2px 10px;
  border-radius: 999px;
  background: #2563eb;
  color: #ffffff;
  font-size: 12px;
  font-weight: 600;
}

.game-card__players {
  font-size: 13px;
  color: #888888;
}

.game-card__title {
  font-size: 17px;
  color: #1a1a1a;
  margin: 0 0 4px;
  font-weight: 600;
}

.game-card__desc {
  font-size: 14px;
  color: #666666;
  margin: 0;
}
</style>
