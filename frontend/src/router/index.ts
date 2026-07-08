import { createRouter, createWebHashHistory } from 'vue-router'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/test', name: 'noname-test', component: () => import('../views/NonameTest.vue') },
    { path: '/', name: 'login', component: () => import('../views/LoginView.vue') },
    { path: '/lobby', name: 'lobby', component: () => import('../views/LobbyView.vue') },
    { path: '/game/solo/:mode', name: 'game-solo', component: () => import('../views/GameView.vue') },
    { path: '/game/online/:mode', name: 'game-online', component: () => import('../views/GameView.vue') },
    { path: '/codex/:type', name: 'codex', component: () => import('../views/LoginView.vue') },
  ],
})

export default router
