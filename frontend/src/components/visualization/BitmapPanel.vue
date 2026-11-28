<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { FlaskConical, RefreshCw } from 'lucide-vue-next'
import { listTrains } from '../../api/train'
import { getBitmap, previewBitmap } from '../../api/visualization'
import { useRequest } from '../../composables/useRequest'
import type { BitmapState } from '../../types/api'
import BitmapGrid from './BitmapGrid.vue'
import StatusPanel from '../common/StatusPanel.vue'

const trainId = ref('')
const quantity = ref(2)
const previous = ref<BitmapState>()
const trains = useRequest(signal => listTrains({}, signal))
const seats = useRequest(signal => getBitmap(trainId.value, signal))
const preview = useRequest(signal => previewBitmap(trainId.value, quantity.value, signal))
const stepLabels: Record<string, string> = { occupied: '跳过占用位', found_free: '找到空闲位', set: '设置占用' }

function refresh() {
  previous.value = seats.data.value?.bitmap
  preview.clear()
  void seats.load()
}
watch(trains.data, list => {
  if (!list?.some(train => train.id === trainId.value)) trainId.value = list?.[0]?.id ?? ''
})
watch(trainId, id => {
  previous.value = undefined
  seats.clear()
  preview.clear()
  if (id) void seats.load(true)
})
watch(quantity, preview.clear)
onMounted(() => void trains.load())
</script>

<template>
  <div class="lab-panel-head"><div><h1>Bitmap 座位图</h1><p>对照座位编号和位图下标，预演后台的座位分配。</p></div></div>
  <section class="lab-card">
    <StatusPanel :loading="trains.loading.value" :error="trains.error.value" :empty="!trains.data.value?.length ? '暂无可查看的车次。' : undefined" @retry="trains.load()">
      <form class="lab-form" @submit.prevent="preview.load(true)">
        <label class="field">选择车次<select v-model="trainId"><option v-for="train in trains.data.value" :key="train.id" :value="train.id">{{ train.id }} · {{ train.from_station }} → {{ train.to_station }}</option></select></label>
        <label class="field">预演购票数量<input v-model.number="quantity" type="number" min="1" max="10" required /></label>
        <button type="submit" class="button primary" :disabled="!seats.data.value || preview.loading.value || seats.loading.value"><FlaskConical :size="17" />预演分配</button>
        <button type="button" class="button secondary" :disabled="!trainId || seats.loading.value" @click="refresh"><RefreshCw :size="16" />刷新快照</button>
      </form>
    </StatusPanel>
    <p v-if="preview.error.value" class="notice text-error" role="alert">{{ preview.error.value }}</p>
    <StatusPanel :loading="seats.loading.value && !seats.data.value" :error="seats.error.value" @retry="refresh">
      <template v-if="seats.data.value">
        <BitmapGrid :key="trainId" :bitmap="preview.data.value?.before ?? seats.data.value.bitmap" :preview="preview.data.value?.seat_numbers" :previous="previous" show-bits />
        <details class="bitmap-words"><summary>查看后端 uint64 字块（字符串）</summary><code v-for="(word, i) in (preview.data.value?.before ?? seats.data.value.bitmap).words" :key="i">[{{ i }}] {{ word }}</code></details>
        <RouterLink v-if="seats.data.value.available_seats > 0" class="text-link" :to="{ name: 'booking', params: { trainId } }">打开车次预订</RouterLink>
      </template>
    </StatusPanel>
  </section>
  <section v-if="preview.data.value" class="lab-card">
    <div class="lab-section-heading"><div><h2>分配预演结果</h2><p>预演不会占座，最终分配以实际订单为准。</p></div>
      <span v-if="preview.data.value.trace.truncated" class="status-pill status-wait">轨迹已截断</span></div>
    <p>{{ preview.data.value.success ? `预计分配座位 ${preview.data.value.seat_numbers.join('、')}` : '当前快照的空闲座位不足' }}</p>
    <p class="inspector">模拟占用 {{ preview.data.value.before.occupied }} → {{ preview.data.value.after.occupied }} · 模拟空闲 {{ preview.data.value.before.free }} → {{ preview.data.value.after.free }}</p>
    <details v-if="preview.data.value.trace.steps?.length" class="bitmap-words"><summary>查看实际分配轨迹</summary>
      <ol class="bitmap-steps"><li v-for="(step, i) in preview.data.value.trace.steps" :key="i">{{ stepLabels[step.operation] ?? step.operation }} · bit[{{ step.index }}] · <code>{{ step.operation }}</code></li></ol>
    </details>
  </section>
</template>
