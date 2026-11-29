import { getData, http, segment } from './client'
import type { Order } from '../types/api'

export const listOrders = (user_id: string, signal?: AbortSignal) =>
  getData<Order[] | null>('/api/orders', { params: { user_id }, signal }).then(data => data ?? [])
export const getOrder = (orderNo: string, signal?: AbortSignal) =>
  getData<Order>(`/api/orders/${segment(orderNo)}`, { signal })
export const cancelOrder = async (orderNo: string, userId: string) =>
  (await http.post<{ data: Order }>(`/api/orders/${segment(orderNo)}/cancel`, { user_id: userId })).data.data
