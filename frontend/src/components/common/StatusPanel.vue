<script setup lang="ts">
import { AlertCircle, Inbox, LoaderCircle } from 'lucide-vue-next'

defineProps<{ loading?: boolean; error?: string; empty?: string; loadingText?: string }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="loading" class="state-panel" role="status">
    <LoaderCircle :size="24" class="spin" /><p>{{ loadingText ?? '正在读取铁路服务…' }}</p>
  </div>
  <div v-else-if="error" class="state-panel state-error" role="alert">
    <AlertCircle :size="24" /><p>{{ error }}</p>
    <button type="button" class="button secondary small" @click="emit('retry')">重试</button>
  </div>
  <div v-else-if="empty" class="state-panel" role="status">
    <Inbox :size="24" /><p>{{ empty }}</p>
  </div>
  <slot v-else />
</template>
