import { mkdir } from 'node:fs/promises'
import { expect, test, type Page } from '@playwright/test'
import type { HeapRun, Order, SeatSnapshot, Train } from '../src/types/api'

const screenshots = 'docs/screenshots'
async function capture(page: Page, name: string) {
  if (process.env.RAILWAY_CAPTURE !== '1' && process.env.RAILWAY_CAPTURE !== name) return
  await mkdir(screenshots, { recursive: true })
  await page.screenshot({ path: `${screenshots}/${name}.png`, fullPage: true, animations: 'disabled' })
}
async function trains(page: Page): Promise<Train[]> {
  const response = await page.request.get('/api/trains')
  expect(response.ok()).toBeTruthy()
  return (await response.json()).data ?? []
}

test('homepage, Trie keyboard completion, real train query and Heap recommendation', async ({ page }) => {
  const available = await trains(page)
  const route = available.find(item => /^[\p{Script=Han}]/u.test(item.from_station) && item.available_seats > 0)
  expect(route, 'a bookable Chinese-named fixture route').toBeTruthy()
  const train = route!
  await page.goto('/')
  await expect(page.getByRole('heading', { name: '下一站，出发。' })).toBeVisible()
  await expect(page.locator('.route-card').first()).toBeVisible()
  await capture(page, 'home-desktop')
  const from = page.getByRole('combobox', { name: '出发站' })
  const suggest = page.waitForResponse(response => response.url().includes('/api/stations/suggest') && response.ok())
  await from.fill(train.from_station)
  const suggestions = (await (await suggest).json()).data as string[]
  expect(suggestions).toContain(train.from_station)
  await expect(page.getByRole('option', { name: train.from_station, exact: true })).toBeVisible()
  await from.press('ArrowDown')
  await from.press('Enter')
  await expect(from).toHaveValue(suggestions[0]!)
  await from.fill(train.from_station)
  const to = page.getByRole('combobox', { name: '到达站' })
  await to.fill(train.to_station)
  await page.getByRole('option', { name: train.to_station, exact: true }).click()
  await expect(to).toHaveValue(train.to_station)
  await page.getByRole('button', { name: '查询车票' }).click()
  await expect(page).toHaveURL(/\/trains\?/)
  await expect(page.locator('.train-card').first()).toBeVisible()
  const recommendation = page.waitForResponse(response => response.url().includes('/api/trains/recommend') && response.ok())
  await page.getByRole('button', { name: 'Top-K 推荐' }).click()
  const expected = (await (await recommendation).json()).data as Train[]
  expect(expected.length).toBeGreaterThan(0)
  await expect(page.locator('.train-code strong')).toHaveText(expected.map(item => item.id))
  await capture(page, 'train-recommendations')

  const english = available.find(item => /^[A-Za-z]/.test(item.from_station))
  if (english) {
    await from.fill(english.from_station.slice(0, 2))
    await expect(page.getByRole('option', { name: english.from_station, exact: true })).toBeVisible()
    await page.getByRole('heading', { name: '车次查询' }).click()
    await expect(from).toHaveAttribute('aria-expanded', 'false')
    await page.getByRole('button', { name: '清除出发站' }).click()
    await expect(from).toHaveValue('')
  }
})

test('lab panels render live snapshots and play recorded Trie and Heap steps', async ({ page }) => {
  const [train] = await trains(page)
  expect(train).toBeTruthy()
  await page.goto('/lab')
  await expect(page.getByRole('heading', { name: '运行总览' })).toBeVisible()
  await expect(page.getByRole('heading', { name: /Ring Queue/ })).toBeVisible()
  await expect(page.getByRole('heading', { name: /Worker Pool/ })).toBeVisible()
  await capture(page, 'lab-runtime')
  await page.getByRole('checkbox', { name: '自动刷新' }).uncheck()
  await page.getByRole('button', { name: '线性' }).click()
  await expect(page.getByRole('group', { name: '物理数组' })).toBeVisible()
  const live = page.waitForResponse(response => response.url().includes('/api/visualization/runtime') && response.ok())
  await page.getByRole('button', { name: '手动刷新' }).click()
  await live

  await page.getByRole('link', { name: '任务管理器' }).click()
  await expect(page.getByRole('heading', { name: 'TaskManager' })).toBeVisible()
  await page.getByRole('link', { name: 'Trie 站点索引' }).click()
  await expect(page.getByRole('button', { name: '节点 根', exact: true })).toBeVisible()
  await page.getByLabel('站名搜索前缀').fill(Array.from(train!.from_station)[0]!)
  await page.getByRole('button', { name: '运行前缀搜索' }).click()
  await page.getByRole('button', { name: '下一步' }).click()
  await expect(page.locator('.graph-node.matched')).toHaveCount(1)
  await page.getByRole('button', { name: '放大' }).click()
  await expect(page.getByText('125%', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: '节点 根', exact: true }).click()
  await expect(page.getByText(/is_end false/)).toBeVisible()
  await capture(page, 'lab-trie')
  await page.getByLabel('速度').selectOption('4')
  const step = await page.locator('.trace-position').textContent()
  await page.getByRole('button', { name: '自动播放' }).click()
  await expect(page.locator('.trace-position')).not.toHaveText(step ?? '')

  await page.getByRole('link', { name: 'Heap Top-K' }).click()
  const heapResponse = page.waitForResponse(response => response.url().includes('/api/visualization/heap') && response.ok())
  await page.getByRole('button', { name: '运行推荐' }).click()
  const heap: HeapRun = (await (await heapResponse).json()).data
  const firstNonEmpty = heap.trace?.steps?.findIndex(item => !!item.data?.length) ?? -1
  expect(firstNonEmpty).toBeGreaterThan(0)
  for (let i = 0; i < firstNonEmpty; i++) await page.getByRole('button', { name: '下一步' }).click()
  await expect(page.getByRole('group', { name: '堆的完全二叉树', exact: true })).toBeVisible()
  await expect(page.locator('.recommendation-results li strong')).toHaveText(heap.results.map(item => item.id))
  await capture(page, 'lab-heap')

  await page.getByRole('link', { name: 'Bitmap 座位图' }).click()
  await expect(page.getByRole('heading', { name: 'Bitmap 座位图' })).toBeVisible()
  await expect(page.getByRole('group', { name: '位图数组' })).toBeVisible()
  const snapshot: SeatSnapshot = (await (await page.request.get(`/api/visualization/bitmap/${encodeURIComponent(train!.id)}`)).json()).data
  await expect(page.getByRole('button', { name: `bit 0 等于 ${Number(snapshot.bitmap.bits[0])}` })).toBeVisible()
  await page.getByRole('button', { name: '预演分配' }).click()
  await expect(page.getByRole('heading', { name: '分配预演结果' })).toBeVisible()
  const after: SeatSnapshot = (await (await page.request.get(`/api/visualization/bitmap/${encodeURIComponent(train!.id)}`)).json()).data
  expect(after.bitmap.bits).toEqual(snapshot.bitmap.bits)
  await capture(page, 'lab-bitmap')
})

test('responsive routes stay in the viewport and have no page errors', async ({ page }) => {
  const train = (await trains(page))[0]!
  const routes = [
    ['/', '下一站，出发。'], ['/trains', '车次查询'], ['/orders', '我的订单'], ['/admin/trains', '车次管理'],
    [`/booking/${encodeURIComponent(train.id)}`, '确认购票'], ['/lab', '运行总览'], ['/lab/tasks', 'TaskManager'],
    ['/lab/trie', 'Trie 站点索引'], ['/lab/heap', 'Heap Top-K'], ['/lab/bitmap', 'Bitmap 座位图'],
  ]
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  page.on('console', message => { if (message.type() === 'error') errors.push(message.text()) })
  for (const width of [390, 768, 1440, 1920]) {
    await page.setViewportSize({ width, height: 920 })
    for (const [url, heading] of routes) {
      await page.goto(url)
      await expect(page.getByRole('heading', { name: heading, exact: true })).toBeVisible()
      await expect(page.locator('.spin')).toHaveCount(0)
      await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width + 1)
      if (url === '/' && width === 390) {
        await expect(page.locator('.route-card').first()).toBeVisible()
        await capture(page, 'home-mobile')
        await page.getByRole('button', { name: '打开导航' }).click()
        await expect(page.getByRole('navigation', { name: '主导航' })).toBeVisible()
      }
    }
  }
  expect(errors).toEqual([])
})

test('isolated database CRUD and purchase from one click to the real order', async ({ page }) => {
  test.skip(process.env.RAILWAY_WRITE_TESTS !== '1', 'Opt in to creating a dedicated test train and order')
  const token = Date.now().toString(36).toUpperCase()
  const bookingId = `QA-BUY-${token}`
  const editableId = `QA-CRUD-${token}`
  const userId = `QA-USER-${token}`
  await page.goto('/admin/trains')
  await expect(page.getByRole('heading', { name: '车次管理' })).toBeVisible()

  async function addTrain(id: string, seats: number) {
    await page.getByRole('button', { name: '新增车次' }).click()
    const dialog = page.getByRole('dialog', { name: '新增车次' })
    await dialog.getByLabel('车次编号').fill(id)
    await dialog.getByLabel('出发站').fill(`验收东-${token}`)
    await dialog.getByLabel('到达站').fill(`验收北-${token}`)
    await dialog.getByLabel('票价（分）').fill('4895')
    await dialog.getByLabel('总座位数').fill(String(seats))
    await dialog.getByRole('button', { name: '保存' }).click()
    await expect(page.getByRole('rowheader', { name: id, exact: true })).toBeVisible()
  }

  await addTrain(editableId, 3)
  await page.getByRole('button', { name: `编辑 ${editableId}` }).click()
  const edit = page.getByRole('dialog', { name: '修改车次' })
  await edit.getByLabel('票价（分）').fill('5295')
  await edit.getByRole('button', { name: '保存' }).click()
  await expect(page.getByRole('row').filter({ hasText: editableId })).toContainText('52.95')
  await page.getByRole('button', { name: `删除 ${editableId}` }).click()
  await page.getByRole('button', { name: '确认删除' }).click()
  await expect(page.getByRole('rowheader', { name: editableId, exact: true })).toHaveCount(0)

  await addTrain(bookingId, 2)
  await page.getByRole('button', { name: /演示用户/ }).click()
  const user = page.getByRole('dialog', { name: '设置演示用户' })
  await user.getByLabel('演示用户 ID').fill(userId)
  await user.getByRole('button', { name: '保存' }).click()
  await page.goto(`/booking/${bookingId}`)
  await expect(page.getByRole('button', { name: /座位 1，空闲/ })).toBeVisible()
  await page.getByRole('spinbutton', { name: '购买数量', exact: true }).fill('2')
  await page.getByRole('button', { name: '预演座位分配' }).click()
  await expect(page.getByText(/预演座位 1、2/)).toBeVisible()
  const post = page.waitForResponse(response => response.url().endsWith('/purchase/async') && response.request().method() === 'POST')
  await page.getByRole('button', { name: '提交购票' }).click()
  const accepted = await post
  expect(accepted.status()).toBe(202)
  const receipt = await accepted.json()
  await expect(page.getByText(`购票成功 · 任务 #${receipt.task_id}`)).toBeVisible()
  await expect(page.getByRole('button', { name: /座位 1，已占用/ })).toBeVisible()
  const orders: Order[] = (await (await page.request.get(`/api/orders?user_id=${userId}`)).json()).data
  expect(orders).toHaveLength(1)
  expect(orders[0]).toMatchObject({ train_id: bookingId, user_id: userId, quantity: 2, total_amount_cents: 9790, seat_numbers: [1, 2] })
  await expect(page.getByRole('region', { name: '购票结果' })).toContainText('97.90')
  await capture(page, 'booking-result')
  await page.getByRole('link', { name: '查看详情' }).click()
  await expect(page.getByRole('heading', { name: '订单详情' })).toBeVisible()
  await expect(page.getByRole('article').getByText(orders[0]!.order_no, { exact: true })).toBeVisible()
  await page.getByRole('link', { name: '我的订单' }).first().click()
  await expect(page).toHaveURL(/\/orders$/)
  await expect(page.getByRole('article').getByText(orders[0]!.order_no, { exact: true })).toBeVisible()
  await page.goto('/lab/tasks')
  await expect(page.getByRole('link', { name: orders[0]!.order_no })).toBeVisible()
  await page.getByRole('button', { name: `#${receipt.task_id}`, exact: true }).click()
  await expect(page.getByRole('heading', { name: `任务 #${receipt.task_id}` })).toBeVisible()
  await capture(page, 'lab-tasks')

  await page.goto('/admin/trains')
  await page.getByRole('button', { name: `删除 ${bookingId}` }).click()
  const conflict = page.waitForResponse(response => response.request().method() === 'DELETE' && response.url().endsWith(bookingId))
  await page.getByRole('button', { name: '确认删除' }).click()
  expect((await conflict).status()).toBe(409)
  await expect(page.getByRole('alert')).toContainText('有关联的购票记录')

  const orderNo = orders[0]!.order_no
  const orderPath = `/api/orders/${encodeURIComponent(orderNo)}`
  const cancelPath = `${orderPath}/cancel`
  const bitmapPath = `/api/visualization/bitmap/${bookingId}`
  const wrongOwner = await page.request.post(cancelPath, { data: { user_id: userId.toLowerCase() } })
  expect(wrongOwner.status()).toBe(404)
  expect((await (await page.request.get(bitmapPath)).json()).data.bitmap.bits).toEqual([true, true])

  await page.goto('/orders')
  await page.getByLabel('订单编号').fill(orderNo)
  await page.getByRole('button', { name: '查找订单' }).click()
  await page.getByRole('button', { name: '申请退票' }).click()
  const refundDialog = page.getByRole('dialog', { name: '确认退票' })
  await expect(refundDialog).toContainText('2 张票将全部退回')
  await refundDialog.getByRole('button', { name: '保留车票' }).click()
  await expect(page.getByRole('button', { name: '申请退票' })).toBeVisible()
  await page.getByRole('button', { name: '申请退票' }).click()
  const firstCancel = page.waitForRequest(request => request.method() === 'POST' && request.url().endsWith(cancelPath))
  await refundDialog.getByRole('button', { name: '确认退票' }).click()
  await firstCancel
  const retries = await Promise.all(Array.from({ length: 7 }, () =>
    page.request.post(cancelPath, { data: { user_id: userId } }),
  ))
  for (const response of retries) {
    expect(response.status()).toBe(200)
    expect((await response.json()).data.status).toBe('CANCELLED')
  }
  await expect(page.getByText('退票成功，座位已释放，可重新预订。')).toBeVisible()
  await expect(page.getByText('已退票', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: '申请退票' })).toHaveCount(0)
  const freed: SeatSnapshot = (await (await page.request.get(bitmapPath)).json()).data
  expect(freed.available_seats).toBe(2)
  expect(freed.bitmap.bits).toEqual([false, false])
  const refunded: Order = (await (await page.request.get(orderPath)).json()).data
  expect(refunded).toMatchObject({ status: 'CANCELLED', total_amount_cents: 9790, quantity: 2 })
  expect(refunded.seat_numbers ?? []).toEqual([])
  await capture(page, 'refund-result')

  const bookAgain = await page.request.post(`/api/trains/${bookingId}/purchase`, { data: { user_id: `${userId}-REB`, quantity: 2 } })
  expect(bookAgain.status()).toBe(201)
  expect((await bookAgain.json()).data.seat_numbers).toEqual([1, 2])
  expect((await page.request.post(cancelPath, { data: { user_id: userId } })).status()).toBe(200)
  const repurchased: SeatSnapshot = (await (await page.request.get(bitmapPath)).json()).data
  expect(repurchased.available_seats).toBe(0)
  expect(repurchased.bitmap.bits).toEqual([true, true])
  console.log(`Isolated fixture retained: ${bookingId}, ${userId}`)
})
