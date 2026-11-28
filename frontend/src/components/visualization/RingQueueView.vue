<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { RingQueueState } from '../../types/api'
const props = defineProps<{ queue: RingQueueState }>()
const layout = ref<'ring' | 'array'>('ring')
const selected = ref(0)
const radius = 91
const slots = computed(() => props.queue.physical.map((task, index) => {
  const angle = (index / props.queue.capacity) * Math.PI * 2 - Math.PI / 2
  return { task, index, x: 126 + radius * Math.cos(angle), y: 126 + radius * Math.sin(angle) }
}))
const active = computed(() => props.queue.physical[selected.value])
const pointer = (index: number) => [index === props.queue.head ? 'head' : '', index === props.queue.tail ? 'tail' : ''].filter(Boolean).join(' / ')
const label = (index: number) => `槽位 ${index}，${props.queue.physical[index] ? `任务 #${props.queue.physical[index]?.id}` : '空'}${pointer(index) ? `，${pointer(index)}` : ''}`
watch(() => props.queue.capacity, capacity => { if (selected.value >= capacity) selected.value = 0 })
</script>

<template>
  <section class="lab-card">
    <div class="lab-section-heading">
      <div><h2>Ring Queue <small>环形队列</small></h2><p>底层物理存储与逻辑 FIFO 顺序</p></div>
      <div class="choice-group" role="group" aria-label="队列布局">
        <button type="button" :aria-pressed="layout === 'ring'" @click="layout = 'ring'">环形</button>
        <button type="button" :aria-pressed="layout === 'array'" @click="layout = 'array'">线性</button>
      </div>
    </div>
    <div class="queue-metrics">
      <div><small>Capacity</small><strong>{{ queue.capacity }}</strong></div>
      <div><small>Size</small><strong>{{ queue.size }}</strong></div>
      <div><small>Head</small><strong>{{ queue.head }}</strong></div>
      <div><small>Tail</small><strong>{{ queue.tail }}</strong></div>
    </div>
    <div v-if="layout === 'ring'" class="ring-view">
      <svg viewBox="0 0 252 252" class="ring-diagram" role="group" aria-label="物理环形槽位">
        <circle cx="126" cy="126" r="91" class="ring-guide" />
        <text x="126" y="121" text-anchor="middle" class="ring-count">{{ queue.size }} / {{ queue.capacity }}</text>
        <text x="126" y="143" text-anchor="middle" class="ring-subtext">已用槽位</text>
        <g v-for="slot in slots" :key="slot.index" class="ring-slot" :class="{ 'slot-full': slot.task, 'slot-selected': selected === slot.index }"
          :transform="`translate(${slot.x},${slot.y})`" role="button" tabindex="0"
          :aria-pressed="selected === slot.index" :aria-label="label(slot.index)"
          @click="selected = slot.index" @keydown.enter.prevent="selected = slot.index" @keydown.space.prevent="selected = slot.index">
          <circle :r="Math.min(16, 223 / queue.capacity)" />
          <text v-if="queue.capacity <= 32" y="4" text-anchor="middle">{{ slot.index }}</text>
        </g>
      </svg>
      <div class="ring-caption"><span>Head 指向 {{ queue.head }}</span><span>Tail 指向 {{ queue.tail }}</span></div>
    </div>
    <div v-else class="queue-array" role="group" aria-label="物理数组">
      <button v-for="slot in slots" :key="slot.index" type="button" :class="{ 'slot-full': slot.task, 'slot-selected': selected === slot.index }"
        :aria-pressed="selected === slot.index" :aria-label="label(slot.index)" @click="selected = slot.index">
        <small>[{{ slot.index }}]</small><strong>{{ slot.task ? `#${slot.task.id}` : '—' }}</strong><small>{{ pointer(slot.index) }}</small>
      </button>
    </div>
    <p class="inspector">slot[{{ selected }}] · {{ active ? `#${active.id} ${active.name}` : '空槽位' }}<span v-if="pointer(selected)"> · {{ pointer(selected) }}</span></p>
    <div class="fifo-display"><strong>逻辑 FIFO</strong>
      <TransitionGroup name="slot" tag="div" class="fifo-list">
        <span v-for="task in queue.logical" :key="task.id" class="code-chip">#{{ task.id }} {{ task.name }}</span>
        <span v-if="!queue.logical.length" key="empty" class="muted">队列当前为空</span>
      </TransitionGroup>
    </div>
  </section>
</template>
