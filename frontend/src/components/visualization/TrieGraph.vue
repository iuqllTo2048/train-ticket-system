<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import GraphViewport from './GraphViewport.vue'
import type { TrieNode, TrieStep } from '../../types/api'

const props = defineProps<{ tree: TrieNode; current?: TrieStep; traversed: TrieStep[] }>()
const selected = ref<TrieNode>()
const layout = computed(() => {
  let leaves = 0
  let deepest = 0
  const nodes: { node: TrieNode; x: number; y: number; parent?: string }[] = []

  // 只为后端传回的树安排坐标，节点与边来自快照。
  function place(node: TrieNode, depth: number, parent?: string): number {
    deepest = Math.max(deepest, depth)
    const positions = (node.children ?? []).map(child => place(child, depth + 1, node.path))
    const first = positions[0]
    const last = positions.at(-1)
    const x = first === undefined || last === undefined ? 42 + leaves++ * 64 : (first + last) / 2
    nodes.push({ node, x, y: 34 + depth * 63, parent })
    return x
  }
  place(props.tree, 0)
  const width = Math.max(320, 84 + Math.max(0, leaves - 1) * 64)
  const inset = (width - (84 + Math.max(0, leaves - 1) * 64)) / 2
  const positioned = nodes.map(item => ({ ...item, x: item.x + inset }))
  const byPath = new Map(positioned.map(item => [item.node.path, item]))
  const edges = positioned.flatMap(item => {
    const parent = item.parent !== undefined ? byPath.get(item.parent) : undefined
    return parent ? [{ parent, child: item }] : []
  })
  return { nodes: positioned, edges, width, height: Math.max(180, 70 + deepest * 63) }
})
const matched = computed(() => new Set(props.traversed.filter(step => step.operation === 'match').map(step => step.path)))
const visited = computed(() => new Set(props.traversed.filter(step => ['visit', 'collect'].includes(step.operation)).map(step => step.path)))
watch(() => props.tree, () => { selected.value = undefined })
</script>

<template>
  <GraphViewport :width="layout.width" :height="layout.height" label="Trie 节点树">
    <line v-for="{ parent, child } in layout.edges" :key="child.node.path" :x1="parent.x" :y1="parent.y" :x2="child.x" :y2="child.y" class="graph-edge"
      :class="{ matched: matched.has(child.node.path), visited: visited.has(child.node.path) }" />
    <g v-for="{ node, x, y } in layout.nodes" :key="node.path" :transform="`translate(${x},${y})`"
      class="graph-node" :class="{ terminal: node.is_end, matched: matched.has(node.path), visited: visited.has(node.path), active: current?.path === node.path, picked: selected?.path === node.path }"
      role="button" tabindex="0" :aria-label="`节点 ${node.path || '根'}${node.is_end ? '，完整站名' : ''}`"
      @click="selected = node" @keydown.enter.prevent="selected = node" @keydown.space.prevent="selected = node">
      <circle r="18" /><text y="5" text-anchor="middle">{{ node.char || '根' }}</text>
    </g>
  </GraphViewport>
  <p class="graph-legend"><span><i class="dot green"></i>完整站名</span><span><i class="dot cyan"></i>前缀匹配</span><span><i class="dot violet"></i>DFS 已访问</span></p>
  <p v-if="selected" class="inspector">节点 {{ selected.char || '根' }} · 路径 {{ selected.path || '空字符串' }} · is_end {{ selected.is_end }} · 子节点 {{ selected.children?.length ?? 0 }}</p>
</template>
