<script setup lang="ts">
import { computed } from 'vue'
import { useYzsGameSimpleInject } from '../../composables/yuzhousha/useYzsGameSimple'

const {
  isAnimating,
  isMyDiscard,
  isMyPlay,
  isMyResponse,
  state,
  isMyPrepare,
  isMyDraw,
  isMyDrawPhase,
  loading,
  selectedDiscardIds,
  showActionButton,
  submitPlayCard,
  submitEndTurn,
  submitCancelResponse,
  discardNeeded,
} = useYzsGameSimpleInject()

// mock
const canSubmitPlay = computed(() => {
  if (isMyPlay.value) return true
  if (isMyDiscard.value) return selectedDiscardIds.value.length >= discardNeeded.value
  return false
})
const canSubmitEndTurn = computed(() => isMyPlay.value)
</script>

<template>
  <div v-if="showActionButton" class="yzs__action-float">

    <!-- ===== 弃牌阶段 ===== -->
    <template v-if="isMyDiscard">
      <button type="button" class="ddz__btn ddz__btn--primary" :disabled="!canSubmitPlay" @click="submitPlayCard">
        确认弃牌<span v-if="discardNeeded > 0" class="yzs__discard-count">（{{ selectedDiscardIds.length }}/{{ discardNeeded }}）</span>
      </button>
    </template>

    <!-- ===== 摸牌阶段 ===== -->
    <template v-else-if="isMyDrawPhase">
      <button
        type="button" class="ddz__btn ddz__btn--primary"
        :disabled="loading || isAnimating"
        @click="submitCancelResponse"
      >
        摸牌
      </button>
    </template>

    <!-- ===== 出牌阶段 ===== -->
    <template v-else-if="isMyPlay">
      <button type="button" class="ddz__btn ddz__btn--primary" :disabled="!canSubmitPlay" @click="submitPlayCard">
        出牌
      </button>
      <button type="button" class="ddz__btn" :disabled="!canSubmitEndTurn" @click="submitEndTurn">
        结束出牌
      </button>
    </template>
  </div>
</template>
