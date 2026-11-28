<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import type { BitmapState } from '../../types/api'

const props = defineProps<{ bitmap: BitmapState; preview?: number[]; previous?: BitmapState; showBits?: boolean }>()
const selected = ref<number>()
const focused = ref<number>()
const hovered = ref<number>()
const page = ref(0)
const perPage = 96
const pageCount = computed(() => Math.max(1, Math.ceil(props.bitmap.bits.length / perPage)))
const active = computed(() => hovered.value ?? focused.value ?? selected.value)
const previewSeats = computed(() => new Set(props.preview))
const visible = computed(() => props.bitmap.bits.slice(page.value * perPage, (page.value + 1) * perPage)
  .map((occupied, offset) => {
    const index = page.value * perPage + offset
    return { index, occupied, simulated: !occupied && previewSeats.value.has(index + 1), changed: props.previous?.bits[index] !== undefined && props.previous.bits[index] !== occupied }
  }))

watch(pageCount, count => { page.value = Math.min(page.value, count - 1) })
function move(offset: number) {
  page.value += offset
  selected.value = undefined
  focused.value = undefined
  hovered.value = undefined
}
const label = (index: number) => props.bitmap.bits[index] ? '已占用' : previewSeats.value.has(index + 1) ? '预演分配' : '空闲'
</script>

<template>
  <div class="bitmap">
    <div class="bitmap-legend">
      <span><i class="legend-key free"></i>空闲 {{ bitmap.free }}</span>
      <span><i class="legend-key occupied"></i>已占用 {{ bitmap.occupied }}</span>
      <span v-if="preview?.length"><i class="legend-key simulated"></i>预演分配</span>
      <span v-if="previous"><i class="legend-key changed"></i>较上次发生变化</span>
    </div>
    <p class="muted bitmap-note">按座位编号排列。点按座位可查看对应位图下标。</p>
    <div class="seat-grid" role="group" aria-label="座位编号可视化">
      <button v-for="seat in visible" :key="seat.index" type="button" class="seat-cell"
        :class="{ occupied: seat.occupied, simulated: seat.simulated, changed: seat.changed, 'is-inspected': active === seat.index }"
        :aria-label="`座位 ${seat.index + 1}，${label(seat.index)}，bit ${seat.index}`" :aria-pressed="selected === seat.index"
        @mouseenter="hovered = seat.index" @mouseleave="hovered = undefined" @focus="focused = seat.index" @blur="focused = undefined"
        @click="selected = seat.index">{{ seat.index + 1 }}</button>
    </div>
    <template v-if="showBits">
      <div class="bitmap-strip-heading"><strong>底层位图</strong><span>0 空闲 · 1 占用</span></div>
      <div class="bit-grid" role="group" aria-label="位图数组">
        <button v-for="seat in visible" :key="seat.index" type="button" class="bit-cell"
          :class="{ occupied: seat.occupied, simulated: seat.simulated, changed: seat.changed, 'is-inspected': active === seat.index }"
          :aria-label="`bit ${seat.index} 等于 ${Number(seat.occupied)}`" :aria-pressed="selected === seat.index"
          @mouseenter="hovered = seat.index" @mouseleave="hovered = undefined" @focus="focused = seat.index" @blur="focused = undefined"
          @click="selected = seat.index"><small>{{ seat.index }}</small><b>{{ Number(seat.occupied) }}</b></button>
      </div>
    </template>
    <div class="bitmap-detail" aria-live="polite">
      <span v-if="active !== undefined">座位 {{ active + 1 }} · bit[{{ active }}] = {{ Number(bitmap.bits[active]) }} · {{ label(active) }}</span>
      <span v-else>座位编号 = bit 下标 + 1</span>
    </div>
    <div v-if="pageCount > 1" class="pagination">
      <button type="button" class="button secondary small" aria-label="上一组座位" :disabled="page === 0" @click="move(-1)"><ChevronLeft :size="16" /></button>
      <span>{{ page + 1 }} / {{ pageCount }}</span>
      <button type="button" class="button secondary small" aria-label="下一组座位" :disabled="page + 1 === pageCount" @click="move(1)"><ChevronRight :size="16" /></button>
    </div>
  </div>
</template>
