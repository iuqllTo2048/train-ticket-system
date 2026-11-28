import type { TaskStatus } from './types/api'

const currency = new Intl.NumberFormat('zh-CN', { style: 'currency', currency: 'CNY' })
const dateTime = new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'medium', hour12: false })
export const money = (cents: number) => currency.format(cents / 100)
export const timeLabel = (value?: string) => {
  if (!value || value.startsWith('0001-')) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : dateTime.format(date)
}

export const taskLabels: Record<TaskStatus, string> = {
  pending: '等待执行', running: '执行中', completed: '已完成', failed: '执行失败',
}
export const orderLabel = (status: string) =>
  ({ SUCCESS: '购票成功', CANCELLED: '已取消' }[status] ?? status)
