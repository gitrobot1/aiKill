<template>
  <div class="game-table" v-if="gameStore.gameState">
    <PhaseBanner />

    <!-- 桌面主体：顶部对手 + 中间区 -->
    <div class="table-body">
      <!-- 顶部对手行 -->
      <div class="top-opponents">
        <PlayerArea
          v-for="p in topPlayers" :key="p.id"
          :player="p"
          :targetable="isTargetable(p.id)"
          :targeted="gameStore.selectedTarget === p.id"
          @click="onClickTarget(p)"
        />
      </div>

      <!-- 中间：左对手 + 中心区 + 右对手 -->
      <div class="middle-area">
        <div class="side-left">
          <PlayerArea
            v-for="p in leftPlayers" :key="p.id"
            :player="p"
            :targetable="isTargetable(p.id)"
            :targeted="gameStore.selectedTarget === p.id"
            @click="onClickTarget(p)"
          />
        </div>

        <div class="center-zone">
          <!-- 牌堆 -->
          <div class="deck-info">
            <div class="deck-pile" title="摸牌堆">
              <div class="deck-card-icon">{{ gameStore.gameState.draw_count }}</div>
              <span>牌堆</span>
            </div>
            <div class="deck-pile discard" title="弃牌堆">
              <div class="deck-card-icon">{{ gameStore.gameState.discard_count }}</div>
              <span>弃牌</span>
            </div>
          </div>
        </div>

        <div class="side-right">
          <PlayerArea
            v-for="p in rightPlayers" :key="p.id"
            :player="p"
            :targetable="isTargetable(p.id)"
            :targeted="gameStore.selectedTarget === p.id"
            @click="onClickTarget(p)"
          />
        </div>
      </div>
    </div>

    <!-- 底部手牌区（固定高度 210px，参考 yzs 的 --ddz-bottom-height） -->
    <div class="bottom-zone" v-if="myPlayer">
      <!-- 自己的装备/信息条 -->
      <div class="my-info-bar">
        <div class="my-name">{{ myPlayer.name }}</div>
        <div class="my-hp">
          <span v-for="i in myPlayer.max_hp" :key="i" class="hp-dot" :class="{ lost: i > myPlayer.hp }">♥</span>
        </div>
        <div class="my-role" v-if="gameStore.gameState.my_role !== '未知'">{{ gameStore.gameState.my_role }}</div>
        <div class="my-equips">
          <span v-if="myPlayer.equip_weapon" class="equip-tag wep">⚔{{ myPlayer.equip_weapon }}</span>
          <span v-if="myPlayer.equip_armor" class="equip-tag arm">🛡{{ myPlayer.equip_armor }}</span>
          <span v-if="myPlayer.equip_plus_horse" class="equip-tag plus">+1</span>
          <span v-if="myPlayer.equip_minus_horse" class="equip-tag minus">-1</span>
        </div>
      </div>

      <!-- 手牌 -->
      <HandCards
        :cards="gameStore.myHand"
        :selected-ids="gameStore.selectedCards"
        @toggle="onToggleCard"
      />

      <!-- 操作栏：绝对定位，浮在手牌上方（DOM 在最后，确保可点击） -->
      <ActionBar @play="doPlayCard" @end="doEndPhase" @discard="doDiscard" />
    </div>

    <!-- 战报：脱离文档流，fixed 右侧 -->
    <GameLog />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '../stores/gameStore'
import { useGameActions } from '../composables/useGameActions'
import PlayerArea from './PlayerArea.vue'
import HandCards from './HandCards.vue'
import ActionBar from './ActionBar.vue'
import PhaseBanner from './PhaseBanner.vue'
import GameLog from './GameLog.vue'
import type { PlayerSnapshot } from '../types/game'

const gameStore = useGameStore()
const gameActions = useGameActions()

const myPlayer = computed(() =>
  gameStore.gameState?.players.find(p => p.id === gameStore.gameState?.my_id) ?? null
)

const mySeat = computed(() => myPlayer.value?.seat ?? -1)

// 按相对座位排列其他玩家
const otherPlayers = computed(() => {
  if (!gameStore.gameState || mySeat.value < 0) return []
  return gameStore.gameState.players
    .filter(p => p.id !== gameStore.gameState!.my_id)
    .sort((a, b) => {
      const distA = (a.seat - mySeat.value + 8) % 8
      const distB = (b.seat - mySeat.value + 8) % 8
      return distA - distB
    })
})

const topPlayers = computed(() => {
  const arr = otherPlayers.value
  if (arr.length <= 2) return arr
  if (arr.length <= 4) return arr.slice(0, Math.ceil(arr.length / 2))
  if (arr.length <= 5) return arr.slice(0, 3)
  return arr.slice(0, 4)
})
const leftPlayers = computed(() => {
  const arr = otherPlayers.value
  if (arr.length <= 3) return []
  if (arr.length <= 6) return arr.slice(topPlayers.value.length, topPlayers.value.length + 1)
  return arr.slice(topPlayers.value.length, topPlayers.value.length + 1)
})
const rightPlayers = computed(() => {
  const arr = otherPlayers.value
  if (arr.length <= 3) return arr.slice(topPlayers.value.length)
  if (arr.length <= 6) return arr.slice(topPlayers.value.length + leftPlayers.value.length)
  return arr.slice(topPlayers.value.length + leftPlayers.value.length, topPlayers.value.length + leftPlayers.value.length + 1)
})

const isTargetable = (playerId: number) => {
  // 最基本的检查：我的回合 + 出牌阶段 + 选了牌
  if (!gameStore.isMyTurn || !gameStore.isPlayPhase) return false
  if (gameStore.selectedCards.length === 0) return false
  // 不需要目标的牌不显示可选目标
  const cardId = gameStore.selectedCards[0]
  const card = gameStore.myHand.find(c => c.id === cardId)
  if (!card) return false
  const noTarget = /^(诸葛连弩|青釭剑|丈八蛇矛|贯石斧|青龙偃月刀|雌雄双股剑|寒冰剑|方天画戟|麒麟弓|八卦阵|仁王盾|的卢|绝影|爪黄飞电|骅骝|大宛|紫骍|赤兔|桃|酒|闪电|乐不思蜀|兵粮寸断|无中生有|桃园结义|南蛮入侵|万箭齐发|五谷丰登)$/
  return !noTarget.test(card.name)
}

const onClickTarget = (player: PlayerSnapshot) => {
  if (!isTargetable(player.id)) return
  gameStore.selectTarget(player.id)
}

const onToggleCard = (cardId: number) => {
  gameStore.toggleCard(cardId)
}

const doPlayCard = () => {
  gameActions.playCard()
}

const doEndPhase = () => {
  gameActions.endPlayPhase()
}

const doDiscard = () => {
  gameActions.discardCards()
}
</script>

<style scoped>
/* ===== 游戏桌面（参考 yzs__table-wrap） ===== */
.game-table {
  --bottom-height: 210px;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 0.4rem;
  position: relative;
  overflow: visible;
}

/* ===== 主体布局（上部可伸缩） ===== */
.table-body {
  flex: 1;
  display: grid;
  grid-template-rows: auto 1fr;
  gap: 0.5rem;
  min-height: 0;
}

/* ===== 顶部对手 ===== */
.top-opponents {
  display: flex;
  justify-content: center;
  gap: 8px;
  flex-wrap: wrap;
}

/* ===== 中间区域 ===== */
.middle-area {
  display: flex;
  gap: 8px;
  min-height: 0;
}

.side-left, .side-right {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 6px;
  width: 140px;
  flex-shrink: 0;
}

.center-zone {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* ===== 牌堆 ===== */
.deck-info {
  display: flex;
  gap: 2rem;
  align-items: center;
}

.deck-pile {
  text-align: center;
  color: #9ca3af;
  font-size: 0.75rem;
}

.deck-card-icon {
  width: 50px;
  height: 68px;
  background: linear-gradient(135deg, #e8dcc8, #d4c5a9);
  border: 2px solid #8b6914;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.4rem;
  font-weight: bold;
  color: #374151;
  margin-bottom: 0.2rem;
}

.deck-pile.discard .deck-card-icon {
  border-color: #6b4226;
}

/* ===== 底部手牌区（固定高度 210px） ===== */
.bottom-zone {
  position: relative;
  height: var(--bottom-height);
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  overflow: visible;
}

/* ===== 自己的信息条 ===== */
.my-info-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
  font-size: 0.78rem;
}

.my-name {
  font-weight: 700;
  color: #c8963e;
}

.my-hp {
  display: flex;
  gap: 2px;
}

.hp-dot {
  color: #dc2626;
  font-size: 0.75rem;
}

.hp-dot.lost {
  color: #d1d5db;
}

.my-role {
  font-size: 0.6rem;
  color: #6b7280;
  padding: 1px 6px;
  border: 1px solid #d1d5db;
  border-radius: 6px;
}

.my-equips {
  display: flex;
  gap: 3px;
}

.equip-tag {
  font-size: 0.6rem;
  padding: 1px 5px;
  border-radius: 4px;
  font-weight: 600;
}
.equip-tag.wep { background: rgba(217,119,6,0.14); color: #b45309; }
.equip-tag.arm { background: rgba(71,85,105,0.12); color: #334155; }
.equip-tag.plus { background: rgba(22,163,74,0.12); color: #166534; }
.equip-tag.minus { background: rgba(220,38,38,0.12); color: #991b1b; }
</style>
