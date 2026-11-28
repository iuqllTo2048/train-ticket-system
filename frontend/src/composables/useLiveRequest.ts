import { onMounted, onScopeDispose, ref, watch } from 'vue'
import { useRequest } from './useRequest'

export function useLiveRequest<T>(request: (signal: AbortSignal) => Promise<T>, interval = 1000) {
  const state = useRequest(request)
  const automatic = ref(true)
  const captured = ref<Date>()
  let mounted = false
  let timer: ReturnType<typeof setTimeout> | undefined

  function schedule() {
    clearTimeout(timer)
    if (mounted && automatic.value) timer = setTimeout(() => void refresh(), interval)
  }

  // 快照只呈现实际采样结果，等待本次网络请求结束后再调度下次刷新。
  async function refresh() {
    clearTimeout(timer)
    if (state.loading.value) return
    await state.load()
    if (mounted && !state.error.value) captured.value = new Date()
    schedule()
  }

  watch(automatic, enabled => {
    clearTimeout(timer)
    if (enabled) void refresh()
  })
  onMounted(() => { mounted = true; void refresh() })
  onScopeDispose(() => { mounted = false; clearTimeout(timer) })
  return { ...state, automatic, captured, refresh }
}
