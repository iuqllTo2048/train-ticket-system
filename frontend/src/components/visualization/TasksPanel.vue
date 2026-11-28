<script setup lang="ts">
import { computed, ref } from 'vue'
import { getTask, listTasks } from '../../api/task'
import { useLiveRequest } from '../../composables/useLiveRequest'
import { useRequest } from '../../composables/useRequest'
import { taskLabels, timeLabel } from '../../format'
import LiveControls from './LiveControls.vue'
import StatusPanel from '../common/StatusPanel.vue'

const { data, loading, error, automatic, captured, refresh } = useLiveRequest(listTasks)
const tasks = computed(() => [...(data.value ?? [])].sort((a, b) => b.id - a.id))
const selected = ref<number>()
const detail = useRequest(signal => getTask(selected.value!, signal))
const selectedTask = computed(() => detail.data.value ?? tasks.value.find(task => task.id === selected.value))
function inspect(id: number) { selected.value = id; void detail.load(true) }
</script>

<template>
  <div class="lab-panel-head"><div><h1>TaskManager</h1><p>查看任务状态、执行耗时和结果引用。轮询可能跳过短暂状态。</p></div>
    <LiveControls v-model="automatic" :loading="loading" :at="captured?.toISOString()" @refresh="refresh" />
  </div>
  <p v-if="data && error" class="notice text-error" role="alert">{{ error }} 正在显示上次成功快照。</p>
  <StatusPanel :loading="loading && !data" :error="!data ? error : undefined" :empty="!tasks.length ? '当前进程暂无任务。' : undefined" @retry="refresh">
    <div class="lab-card table-container" tabindex="0" aria-label="任务列表，可横向滚动">
      <table class="data-table task-table">
        <thead><tr><th scope="col">任务</th><th scope="col">状态</th><th scope="col">创建时间</th><th scope="col">开始时间</th><th scope="col">结束时间</th><th scope="col">耗时</th><th scope="col">订单引用 / 错误</th></tr></thead>
        <tbody><tr v-for="task in tasks" :key="task.id">
          <th scope="row"><button type="button" class="task-link" @click="inspect(task.id)">#{{ task.id }}</button><small>{{ task.name }}</small></th>
          <td><span class="status-pill" :class="`task-${task.status}`">{{ taskLabels[task.status] }} · {{ task.status }}</span></td>
          <td>{{ timeLabel(task.created_at) }}</td><td>{{ timeLabel(task.started_at) }}</td><td>{{ timeLabel(task.finished_at) }}</td>
          <td>{{ task.duration ? `${(task.duration / 1e6).toFixed(2)} ms` : '—' }}</td>
          <td><RouterLink v-if="task.result_ref" :to="{ name: 'order', params: { orderNo: task.result_ref } }">{{ task.result_ref }}</RouterLink>
            <span v-else-if="task.error" class="text-error">{{ task.error }}</span><span v-else>—</span></td>
        </tr></tbody>
      </table>
    </div>
  </StatusPanel>
  <section v-if="selected !== undefined" class="lab-card task-inspector">
    <div class="lab-section-heading"><h2>任务 #{{ selected }}</h2><button type="button" class="button secondary small" :disabled="detail.loading.value" @click="detail.load()">查询任务详情</button></div>
    <p v-if="detail.error.value" class="text-error" role="alert">{{ detail.error.value }}</p>
    <div v-if="selectedTask" class="task-inspector-data">
      <span>{{ selectedTask.name }}</span><strong>{{ taskLabels[selectedTask.status] }} · {{ selectedTask.status }}</strong>
      <span>结果引用 {{ selectedTask.result_ref || '—' }}</span><span v-if="selectedTask.error" class="text-error">{{ selectedTask.error }}</span>
    </div>
  </section>
</template>
