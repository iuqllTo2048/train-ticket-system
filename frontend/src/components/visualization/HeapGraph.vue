<script setup lang="ts">
import { computed } from 'vue'
import GraphViewport from './GraphViewport.vue'
import type { Train } from '../../types/api'

const props = defineProps<{ items: Train[]; indices: number[]; strategy: 'price' | 'seats' }>()
const maxDepth = computed(() => Math.max(0, Math.floor(Math.log2(props.items.length))))
const width = computed(() => Math.max(360, (2 ** maxDepth.value) * 132))
const height = computed(() => (maxDepth.value + 1) * 79 + 16)
const nodes = computed(() => props.items.map((train, index) => {
  const level = Math.floor(Math.log2(index + 1))
  const levelCount = 2 ** level
  const position = index + 1 - levelCount
  return { train, index, x: width.value * ((position + 0.5) / levelCount), y: 38 + level * 79 }
}))
const edges = computed(() => nodes.value.slice(1).map(child => ({ child, parent: nodes.value[Math.floor((child.index - 1) / 2)]! })))
</script>

<template>
  <GraphViewport v-if="items.length" :width="width" :height="height" label="堆的完全二叉树">
    <line v-for="{ parent, child } in edges" :key="child.index" :x1="parent.x" :y1="parent.y" :x2="child.x" :y2="child.y" class="graph-edge" />
    <g v-for="{ train, index, x, y } in nodes" :key="index" :transform="`translate(${x},${y})`" class="heap-node"
      :class="{ active: indices.includes(index), root: index === 0 }" role="img" :aria-label="`下标 ${index}，${train.id}`">
      <title>{{ train.id }} · {{ strategy === 'price' ? `${train.price_cents} 分` : `${train.available_seats} 张余票` }}</title>
      <rect x="-60" y="-20" width="120" height="40" rx="7" />
      <text y="-1" text-anchor="middle">{{ train.id.length > 14 ? train.id.slice(0, 12) + '…' : train.id }}</text>
      <text y="13" text-anchor="middle" class="heap-index">[{{ index }}]</text>
    </g>
  </GraphViewport>
  <p v-else class="notice">当前步骤的堆为空。</p>
</template>
