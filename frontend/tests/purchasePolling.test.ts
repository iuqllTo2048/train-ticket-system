import assert from 'node:assert/strict'
import test from 'node:test'
import { abortableDelay, pollPurchase, PurchaseTaskFailure, PurchaseWaitLimit } from '../src/composables/purchasePolling.ts'
import type { Order, TaskInfo, TaskStatus } from '../src/types/api.ts'

const task = (status: TaskStatus, extra: Partial<TaskInfo> = {}): TaskInfo => ({
  id: 123, name: 'test', status, created_at: '', started_at: '', finished_at: '', duration: 0, error: '', ...extra,
})
const order: Order = {
  id: 1, order_no: 'TEST-ORDER', train_id: 'TEST', user_id: 'test', quantity: 2,
  unit_price_cents: 500, total_amount_cents: 1000, status: 'SUCCESS', created_at: '', updated_at: '', seat_numbers: [1, 2],
}

test('queries tasks serially and returns the backend order only after completion', async () => {
  const states = [task('pending'), task('running'), task('completed', { result_ref: 'TEST-ORDER' })]
  const observed: TaskStatus[] = []
  let active = 0
  const result = await pollPurchase({
    id: 123, signal: new AbortController().signal, intervalMs: 1,
    async readTask(id, signal) {
      assert.equal(id, 123)
      assert.equal(active++, 0)
      await abortableDelay(2, signal)
      active--
      return states.shift()!
    },
    async readOrder(ref) {
      assert.equal(ref, order.order_no)
      assert.deepEqual(observed, ['pending', 'running', 'completed'])
      return order
    },
    onTask: next => observed.push(next.status),
  })
  assert.deepEqual(result, order)
})

test('uses the backend failure and never reads an order for a failed task', async () => {
  await assert.rejects(pollPurchase({
    id: 123, signal: new AbortController().signal,
    readTask: async () => task('failed', { error: '余票不足' }),
    readOrder: async () => assert.fail('unexpected order request'),
    onTask: () => {},
  }), cause => cause instanceof PurchaseTaskFailure && cause.message === '余票不足')
})

test('the deadline interrupts an in-flight request', async () => {
  await assert.rejects(pollPurchase({
    id: 123, signal: new AbortController().signal, timeoutMs: 20,
    async readTask(_, signal) { await abortableDelay(500, signal); return task('running') },
    readOrder: async () => assert.fail('unexpected order request'),
    onTask: () => {},
  }), PurchaseWaitLimit)
})

test('stopping while waiting prevents any further task request', async () => {
  const controller = new AbortController()
  let requests = 0
  const pending = pollPurchase({
    id: 123, signal: controller.signal, intervalMs: 100,
    async readTask() { requests++; return task('running') },
    readOrder: async () => assert.fail('unexpected order request'),
    onTask: () => controller.abort(),
  })
  await assert.rejects(pending, { name: 'AbortError' })
  assert.equal(requests, 1)
})
