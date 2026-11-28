<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Pencil, Plus, RefreshCw, TrainFront, Trash2 } from 'lucide-vue-next'
import { createTrain, deleteTrain, listTrains, updateTrain } from '../api/train'
import { errorMessage } from '../api/client'
import { useRequest } from '../composables/useRequest'
import { money } from '../format'
import type { Train } from '../types/api'
import StatusPanel from '../components/common/StatusPanel.vue'

const { data, loading, error, load } = useRequest(signal => listTrains({}, signal))
const filter = ref('')
const list = computed(() => {
  const term = filter.value.trim().toLocaleLowerCase()
  return (data.value ?? []).filter(train => [train.id, train.from_station, train.to_station]
    .some(part => part.toLocaleLowerCase().includes(term)))
})
const dialog = ref<HTMLDialogElement>()
const mode = ref<'add' | 'edit' | 'delete'>('add')
const current = ref<Train>()
const draft = ref({ id: '', from_station: '', to_station: '', price_cents: 0, total_seats: 0 })
const busy = ref(false)
const formError = ref('')
const message = ref('')
const title = computed(() => ({ add: '新增车次', edit: '修改车次', delete: '删除车次' }[mode.value]))

function open(kind: typeof mode.value, train?: Train) {
  mode.value = kind
  current.value = train
  draft.value = train ? { ...train } : { id: '', from_station: '', to_station: '', price_cents: 0, total_seats: 0 }
  formError.value = ''
  message.value = ''
  dialog.value?.showModal()
}
function close() { if (!busy.value) dialog.value?.close() }

async function save() {
  if (busy.value) return
  formError.value = ''
  busy.value = true
  try {
    const { id, from_station, to_station, price_cents, total_seats } = draft.value
    const patch = { from_station: from_station.trim(), to_station: to_station.trim(), price_cents }
    if (mode.value === 'delete' && current.value) {
      await deleteTrain(current.value.id)
      message.value = `已删除车次 ${current.value.id}。`
    } else if (mode.value === 'edit' && current.value) {
      await updateTrain(current.value.id, patch)
      message.value = `已更新车次 ${current.value.id}。`
    } else {
      await createTrain({ id: id.trim(), ...patch, total_seats })
      message.value = `已创建车次 ${id.trim()}。`
    }
    dialog.value?.close()
    await load()
  } catch (cause) {
    formError.value = errorMessage(cause)
  } finally { busy.value = false }
}

onMounted(() => void load())
</script>

<template>
  <div class="page-heading-band"><div class="container">
    <div class="breadcrumb"><RouterLink to="/">车票预订</RouterLink><span aria-hidden="true">/</span><span>车次管理</span></div>
    <h1><TrainFront :size="30" />车次管理</h1>
    <p>维护课程演示系统中的车次、站点和票价。</p>
  </div></div>
  <div class="container page-body">
    <div class="section-heading"><h2>车次列表 <small v-if="data">共 {{ data.length }} 趟</small></h2>
      <div class="inline-controls">
        <button type="button" class="button secondary small" :disabled="loading" @click="load()"><RefreshCw :size="16" />刷新</button>
        <button type="button" class="button primary small" @click="open('add')"><Plus :size="17" />新增车次</button>
      </div>
    </div>
    <p v-if="message" class="notice notice-success" role="status">{{ message }}</p>
    <label class="field admin-search">筛选车次<input v-model="filter" type="search" placeholder="输入车次编号或站名" /></label>
    <StatusPanel :loading="loading && !data" :error="error" :empty="!list.length ? '暂无匹配车次。' : undefined" @retry="load()">
      <div class="surface table-container" tabindex="0" aria-label="车次列表，可横向滚动">
        <table class="data-table">
          <thead><tr><th scope="col">车次</th><th scope="col">出发站</th><th scope="col">到达站</th><th scope="col">票价</th><th scope="col">座位（余 / 总）</th><th scope="col">操作</th></tr></thead>
          <tbody><tr v-for="train in list" :key="train.id">
            <th scope="row">{{ train.id }}</th><td>{{ train.from_station }}</td><td>{{ train.to_station }}</td><td>{{ money(train.price_cents) }}</td>
            <td>{{ train.available_seats }} / {{ train.total_seats }}</td>
            <td><div class="inline-controls">
              <button type="button" class="button secondary small" :aria-label="`编辑 ${train.id}`" @click="open('edit', train)"><Pencil :size="15" />编辑</button>
              <button type="button" class="button danger-outline small" :aria-label="`删除 ${train.id}`" @click="open('delete', train)"><Trash2 :size="15" />删除</button>
            </div></td>
          </tr></tbody>
        </table>
      </div>
    </StatusPanel>
  </div>
  <dialog ref="dialog" class="dialog" aria-labelledby="admin-dialog-title" @cancel.prevent="close">
    <form @submit.prevent="save">
      <h2 id="admin-dialog-title">{{ title }}</h2>
      <p v-if="mode === 'delete'">确认删除 <strong>{{ current?.id }}</strong>？有关联购票记录的车次无法删除。</p>
      <div v-else class="dialog-fields">
        <label v-if="mode === 'add'" class="field">车次编号<input v-model.trim="draft.id" required maxlength="32" /></label>
        <p v-else class="muted">{{ current?.id }} · 总座位 {{ current?.total_seats }}</p>
        <label class="field">出发站<input v-model.trim="draft.from_station" required maxlength="64" /></label>
        <label class="field">到达站<input v-model.trim="draft.to_station" required maxlength="64" /></label>
        <label class="field">票价（分）<input v-model.number="draft.price_cents" type="number" required min="1" :max="Number.MAX_SAFE_INTEGER" step="1" /></label>
        <label v-if="mode === 'add'" class="field">总座位数<input v-model.number="draft.total_seats" type="number" required min="1" max="2147483647" step="1" /></label>
      </div>
      <p v-if="formError" class="text-error" role="alert">{{ formError }}</p>
      <div class="dialog-actions">
        <button type="button" class="button secondary" :disabled="busy" @click="close">取消</button>
        <button type="submit" class="button" :class="mode === 'delete' ? 'danger' : 'primary'" :disabled="busy">{{ busy ? '正在保存…' : mode === 'delete' ? '确认删除' : '保存' }}</button>
      </div>
    </form>
  </dialog>
</template>
