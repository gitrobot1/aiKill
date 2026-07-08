<template>
  <div class="login">
    <div class="login-card">
      <h1 class="login-title">AI 杀</h1>
      <p class="login-subtitle">三国杀</p>
      <input
        v-model="name"
        type="text"
        placeholder="输入你的昵称"
        class="login-input"
        maxlength="8"
        @keyup.enter="doLogin"
      />
      <button class="login-btn" @click="doLogin" :disabled="!name.trim()">
        进入游戏
      </button>
      <p v-if="savedName" class="login-hint">
        上次登录：{{ savedName }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useWebSocket } from '../composables/useWebSocket'

const router = useRouter()
const ws = useWebSocket()

const name = ref('')
const savedName = ref('')

onMounted(() => {
  try {
    const data = JSON.parse(localStorage.getItem('aikill_user') || '{}')
    savedName.value = data.name || ''
    name.value = data.name || ''
  } catch { /* ignore */ }
})

function doLogin() {
  const n = name.value.trim()
  if (!n) return
  localStorage.setItem('aikill_user', JSON.stringify({ name: n, lastLogin: Date.now() }))
  ws.connect()
  router.push({ name: 'lobby' })
}
</script>

<style scoped>
.login {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
}
.login-card {
  text-align: center;
  max-width: 360px;
  width: 90%;
}
.login-title {
  font-size: 3.5rem;
  font-weight: bold;
  background: linear-gradient(135deg, #f0c27b, #e74c3c);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  letter-spacing: 10px;
  margin-bottom: 0.3rem;
}
.login-subtitle {
  color: #8b7355;
  font-size: 1rem;
  letter-spacing: 6px;
  margin-bottom: 2rem;
}
.login-input {
  width: 100%;
  padding: 0.85rem 1.2rem;
  border: 2px solid #d4c5a9;
  border-radius: 10px;
  background: #fff;
  color: #3d3226;
  font-size: 1.1rem;
  text-align: center;
  outline: none;
  transition: border-color 0.3s;
  box-sizing: border-box;
  margin-bottom: 1rem;
}
.login-input:focus { border-color: #c8963e; }
.login-btn {
  width: 100%;
  padding: 0.85rem;
  border: none;
  border-radius: 10px;
  background: linear-gradient(135deg, #c0392b, #a93226);
  color: white;
  font-size: 1.1rem;
  font-weight: bold;
  cursor: pointer;
  transition: all 0.3s;
}
.login-btn:hover:not(:disabled) { background: linear-gradient(135deg, #e74c3c, #c0392b); }
.login-btn:disabled { opacity: 0.5; cursor: not-allowed; }
.login-hint { color: #999; font-size: 0.8rem; margin-top: 1rem; }
</style>
