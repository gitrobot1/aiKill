<script setup lang="ts">
import { computed } from 'vue'
import YzsCardView from './YzsCardView.vue'
import SeatIndicator from '../doudizhu/SeatIndicator.vue'
import { useYzsGameSimpleInject } from '../../composables/yuzhousha/useYzsGameSimple'
import { judgeAreaCards, judgeCardShortName, visibleMarks } from '../../composables/yuzhousha/playerCardHelpers'
import { suitColor, suitSymbol } from '../../constants/games'

const g = useYzsGameSimpleInject()
const {
  canInteract,
  equipTagLabel,
  equipTagTitle,
  handLayoutStyle,
  isDealing,
  isFinished,
  isMyDiscard,
  isMyTurn,
  myHand,
  myPlayer,
  mySeat,
  selectedDiscardIds,
  selectedId,
  selectCard,
  weaponRange,
  state,
  tiesuoMode,
  tiesuoTargets,
  handleSeatTarget,
} = g

// ===== mock 字段 =====
const enteringDrawCardIds: string[] = []
const hitFlashSeat = -1
const blockFlashSeat = -1
const isResponse = false
const isMyResponse = false
const secondsLeft = 0
const showSeatTimer = (_s: number) => false
const myCharacterSkills: any[] = []
const isSkillActivatable = (_s: any) => false

// ===== 铁索 =====
const isSelfTiesuoTargetable = computed(
  () => tiesuoMode.value && !!myPlayer.value && (myPlayer.value.hp ?? 0) > 0,
)
const isSelfTiesuoSelected = computed(
  () => tiesuoMode.value && tiesuoTargets.value.includes(mySeat.value),
)
const isSelfChained = computed(
  () => !!myPlayer.value?.skill_counters?.chained,
)
function onSelfSeatClick() {
  if (isSelfTiesuoTargetable.value) {
    handleSeatTarget(mySeat.value)
  }
}
</script>

<template>
      <div class="ddz__bottom-zone yzs__bottom-zone">
        <div class="ddz__hand yzs__hand-row">
          <div
            :ref="(el) => { g.handAreaRef.value = el as HTMLElement | null }"
            class="hand-cards yzs__hand-cards"
            :class="{ 'hand-cards--dealing': isDealing }"
            :style="handLayoutStyle"
          >
            <div class="hand-cards__row">
              <div
                v-for="card in myHand"
                :key="card.id"
                class="hand-cards__slot"
                :class="{ 'yzs__hand-slot--draw-enter': enteringDrawCardIds.includes(card.id) }"
              >
                <YzsCardView
                  :card="card"
                  :selected="isMyDiscard ? selectedDiscardIds.includes(card.id) : selectedId === card.id"
                  :disabled="!canInteract"
                  :plays-as-sha="false"
                  :plays-as-shan="false"
                  @click="selectCard(card.id)"
                />
              </div>
            </div>
          </div>

          <div class="ddz__hand-side yzs__hand-side">
            <div class="ddz__seat-stack ddz__seat-stack--self">
              <SeatIndicator
                placement="top"
                :show-timer="showSeatTimer(mySeat)"
                :seconds="secondsLeft"
              />
            </div>

            <!-- 自己竖长头像卡片 -->
            <div class="yzs__hero-card-wrapper">
              <div
                class="yzs__hero-card yzs__hero-card--self"
                :class="{
                  'yzs__hero-card--active': (isMyTurn || isMyDiscard) && !isFinished && !isResponse,
                  'yzs__seat--hit': hitFlashSeat === mySeat,
                  'yzs__seat--block': blockFlashSeat === mySeat,
                  'yzs__hero-card--tiesuo-targetable': isSelfTiesuoTargetable,
                  'yzs__hero-card--tiesuo-selected': isSelfTiesuoSelected,
                  'yzs__hero-card--chained': isSelfChained,
                  'yzs__hero-card--dead': (myPlayer?.hp ?? 0) <= 0,
                }"
                :data-seat="mySeat"
                @click="onSelfSeatClick"
              >
                <div class="yzs__hero-left">
                  <div class="yzs__hero-hp-col">
                    <span v-for="i in (myPlayer?.max_hp ?? 0)" :key="i" class="yzs__hp-dot" :class="{ 'yzs__hp-dot--lost': i > (myPlayer?.hp ?? 0) }" />
                  </div>
                  <span v-if="myPlayer" class="yzs__hero-hand-tag">{{ myHand.length }}</span>
                </div>

                <div class="yzs__hero-right">
                  <div class="yzs__hero-name-btn yzs__hero-name-btn--self">
                    <span>{{ myPlayer?.character.name }}</span>
                  </div>

                  <div class="yzs__hero-equips">
                    <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!myPlayer?.weapon }" :title="myPlayer?.weapon ? equipTagTitle(myPlayer.weapon) : '武器'">
                      <template v-if="myPlayer?.weapon">
                        <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(myPlayer.weapon.suit)}`">{{ suitSymbol(myPlayer.weapon.suit) }}</span>
                        <span class="yzs__equip-name">{{ equipTagLabel(myPlayer.weapon) }}</span>
                        <span class="yzs__equip-range">{{ weaponRange(myPlayer.weapon.kind) }}</span>
                      </template>
                      <template v-else>
                        <span class="yzs__equip-placeholder">武器</span>
                      </template>
                    </div>
                    <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!myPlayer?.armor }" :title="myPlayer?.armor ? equipTagTitle(myPlayer.armor) : '防具'">
                      <template v-if="myPlayer?.armor">
                        <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(myPlayer.armor.suit)}`">{{ suitSymbol(myPlayer.armor.suit) }}</span>
                        <span class="yzs__equip-name">{{ equipTagLabel(myPlayer.armor) }}</span>
                      </template>
                      <template v-else>
                        <span class="yzs__equip-placeholder">防具</span>
                      </template>
                    </div>
                    <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!myPlayer?.plus_horse }" :title="myPlayer?.plus_horse ? equipTagTitle(myPlayer.plus_horse) : '+1马'">
                      <template v-if="myPlayer?.plus_horse">
                        <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(myPlayer.plus_horse.suit)}`">{{ suitSymbol(myPlayer.plus_horse.suit) }}</span>
                        <span class="yzs__equip-name">+1马</span>
                      </template>
                      <template v-else>
                        <span class="yzs__equip-placeholder">+1马</span>
                      </template>
                    </div>
                    <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!myPlayer?.minus_horse }" :title="myPlayer?.minus_horse ? equipTagTitle(myPlayer.minus_horse) : '-1马'">
                      <template v-if="myPlayer?.minus_horse">
                        <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(myPlayer.minus_horse.suit)}`">{{ suitSymbol(myPlayer.minus_horse.suit) }}</span>
                        <span class="yzs__equip-name">-1马</span>
                      </template>
                      <template v-else>
                        <span class="yzs__equip-placeholder">-1马</span>
                      </template>
                    </div>
                  </div>
                </div>
              </div>

              <div class="yzs__hero-status-bar">
                <div class="yzs__status-judge-side">
                  <span v-for="judge in judgeAreaCards(myPlayer)" :key="judge.id" class="yzs__judge-tag">{{ judgeCardShortName(judge.kind) }}</span>
                </div>
                <div class="yzs__status-mark-side">
                  <span
                    v-for="mark in visibleMarks(myPlayer)"
                    :key="mark.name"
                    class="yzs__equip-tag yzs__equip-tag--mark"
                  >
                    {{ mark.name }}{{ mark.count }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
</template>
