<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { LoaderCircle, MapPin, X } from 'lucide-vue-next'
import { suggestStations } from '../../api/station'
import { errorMessage } from '../../api/client'

defineProps<{ label: string; placeholder?: string; required?: boolean }>()
const value = defineModel<string>({ required: true })
const id = useId()
const root = ref<HTMLElement>()
const input = ref<HTMLInputElement>()
const choices = ref<string[]>([])
const active = ref(-1)
const open = ref(false)
const loading = ref(false)
const error = ref('')
const composing = ref(false)
const expanded = computed(() => open.value && !!value.value.trim())
let timer: ReturnType<typeof setTimeout> | undefined
let controller: AbortController | undefined

function cancel() {
  clearTimeout(timer)
  controller?.abort()
}

function close() {
  cancel()
  open.value = false
  active.value = -1
}

// 中文输入法确认后才启动防抖，取消旧请求以避免旧前缀覆盖当前建议。
function schedule(raw = value.value) {
  cancel()
  const prefix = raw.trim()
  choices.value = []
  active.value = -1
  error.value = ''
  if (!prefix || composing.value) { loading.value = false; return }
  open.value = true
  loading.value = true
  const next = new AbortController()
  controller = next
  timer = setTimeout(async () => {
    try {
      const result = await suggestStations(prefix, next.signal)
      if (!next.signal.aborted && prefix === value.value.trim()) choices.value = result
    } catch (cause) {
      if (!next.signal.aborted) error.value = errorMessage(cause)
    } finally {
      if (!next.signal.aborted) loading.value = false
    }
  }, 200)
}

function onInput(event: Event) {
  if (event.target instanceof HTMLInputElement) schedule(event.target.value)
}

function select(station: string) {
  value.value = station
  close()
}

function clearInput() {
  input.value?.focus()
  value.value = ''
  close()
}

function onKey(event: KeyboardEvent) {
  if (event.isComposing || composing.value) return
  if (event.key === 'Escape' && expanded.value) { event.preventDefault(); close(); return }
  if ((event.key === 'ArrowDown' || event.key === 'ArrowUp') && choices.value.length && expanded.value) {
    event.preventDefault()
    const count = choices.value.length
    active.value = event.key === 'ArrowDown' ? (active.value + 1) % count : (active.value < 0 ? count - 1 : (active.value + count - 1) % count)
    document.getElementById(`${id}-option-${active.value}`)?.scrollIntoView({ block: 'nearest' })
  }
  const station = choices.value[active.value]
  if (event.key === 'Enter' && expanded.value && station) {
    event.preventDefault()
    select(station)
  }
}

function onOutside(event: PointerEvent | FocusEvent) {
  if (event.target instanceof Node && !root.value?.contains(event.target)) close()
}

onMounted(() => {
  document.addEventListener('pointerdown', onOutside)
  document.addEventListener('focusin', onOutside)
})
onBeforeUnmount(() => {
  cancel()
  document.removeEventListener('pointerdown', onOutside)
  document.removeEventListener('focusin', onOutside)
})
</script>

<template>
  <div ref="root" class="station-input">
    <label :for="id">{{ label }}</label>
    <div class="station-control">
      <MapPin :size="18" aria-hidden="true" />
      <input :id="id" ref="input" v-model="value" type="text" role="combobox" :required="required"
        :placeholder="placeholder ?? '输入车站名称'" autocomplete="off" maxlength="64"
        aria-autocomplete="list" :aria-expanded="expanded" :aria-controls="`${id}-options`"
        :aria-activedescendant="expanded && active >= 0 ? `${id}-option-${active}` : undefined"
        @compositionstart="composing = true; cancel()"
        @compositionend="composing = false; onInput($event)"
        @input="onInput" @focus="schedule()" @keydown="onKey" />
      <button v-if="value" type="button" class="icon-button clear-station" :aria-label="`清除${label}`" @click="clearInput"><X :size="15" /></button>
    </div>
    <div v-show="expanded" class="station-dropdown">
      <div v-if="loading" class="station-feedback" role="status"><LoaderCircle :size="16" class="spin" /> 正在搜索车站…</div>
      <div v-else-if="error" class="station-feedback" role="status">{{ error }}</div>
      <div v-else-if="!choices.length" class="station-feedback" role="status">未找到匹配车站，可以继续输入。</div>
      <ul :id="`${id}-options`" role="listbox" :aria-label="`${label}建议`">
        <li v-for="(station, index) in choices" :id="`${id}-option-${index}`" :key="station" role="option"
          :aria-selected="active === index" :class="{ selected: active === index }"
          @pointerdown.prevent @click="select(station)"><MapPin :size="15" /> {{ station }}</li>
      </ul>
    </div>
  </div>
</template>
