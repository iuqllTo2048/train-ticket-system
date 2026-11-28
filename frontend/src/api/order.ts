import { getData, segment } from './client'
import type { Order } from '../types/api'

export const listOrders = (user_id: string, signal?: AbortSignal) =>
  getData<Order[] | null>('/api/orders', { params: { user_id }, signal }).then(data => data ?? [])
export const getOrder = (orderNo: string, signal?: AbortSignal) =>
  getData<Order>(`/api/orders/${segment(orderNo)}`, { signal })
