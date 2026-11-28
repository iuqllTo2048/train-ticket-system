import { computed, onScopeDispose, ref, watch, type Ref } from 'vue'

export function useTracePlayer<T>(steps: Readonly<Ref<T[]>>) {
  const index = ref(0)
  const speed = ref(1)
  const playing = ref(false)
  const current = computed(() => steps.value[index.value])
  let timer: ReturnType<typeof setTimeout> | undefined

  function stop() {
    clearTimeout(timer)
    playing.value = false
  }
  function reset() { stop(); index.value = 0 }
  function move(offset: number) {
    stop()
    index.value = Math.max(0, Math.min(index.value + offset, Math.max(0, steps.value.length - 1)))
  }
  function schedule() {
    clearTimeout(timer)
    if (!playing.value) return
    if (index.value >= steps.value.length - 1) { stop(); return }
    timer = setTimeout(() => { index.value++; schedule() }, 850 / speed.value)
  }
  // 步数严格对应服务返回的 Trace 数组。
  function toggle() {
    if (playing.value) { stop(); return }
    if (steps.value.length < 2) return
    if (index.value === steps.value.length - 1) index.value = 0
    playing.value = true
    schedule()
  }
  watch(steps, reset)
  watch(speed, schedule)
  onScopeDispose(stop)
  return { index, speed, playing, current, move, reset, toggle }
}
