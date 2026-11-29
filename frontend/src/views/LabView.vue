<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue'
import { useRoute } from 'vue-router'
import { Activity, Armchair, GitFork, Layers3, ListChecks, Terminal } from 'lucide-vue-next'
import '../styles/lab.css'

const route = useRoute()
const panels = [
  { id: 'runtime', label: '运行总览', icon: Activity, component: defineAsyncComponent(() => import('../components/visualization/RuntimePanel.vue')) },
  { id: 'tasks', label: '任务管理器', icon: ListChecks, component: defineAsyncComponent(() => import('../components/visualization/TasksPanel.vue')) },
  { id: 'trie', label: 'Trie 站点索引', icon: GitFork, component: defineAsyncComponent(() => import('../components/visualization/TriePanel.vue')) },
  { id: 'heap', label: 'Heap Top-K', icon: Layers3, component: defineAsyncComponent(() => import('../components/visualization/HeapPanel.vue')) },
  { id: 'bitmap', label: 'Bitmap 座位图', icon: Armchair, component: defineAsyncComponent(() => import('../components/visualization/BitmapPanel.vue')) },
]
const current = computed(() => panels.find(panel => panel.id === route.params.panel) ?? panels[0]!)
</script>

<template>
  <div class="lab-shell">
    <div class="container lab-container">
      <aside class="lab-sidebar">
        <div class="lab-brand"><span><Terminal :size="23" /></span><div><strong>数据化可视化平台</strong><small>DATA VISUALIZATION</small></div></div>
        <nav aria-label="数据化可视化平台面板">
          <RouterLink v-for="panel in panels" :key="panel.id" :to="{ name: 'lab', params: { panel: panel.id === 'runtime' ? '' : panel.id } }"
            :class="{ active: panel.id === current.id }" :aria-current="panel.id === current.id ? 'page' : undefined">
            <component :is="panel.icon" :size="18" />{{ panel.label }}
          </RouterLink>
        </nav>
      </aside>
      <div class="lab-main"><component :is="current.component" :key="current.id" /></div>
    </div>
  </div>
</template>
