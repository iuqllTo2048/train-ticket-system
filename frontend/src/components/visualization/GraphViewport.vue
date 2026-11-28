<script setup lang="ts">
import { ref } from 'vue'
import { Maximize, Minus, Plus } from 'lucide-vue-next'

defineProps<{ width: number; height: number; label: string }>()
const scale = ref(1)
const viewport = ref<HTMLElement>()
let drag: { x: number; y: number; left: number; top: number } | undefined

function zoom(step: number) {
  scale.value = Math.min(2.5, Math.max(0.5, Math.round((scale.value + step) * 100) / 100))
}
function reset() {
  scale.value = 1
  viewport.value?.scrollTo(0, 0)
}
function start(event: PointerEvent) {
  if (event.button !== 0 || event.pointerType === 'touch' || !(event.target instanceof Element) ||
    event.target.closest('[role=button]') || !viewport.value) return
  drag = { x: event.clientX, y: event.clientY, left: viewport.value.scrollLeft, top: viewport.value.scrollTop }
  viewport.value.setPointerCapture(event.pointerId)
}
function pan(event: PointerEvent) {
  if (!drag || !viewport.value) return
  viewport.value.scrollTo(drag.left + drag.x - event.clientX, drag.top + drag.y - event.clientY)
}
function end() { drag = undefined }
</script>

<template>
  <div class="graph-frame">
    <div class="graph-toolbar">
      <span>{{ label }}</span>
      <div class="inline-controls">
        <button type="button" class="button secondary small" aria-label="缩小" :disabled="scale <= 0.5" @click="zoom(-0.25)"><Minus :size="15" /></button>
        <output>{{ Math.round(scale * 100) }}%</output>
        <button type="button" class="button secondary small" aria-label="放大" :disabled="scale >= 2.5" @click="zoom(0.25)"><Plus :size="15" /></button>
        <button type="button" class="button secondary small" aria-label="重置视图" @click="reset"><Maximize :size="15" /></button>
      </div>
    </div>
    <div ref="viewport" class="graph-viewport" tabindex="0" :aria-label="`${label}，可滚动或拖动查看`"
      @pointerdown="start" @pointermove="pan" @pointerup="end" @pointercancel="end" @lostpointercapture="end">
      <svg :viewBox="`0 0 ${width} ${height}`" :width="width * scale" :height="height * scale" role="group" :aria-label="label">
        <slot />
      </svg>
    </div>
  </div>
</template>
