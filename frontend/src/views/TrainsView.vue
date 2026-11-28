<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { List, RefreshCw, Sparkles } from 'lucide-vue-next'
import RouteSearch from '../components/booking/RouteSearch.vue'
import TrainList from '../components/booking/TrainList.vue'
import StatusPanel from '../components/common/StatusPanel.vue'
import { listTrains, recommendTrains } from '../api/train'
import { useRequest } from '../composables/useRequest'
import type { RouteQuery, Strategy } from '../types/api'

const route = useRoute()
const router = useRouter()
const query = computed(() => ({
  from: typeof route.query.from === 'string' ? route.query.from : '',
  to: typeof route.query.to === 'string' ? route.query.to : '',
}))
const from = ref('')
const to = ref('')
const mode = ref<'all' | 'recommended'>('all')
const strategy = ref<Strategy>('price')
const k = ref(3)
const { data, loading, error, load } = useRequest(signal => mode.value === 'all'
  ? listTrains(query.value, signal)
  : recommendTrains({ ...query.value, strategy: strategy.value, k: k.value }, signal))

watch(query, value => { from.value = value.from; to.value = value.to }, { immediate: true })
watch([query, mode, strategy, k], () => void load(true), { immediate: true })

async function search(next: RouteQuery) {
  if ((next.from ?? '') === query.value.from && (next.to ?? '') === query.value.to) await load()
  else await router.replace({ name: 'trains', query: { ...next } })
}
</script>

<template>
  <div class="page-heading-band">
    <div class="container">
      <div class="breadcrumb"><RouterLink to="/">车票预订</RouterLink><span aria-hidden="true">/</span><span>车次查询</span></div>
      <h1>车次查询</h1>
      <div class="surface compact-search"><RouteSearch v-model:from="from" v-model:to="to" compact @search="search" /></div>
    </div>
  </div>
  <div class="container page-body">
    <div class="section-heading">
      <div><h2>{{ query.from || query.to ? `${query.from || '任意出发站'} → ${query.to || '任意到达站'}` : '全部车次' }}</h2>
        <p v-if="data">{{ mode === 'recommended' ? '后端推荐' : '查询到' }} {{ data.length }} 趟车次</p></div>
      <button class="button secondary small" type="button" :disabled="loading" @click="load()"><RefreshCw :size="16" />刷新</button>
    </div>
    <div class="result-toolbar">
      <div class="choice-group" role="group" aria-label="结果类型">
        <button type="button" :aria-pressed="mode === 'all'" @click="mode = 'all'"><List :size="17" />查询结果</button>
        <button type="button" :aria-pressed="mode === 'recommended'" @click="mode = 'recommended'"><Sparkles :size="17" />Top-K 推荐</button>
      </div>
      <div v-if="mode === 'recommended'" class="inline-controls">
        <label>推荐策略 <select v-model="strategy"><option value="price">最低票价</option><option value="seats">最多余票</option></select></label>
        <label>推荐数量 <select v-model="k"><option :value="3">3</option><option :value="5">5</option><option :value="10">10</option></select></label>
      </div>
    </div>
    <StatusPanel :loading="loading" :error="error" :empty="!data?.length ? '没有符合条件的车次，请调整查询条件。' : undefined" @retry="load()">
      <TrainList :trains="data ?? []" />
    </StatusPanel>
  </div>
</template>
