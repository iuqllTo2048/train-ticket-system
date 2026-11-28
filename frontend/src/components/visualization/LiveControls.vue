<script setup lang="ts">
import { RefreshCw } from 'lucide-vue-next'
import { timeLabel } from '../../format'

defineProps<{ loading: boolean; at?: string }>()
const automatic = defineModel<boolean>({ required: true })
const emit = defineEmits<{ refresh: [] }>()
</script>

<template>
  <div class="live-controls">
    <span class="capture-time">{{ at ? `更新于 ${timeLabel(at)}` : '等待首次采样' }}</span>
    <label class="live-toggle"><input v-model="automatic" type="checkbox" />自动刷新</label>
    <button type="button" class="button secondary small" :disabled="loading" @click="emit('refresh')"><RefreshCw :size="15" />手动刷新</button>
  </div>
</template>
