<script setup lang="ts">
import { ChevronLeft, ChevronRight, Pause, Play, RotateCcw } from 'lucide-vue-next'
defineProps<{ index: number; count: number; playing: boolean }>()
const speed = defineModel<number>('speed', { required: true })
const emit = defineEmits<{ move: [offset: number]; reset: []; toggle: [] }>()
</script>

<template>
  <div class="trace-controls" aria-label="轨迹播放器">
    <button type="button" class="button secondary small" aria-label="重置" :disabled="!count" @click="emit('reset')"><RotateCcw :size="16" /></button>
    <button type="button" class="button secondary small" aria-label="上一步" :disabled="index === 0" @click="emit('move', -1)"><ChevronLeft :size="17" /></button>
    <button type="button" class="button primary small" :disabled="count < 2" @click="emit('toggle')">
      <Pause v-if="playing" :size="16" /><Play v-else :size="16" />{{ playing ? '暂停播放' : '自动播放' }}
    </button>
    <button type="button" class="button secondary small" aria-label="下一步" :disabled="index + 1 >= count" @click="emit('move', 1)"><ChevronRight :size="17" /></button>
    <label>速度 <select v-model="speed"><option :value="0.5">0.5×</option><option :value="1">1×</option><option :value="2">2×</option><option :value="4">4×</option></select></label>
    <output class="trace-position">{{ count ? index + 1 : 0 }} / {{ count }}</output>
  </div>
</template>
