<script setup lang="ts">
import { computed, ref } from 'vue'
import { Play } from 'lucide-vue-next'
import { traceHeap } from '../../api/visualization'
import { useRequest } from '../../composables/useRequest'
import { useTracePlayer } from '../../composables/useTracePlayer'
import { money } from '../../format'
import type { Strategy } from '../../types/api'
import StationInput from '../common/StationInput.vue'
import StatusPanel from '../common/StatusPanel.vue'
import HeapGraph from './HeapGraph.vue'
import TraceControls from './TraceControls.vue'

const from = ref('')
const to = ref('')
const strategy = ref<Strategy>('price')
const k = ref(3)
const { data, loading, error, load } = useRequest(signal => traceHeap({ from: from.value.trim(), to: to.value.trim(), strategy: strategy.value, k: k.value }, signal))
const steps = computed(() => data.value?.trace?.steps ?? [])
const { index, speed, playing, current, move, reset, toggle } = useTracePlayer(steps)
const operationLabels: Record<string, string> = {
  init: '初始化', candidate: '评估候选', skip_sold_out: '跳过售罄车次', reject: '保留现有候选',
  replace: '替换堆顶', push: '插入', pop: '弹出堆顶', sift_up: '上浮交换', sift_down: '下沉交换',
  selection_done: '筛选结束', output_start: '开始输出', output_done: '输出完成',
}
const operation = computed(() => current.value?.operation.split(':', 2)[0] ?? '')
const candidate = computed(() => {
  for (let i = index.value; i >= 0; i--) {
    const op = steps.value[i]?.operation ?? ''
    if (['selection_done', 'output_start', 'output_done'].includes(op)) return ''
    if (op.startsWith('candidate:') || op.startsWith('skip_sold_out:')) return op.slice(op.indexOf(':') + 1)
  }
  return ''
})
</script>

<template>
  <div class="lab-panel-head"><div><h1>Heap Top-K</h1><p>逐步回放后端候选筛选、堆操作与推荐输出。</p></div></div>
  <section class="lab-card">
    <form class="lab-form heap-form" @submit.prevent="load(true)">
      <StationInput v-model="from" label="出发站" placeholder="任意出发站" />
      <StationInput v-model="to" label="到达站" placeholder="任意到达站" />
      <label class="field">策略<select v-model="strategy"><option value="price">最低票价</option><option value="seats">最多余票</option></select></label>
      <label class="field">Top-K<select v-model="k"><option :value="3">3</option><option :value="5">5</option><option :value="10">10</option></select></label>
      <button type="submit" class="button primary" :disabled="loading"><Play :size="17" />运行推荐</button>
    </form>
    <StatusPanel :error="error" :loading="loading" :empty="!data ? '设置筛选条件后运行推荐。' : undefined" @retry="load(true)">
      <template v-if="data">
        <TraceControls v-model:speed="speed" :index="index" :count="steps.length" :playing="playing" @move="move" @reset="reset" @toggle="toggle" />
        <div v-if="current" class="heap-detail">
          <p class="inspector" aria-live="polite">{{ operationLabels[operation] ?? operation }} <code>{{ current.operation }}</code></p>
          <div class="chip-list"><span class="code-chip">候选 {{ candidate || '—' }}</span><span class="code-chip">堆顶 {{ current.data?.[0]?.id ?? '—' }}</span><span class="code-chip">堆大小 {{ current.data?.length ?? 0 }} / K {{ data.k }}</span></div>
          <div v-if="current.data?.length" class="heap-array" aria-label="堆数组">
            <div v-for="(train, i) in current.data" :key="i" :class="{ active: current.indices?.includes(i) }"><small>[{{ i }}]</small><strong>{{ train.id }}</strong><small>{{ data.strategy === 'price' ? money(train.price_cents) : `${train.available_seats} 张` }}</small></div>
          </div>
          <HeapGraph :items="current.data ?? []" :indices="current.indices ?? []" :strategy="data.strategy" />
        </div>
      </template>
    </StatusPanel>
  </section>
  <section v-if="data" class="lab-card">
    <div class="lab-section-heading"><h2>最终推荐</h2><span v-if="data.trace?.truncated" class="status-pill status-wait">轨迹已截断</span></div>
    <ol v-if="data.results.length" class="recommendation-results"><li v-for="train in data.results" :key="train.id"><strong>{{ train.id }}</strong><span>{{ train.from_station }} → {{ train.to_station }}</span><span>{{ money(train.price_cents) }} · 余票 {{ train.available_seats }}</span></li></ol>
    <p v-else class="muted">没有满足条件的可订车次。</p>
  </section>
</template>
