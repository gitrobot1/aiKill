<template>
  <div class="login-panel">
    <div class="login-panel__glow" />
    <div class="login-panel__card">
      <div class="login-panel__tag">三国杀 · AI 对战</div>
      <h1 class="login-panel__title">AI 杀</h1>
      <p class="login-panel__desc">输入昵称，即刻开始</p>

      <input
        v-model="name"
        type="text"
        class="login-panel__input"
        placeholder="输入你的昵称"
        maxlength="8"
        @keyup.enter="doLogin"
      />

      <p v-if="error" class="login-panel__error">{{ error }}</p>

      <button class="login-panel__btn" :disabled="!name.trim()" @click="doLogin">
        进入游戏
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const name = ref('')
const error = ref('')

onMounted(() => {
  const saved = localStorage.getItem('aikill_user')
  if (saved) {
    try {
      const data = JSON.parse(saved)
      if (data.name) {
        router.replace('/lobby')
      }
    } catch { /* ignore */ }
  }
})

function doLogin() {
  const n = name.value.trim()
  if (!n) return
  if (n.length < 2) {
    error.value = '昵称至少2个字符'
    return
  }
  localStorage.setItem('aikill_user', JSON.stringify({ name: n }))
  router.push('/lobby')
}
</script>

<style scoped>
.login-panel {
  min-height: 100vh;
  display: grid;
  place-items: center;
  position: relative;
  background: #ffffff;
  overflow: hidden;
}

.login-panel__glow {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 600px;
  height: 600px;
  background: radial-gradient(circle, rgba(37, 99, 235, 0.06), transparent 70%);
  pointer-events: none;
}

.login-panel__card {
  position: relative;
  width: min(440px, 100%);
  padding: 32px;
  border-radius: 16px;
  border: 1px solid #e0e0e0;
  background: #ffffff;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.login-panel__tag {
  color: #2563eb;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.login-panel__title {
  font-size: 2rem;
  color: #1a1a1a;
  margin: 0;
  font-weight: 700;
}

.login-panel__desc {
  color: #666666;
  font-size: 15px;
  margin: 0;
}

.login-panel__input {
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid #e0e0e0;
  font-size: 16px;
  background: #ffffff;
  color: #1a1a1a;
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.login-panel__input:focus {
  outline: 2px solid rgba(37, 99, 235, 0.25);
  border-color: #2563eb;
}

.login-panel__error {
  color: #dc2626;
  font-size: 14px;
  margin: 0;
}

.login-panel__btn {
  padding: 14px 16px;
  border-radius: 10px;
  background: #2563eb;
  color: #ffffff;
  font-size: 16px;
  font-weight: 600;
  border: 0;
  cursor: pointer;
  transition: background 0.2s;
}

.login-panel__btn:hover:not(:disabled) {
  background: #1d4ed8;
}

.login-panel__btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
