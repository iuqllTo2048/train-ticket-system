import { onScopeDispose, ref, shallowRef } from 'vue'
import { errorMessage } from '../api/client'

export function useRequest<T>(request: (signal: AbortSignal) => Promise<T>) {
  const data = shallowRef<T>()
  const loading = ref(false)
  const error = ref('')
  let controller: AbortController | undefined

  function clear() {
    controller?.abort()
    data.value = undefined
    error.value = ''
    loading.value = false
  }

  async function load(reset = false) {
    controller?.abort()
    const next = new AbortController()
    controller = next
    if (reset) data.value = undefined
    loading.value = true
    error.value = ''
    try {
      const result = await request(next.signal)
      if (!next.signal.aborted) data.value = result
    } catch (cause) {
      if (!next.signal.aborted) error.value = errorMessage(cause)
    } finally {
      if (!next.signal.aborted) loading.value = false
    }
  }

  onScopeDispose(() => controller?.abort())
  return { data, loading, error, load, clear }
}
