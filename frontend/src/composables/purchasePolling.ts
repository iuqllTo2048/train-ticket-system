import type { Order, TaskInfo } from '../types/api.ts'

export class PurchaseWaitLimit extends Error {}
export class PurchaseTaskFailure extends Error {}

export const abortableDelay = (ms: number, signal: AbortSignal) => new Promise<void>((resolve, reject) => {
  if (signal.aborted) { reject(signal.reason); return }
  const onAbort = () => { clearTimeout(timer); reject(signal.reason) }
  const timer = setTimeout(() => { signal.removeEventListener('abort', onAbort); resolve() }, ms)
  signal.addEventListener('abort', onAbort, { once: true })
})

interface PollOptions {
  id: number
  signal: AbortSignal
  readTask: (id: number, signal: AbortSignal) => Promise<TaskInfo>
  readOrder: (ref: string, signal: AbortSignal) => Promise<Order>
  onTask: (task: TaskInfo) => void
  timeoutMs?: number
  intervalMs?: number
}

// 每次请求完成后才安排下一次查询。只有真实订单返回后才结束成功流程。
export async function pollPurchase(options: PollOptions): Promise<Order> {
  const { id, signal, readTask, readOrder, onTask, timeoutMs = 35_000, intervalMs = 850 } = options
  const deadline = AbortSignal.timeout(timeoutMs)
  const requestSignal = AbortSignal.any([signal, deadline])
  try {
    while (true) {
      requestSignal.throwIfAborted()
      const task = await readTask(id, requestSignal)
      requestSignal.throwIfAborted()
      onTask(task)
      if (task.status === 'failed') throw new PurchaseTaskFailure(task.error || '后台任务执行失败。')
      if (task.status === 'completed') {
        if (!task.result_ref) throw new Error('任务已完成，但服务未返回订单编号。')
        return await readOrder(task.result_ref, requestSignal)
      }
      await abortableDelay(intervalMs, requestSignal)
    }
  } catch (cause) {
    signal.throwIfAborted()
    if (deadline.aborted) throw new PurchaseWaitLimit('已达到等待上限，可以继续查询同一个任务。')
    throw cause
  }
}
