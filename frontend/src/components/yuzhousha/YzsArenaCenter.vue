<script setup lang="ts">
import YzsCardView from './YzsCardView.vue'
import YzsStackedCards from './YzsStackedCards.vue'
import { useYzsGameSimpleInject } from '../../composables/yuzhousha/useYzsGameSimple'

defineProps<{
  centerClass?: string
}>()

const ctx = useYzsGameSimpleInject()
const {
  tableActionHint,
  isFinished,
  isDealing,
  centerHint,
  isMyDiscard,
  isMyPlay,
  isMyResponse,
  isMyPrepare,
  state,
  selectedId,
  canInteract,
  selectCard,
  displayedTableCards,
} = ctx
</script>

<template>
  <div class="yzs__middle" :class="centerClass">
    <div class="ddz__center uno__center-ring yzs__center-ring">
      <div class="ddz__center-stage uno__center-stage yzs__center-stage">
        <div class="yzs__center-hint-slot">
          <p v-if="tableActionHint" class="yzs__table-action">{{ tableActionHint }}</p>
          <p
            v-else-if="isFinished && !isDealing"
            class="yzs__center-hint yzs__center-hint--result"
          >
            {{ centerHint }}
          </p>
          <p
            v-else-if="centerHint && centerHint !== '\u00a0'"
            class="yzs__center-hint"
            :class="{
              'yzs__center-hint--active':
                isMyDiscard || isMyPlay || isMyResponse || isMyPrepare,
            }"
          >
            {{ centerHint }}
          </p>
        </div>

        <div :ref="(el) => { ctx.playAreaRef.value = el as HTMLElement | null }" class="yzs__play-area">
          <div v-if="displayedTableCards && displayedTableCards.length" class="yzs__last-play">
            <YzsStackedCards :cards="displayedTableCards" :max-width="520" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
