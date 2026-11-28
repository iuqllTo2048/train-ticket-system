<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Search } from 'lucide-vue-next'
import { getTrie, traceTrie } from '../../api/visualization'
import { useRequest } from '../../composables/useRequest'
import { useTracePlayer } from '../../composables/useTracePlayer'
import StatusPanel from '../common/StatusPanel.vue'
import TraceControls from './TraceControls.vue'
import TrieGraph from './TrieGraph.vue'

const prefix = ref('')
const limit = ref(10)
const snapshot = useRequest(getTrie)
const trace = useRequest(signal => traceTrie(prefix.value.trim(), limit.value, signal))
const tree = computed(() => trace.data.value?.tree ?? snapshot.data.value)
const steps = computed(() => trace.data.value?.trace.steps ?? [])
const { index, speed, playing, current, move, reset, toggle } = useTracePlayer(steps)
const traversed = computed(() => steps.value.slice(0, index.value + 1))
const collected = computed(() => traversed.value.filter(step => step.operation === 'collect').map(step => step.path))
const operationLabels: Record<string, string> = {
  start: '开始查询', match: '匹配前缀节点', miss: '前缀未匹配', visit: '访问 DFS 节点', collect: '收集完整站名',
}
onMounted(() => void snapshot.load())
</script>

<template>
  <div class="lab-panel-head"><div><h1>Trie 站点索引</h1><p>查看站点前缀树，逐步回放前缀匹配和 DFS 收集。</p></div></div>
  <section class="lab-card">
    <form class="lab-form" @submit.prevent="trace.load(true)">
      <label class="field">站名搜索前缀<input v-model="prefix" maxlength="64" placeholder="例如 成都 或 Cheng" /></label>
      <label class="field">结果上限<input v-model.number="limit" type="number" min="1" max="50" required /></label>
      <button type="submit" class="button primary" :disabled="trace.loading.value"><Search :size="17" />运行前缀搜索</button>
      <button type="button" class="button secondary" :disabled="snapshot.loading.value" @click="trace.clear(); snapshot.load()">刷新整棵树</button>
    </form>
    <p v-if="trace.error.value" class="notice text-error" role="alert">{{ trace.error.value }}</p>
    <TraceControls v-model:speed="speed" :index="index" :count="steps.length" :playing="playing" @move="move" @reset="reset" @toggle="toggle" />
    <p v-if="current" class="inspector" aria-live="polite">{{ operationLabels[current.operation] ?? current.operation }} · {{ current.path || '根节点' }} <code>{{ current.operation }}</code></p>
    <StatusPanel :loading="snapshot.loading.value && !tree" :error="!tree ? snapshot.error.value : undefined" @retry="snapshot.load()">
      <TrieGraph v-if="tree" :tree="tree" :current="current" :traversed="traversed" />
    </StatusPanel>
  </section>
  <section v-if="trace.data.value" class="lab-card">
    <div class="lab-section-heading"><h2>匹配结果</h2><span v-if="trace.data.value.trace.truncated" class="status-pill status-wait">轨迹已截断</span></div>
    <p class="muted">已回放的 DFS 收集：{{ collected.join('、') || '暂无' }}</p>
    <div v-if="trace.data.value.results.length" class="chip-list"><span v-for="result in trace.data.value.results" :key="result" class="code-chip">{{ result }}</span></div>
    <p v-else class="muted">后端未返回匹配站点。</p>
  </section>
</template>
