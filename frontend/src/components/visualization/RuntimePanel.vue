<script setup lang="ts">
import { Activity, ArrowRight, CircleDot, Cpu, Database, ListOrdered, TicketCheck } from 'lucide-vue-next'
import { getRuntime } from '../../api/visualization'
import { useLiveRequest } from '../../composables/useLiveRequest'
import StatusPanel from '../common/StatusPanel.vue'
import LiveControls from './LiveControls.vue'
import RingQueueView from './RingQueueView.vue'

const { data, loading, error, automatic, refresh } = useLiveRequest(getRuntime)
const labels = { idle: '空闲', running: '运行中', stopped: '已停止' }
const flow = [
  { label: '购票请求', icon: TicketCheck }, { label: 'Blocking Queue', icon: ListOrdered },
  { label: 'Worker Pool', icon: Cpu }, { label: '购票事务', icon: Database }, { label: 'TaskManager', icon: Activity },
]
</script>

<template>
  <div class="lab-panel-head"><div><h1>运行总览</h1><p>查看调度队列、任务槽位和工作协程的实时快照。</p></div>
    <LiveControls v-model="automatic" :loading="loading" :at="data?.captured_at" @refresh="refresh" />
  </div>
  <StatusPanel :loading="loading && !data" :error="!data ? error : undefined" @retry="refresh">
    <template v-if="data">
      <p v-if="error" class="notice text-error" role="alert">{{ error }} 正在显示上次成功快照。</p>
      <section class="lab-card runtime-flow">
        <div class="lab-section-heading"><div><h2>购票调度流程</h2><p>处理链路示意</p></div></div>
        <ol><li v-for="(item, i) in flow" :key="item.label"><component :is="item.icon" :size="19" /><span>{{ item.label }}</span><ArrowRight v-if="i !== flow.length - 1" :size="16" class="flow-arrow" /></li></ol>
      </section>
      <div class="lab-two-col">
        <RingQueueView :queue="data.queue.queue" />
        <div class="lab-stack">
          <section class="lab-card">
            <div class="lab-section-heading"><div><h2>Blocking Queue <small>阻塞队列</small></h2><p>快照不提供生产者与消费者的等待人数。</p></div></div>
            <div class="blocking-status"><strong>{{ data.queue.queue.size }} / {{ data.queue.queue.capacity }}</strong>
              <span class="status-pill" :class="data.queue.closed ? 'status-neutral' : data.queue.queue.size === data.queue.queue.capacity ? 'status-wait' : 'status-success'">
                {{ data.queue.closed ? '已关闭' : data.queue.queue.size === 0 ? '开启 · 空队列' : data.queue.queue.size === data.queue.queue.capacity ? '开启 · 已满' : '开启 · 可入队' }}
              </span>
            </div>
            <progress :value="data.queue.queue.size" :max="data.queue.queue.capacity" aria-label="队列使用率"></progress>
            <span class="muted">使用率 {{ data.queue.queue.capacity ? (100 * data.queue.queue.size / data.queue.queue.capacity).toFixed(0) : 0 }}%</span>
          </section>
          <section class="lab-card">
            <div class="lab-section-heading"><div><h2>Worker Pool <small>工作协程池</small></h2><p>{{ data.worker_count }} 个协程 · {{ data.running_count }} 运行 / {{ data.idle_count }} 空闲 / {{ data.stopped_count }} 停止</p></div></div>
            <div class="worker-grid">
              <div v-for="worker in data.workers" :key="worker.id" class="worker-tile" :class="`worker-${worker.status}`">
                <CircleDot :size="15" /><div><strong>Worker {{ worker.id }}</strong><small>{{ labels[worker.status] }} · {{ worker.status }}</small>
                  <small v-if="worker.task">#{{ worker.task.id }} {{ worker.task.name }}</small></div>
              </div>
            </div>
          </section>
        </div>
      </div>
    </template>
  </StatusPanel>
</template>
