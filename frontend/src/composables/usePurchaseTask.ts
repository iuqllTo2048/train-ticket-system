import { onScopeDispose, ref } from 'vue'
import axios from 'axios'
import { errorMessage } from '../api/client'
import { getOrder } from '../api/order'
import { getTask } from '../api/task'
import { purchaseAsync } from '../api/train'
import type { Order, TaskInfo, TaskReceipt } from '../types/api'
import { pollPurchase, PurchaseTaskFailure } from './purchasePolling'

type Phase = 'idle' | 'submitting' | 'waiting' | 'paused' | 'failed' | 'success' | 'unknown'

export function usePurchaseTask(trainId: string, onSuccess: () => void) {
  const taskId = ref<number>()
  const task = ref<TaskInfo>()
  const order = ref<Order>()
  const phase = ref<Phase>('idle')
  const error = ref('')
  let storeKey = ''
  let controller: AbortController | undefined

  function reset() {
    controller?.abort()
    taskId.value = undefined
    task.value = undefined
    order.value = undefined
    error.value = ''
    phase.value = 'idle'
  }

  function restore(userId: string) {
    reset()
    storeKey = `xingyuan-purchase:${JSON.stringify([trainId, userId])}`
    const saved = sessionStorage.getItem(storeKey)
    if (saved === 'unknown') phase.value = 'unknown'
    else if (saved && Number.isSafeInteger(Number(saved)) && Number(saved) > 0) {
      taskId.value = Number(saved)
      phase.value = 'paused'
    }
  }

  function rememberTask(id: number) {
    taskId.value = id
    sessionStorage.setItem(storeKey, String(id))
  }

  async function follow(id: number, signal: AbortSignal) {
    phase.value = 'waiting'
    error.value = ''
    try {
      const result = await pollPurchase({ id, signal, readTask: getTask, readOrder: getOrder, onTask: next => { task.value = next } })
      if (signal.aborted) return
      order.value = result
      phase.value = 'success'
      sessionStorage.removeItem(storeKey)
      onSuccess()
    } catch (cause) {
      if (signal.aborted) return
      error.value = errorMessage(cause)
      if (cause instanceof PurchaseTaskFailure) {
        phase.value = 'failed'
        sessionStorage.removeItem(storeKey)
        return
      }
      phase.value = 'paused'
    }
  }

  async function submit(user_id: string, quantity: number) {
    if (phase.value !== 'idle' && phase.value !== 'failed') return
    reset()
    phase.value = 'submitting'
    const next = new AbortController()
    controller = next
    // 在发送前记录结果待确认，页面离开或网络中断时避免无意重复下单。
    sessionStorage.setItem(storeKey, 'unknown')
    try {
      const receipt = await purchaseAsync(trainId, { user_id, quantity }, next.signal)
      if (next.signal.aborted) return
      if (!Number.isSafeInteger(receipt.task_id) || receipt.task_id <= 0) {
        throw new Error('服务未返回有效任务编号。')
      }
      rememberTask(receipt.task_id)
      await follow(receipt.task_id, next.signal)
    } catch (cause) {
      if (next.signal.aborted) return
      error.value = errorMessage(cause)
      if (axios.isAxiosError<Partial<TaskReceipt>>(cause) && cause.response) {
        const id = cause.response.data?.task_id
        if (id && Number.isSafeInteger(id) && id > 0) {
          rememberTask(id)
          phase.value = 'paused'
          return
        }
        if ([400, 404, 409, 422, 503].includes(cause.response.status)) {
          sessionStorage.removeItem(storeKey)
          phase.value = 'failed'
          return
        }
      }
      phase.value = 'unknown'
    }
  }

  function resume() {
    if (phase.value !== 'paused' || !taskId.value) return
    const next = new AbortController()
    controller = next
    void follow(taskId.value, next.signal)
  }

  function stopWaiting() {
    if (phase.value !== 'waiting') return
    controller?.abort()
    phase.value = 'paused'
  }

  function startAnother() {
    if (phase.value !== 'success' && phase.value !== 'unknown') return
    sessionStorage.removeItem(storeKey)
    reset()
  }

  onScopeDispose(() => controller?.abort())
  return { phase, taskId, task, order, error, restore, submit, resume, stopWaiting, startAnother }
}
