<script setup lang="ts">
import { ref } from 'vue'
import { ArrowLeftRight, Search } from 'lucide-vue-next'
import StationInput from '../common/StationInput.vue'
import type { RouteQuery } from '../../types/api'

const props = defineProps<{ compact?: boolean; required?: boolean }>()
const from = defineModel<string>('from', { required: true })
const to = defineModel<string>('to', { required: true })
const emit = defineEmits<{ search: [query: RouteQuery] }>()
const error = ref('')

function swap() {
  const previousFrom = from.value
  from.value = to.value
  to.value = previousFrom
  error.value = ''
}

function search() {
  const start = from.value.trim()
  const end = to.value.trim()
  if ((props.required && (!start || !end)) || (start && start === end)) {
    error.value = '请输入不同的出发站和到达站。'
    return
  }
  error.value = ''
  emit('search', { ...(start && { from: start }), ...(end && { to: end }) })
}
</script>

<template>
  <form class="route-search" :class="{ compact }" @submit.prevent="search">
    <div class="route-search-fields">
      <StationInput v-model="from" label="出发站" :required="required" />
      <button class="icon-button swap-button" type="button" aria-label="交换出发站和到达站" @click="swap"><ArrowLeftRight :size="21" /></button>
      <StationInput v-model="to" label="到达站" :required="required" />
      <button class="button primary search-button" type="submit"><Search :size="19" />查询车票</button>
    </div>
    <p v-if="error" class="text-error form-message" role="alert">{{ error }}</p>
  </form>
</template>
