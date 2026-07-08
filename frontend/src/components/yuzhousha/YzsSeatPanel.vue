<script setup lang="ts">
import { computed } from 'vue'
import SeatIndicator from '../doudizhu/SeatIndicator.vue'
import { useYzsGameSimpleInject } from '../../composables/yuzhousha/useYzsGameSimple'
import { suitColor, suitSymbol } from '../../constants/games'

const props = withDefaults(
  defineProps<{
    seat: number
    placement: 'left' | 'right' | 'top'
    isTeammate?: boolean
    seatRole?: 'protect' | 'mark' | 'landlord' | 'farmer' | 'commander' | 'forward'
    stackClass?: string
  }>(),
  { isTeammate: false, stackClass: '' },
)

const {
  state,
  seatAt,
  seatPanelClass,
  isSeatTargetable,
  onTargetSeat,
  handleSeatTarget,
  tiesuoMode,
  tiesuoTargets,
  equippedCards,
  equipTagTitle,
  equipTagLabel,
  weaponRange,
} = useYzsGameSimpleInject()

// mock
const isFangtianTargetable = (_seat: number) => false
const showSeatTimer = (_seat: number) => false
const secondsLeft = 0
const visibleMarks = (_player: any) => [] as { name: string; count: number }[]
const judgeCardShortName = (_kind: string) => ''
const judgeAreaCards = (_player: any) => [] as any[]
const showSeatSkillPanels = (_seat: number) => false

const player = computed(() => seatAt(props.seat))

const isTiesuoTargetable = computed(
  () => tiesuoMode.value && !!player.value && (player.value.hp ?? 0) > 0,
)
const isTiesuoSelected = computed(
  () => tiesuoMode.value && tiesuoTargets.value.includes(props.seat),
)
const isChained = computed(
  () => !!player.value?.skill_counters?.chained,
)
const isFangtianSelected = computed(() => false)

const isTuxiTargetable = computed(() => false)
const isTuxiSelected = computed(() => false)

function onSeatClick() {
  if (isTiesuoTargetable.value) {
    handleSeatTarget(props.seat)
    return
  }
  if (isSeatTargetable(props.seat)) {
    onTargetSeat(props.seat)
  }
}

const roleBadge = computed(() => {
  if (props.isTeammate) return '友'
  return player.value?.character.name?.slice(0, 1) ?? '敌'
})

function identityLabel(_identity?: string) {
  return ''
}
</script>

<template>
  <div class="ddz__seat-stack" :class="stackClass">
    <div
      class="yzs__hero-card"
      :class="[
        `yzs__hero-card--${placement}`,
        seatPanelClass(seat, isTeammate, seatRole),
        { 'yzs__hero-card--targetable': isSeatTargetable(seat) },
        { 'yzs__hero-card--tiesuo-targetable': isTiesuoTargetable },
        { 'yzs__hero-card--tiesuo-selected': isTiesuoSelected },
        { 'yzs__hero-card--fangtian-targetable': isFangtianTargetable(props.seat) },
        { 'yzs__hero-card--fangtian-selected': isFangtianSelected },
        { 'yzs__hero-card--tuxi-targetable': isTuxiTargetable },
        { 'yzs__hero-card--tuxi-selected': isTuxiSelected },
        { 'yzs__hero-card--chained': isChained },
        { 'yzs__hero-card--dead': (player?.hp ?? 0) <= 0 },
      ]"
      :data-seat="seat"
      @click="onSeatClick"
    >
      <div class="yzs__hero-left">
        <div class="yzs__hero-hp-col">
          <span v-for="i in (player?.max_hp ?? 0)" :key="i" class="yzs__hp-dot" :class="{ 'yzs__hp-dot--lost': i > (player?.hp ?? 0) }" />
        </div>
        <span v-if="player" class="yzs__hero-hand-tag">{{ player.hand_count ?? 0 }}</span>
      </div>

      <div class="yzs__hero-right">
        <div class="yzs__hero-name-btn yzs__hero-name-btn--self">
          <span>{{ player?.character.name }}</span>
        </div>

        <div class="yzs__hero-equips">
          <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!player?.weapon }" :title="player?.weapon ? equipTagTitle(player.weapon) : '武器'">
            <template v-if="player?.weapon">
              <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(player.weapon.suit)}`">{{ suitSymbol(player.weapon.suit) }}</span>
              <span class="yzs__equip-name">{{ equipTagLabel(player.weapon) }}</span>
              <span class="yzs__equip-range">{{ weaponRange(player.weapon.kind) }}</span>
            </template>
            <template v-else>
              <span class="yzs__equip-placeholder">武器</span>
            </template>
          </div>
          <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!player?.armor }" :title="player?.armor ? equipTagTitle(player.armor) : '防具'">
            <template v-if="player?.armor">
              <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(player.armor.suit)}`">{{ suitSymbol(player.armor.suit) }}</span>
              <span class="yzs__equip-name">{{ equipTagLabel(player.armor) }}</span>
            </template>
            <template v-else>
              <span class="yzs__equip-placeholder">防具</span>
            </template>
          </div>
          <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!player?.plus_horse }" :title="player?.plus_horse ? equipTagTitle(player.plus_horse) : '+1马'">
            <template v-if="player?.plus_horse">
              <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(player.plus_horse.suit)}`">{{ suitSymbol(player.plus_horse.suit) }}</span>
              <span class="yzs__equip-name">+1马</span>
            </template>
            <template v-else>
              <span class="yzs__equip-placeholder">+1马</span>
            </template>
          </div>
          <div class="yzs__equip-line" :class="{ 'yzs__equip-line--filled': !!player?.minus_horse }" :title="player?.minus_horse ? equipTagTitle(player.minus_horse) : '-1马'">
            <template v-if="player?.minus_horse">
              <span class="yzs__equip-suit" :class="`yzs__equip-suit--${suitColor(player.minus_horse.suit)}`">{{ suitSymbol(player.minus_horse.suit) }}</span>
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
        <span v-for="judge in judgeAreaCards(player)" :key="judge.id" class="yzs__judge-tag">{{ judgeCardShortName(judge.kind) }}</span>
      </div>
      <div class="yzs__status-mark-side">
        <span
          v-for="mark in visibleMarks(player)"
          :key="mark.name"
          class="yzs__equip-tag yzs__equip-tag--mark"
        >
          {{ mark.name }}{{ mark.count }}
        </span>
      </div>
    </div>

    <SeatIndicator
      :placement="placement"
      :show-timer="showSeatTimer(seat)"
      :seconds="secondsLeft"
    />
  </div>
</template>
