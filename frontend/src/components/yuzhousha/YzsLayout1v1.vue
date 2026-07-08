<script setup lang="ts">
import YzsSeatPanel from './YzsSeatPanel.vue'
import YzsArenaCenter from './YzsArenaCenter.vue'
import { useYzsGameSimpleInject } from '../../composables/yuzhousha/useYzsGameSimple'

const { opponentSeat } = useYzsGameSimpleInject()
</script>

<template>
  <div class="yzs__arena">
    <div class="yzs__opponent-row">
      <YzsSeatPanel :seat="opponentSeat" placement="bottom" />
    </div>
    <YzsArenaCenter />
  </div>
</template>
