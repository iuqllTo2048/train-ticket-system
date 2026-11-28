import { getData, http, segment } from './client'
import type { CreateTrain, Order, PurchaseRequest, RecommendationQuery, RouteQuery, TaskReceipt, Train, UpdateTrain } from '../types/api'

const path = '/api/trains'
const trainPath = (id: string) => `${path}/${segment(id)}`

export const listTrains = (params: RouteQuery = {}, signal?: AbortSignal) =>
  getData<Train[] | null>(path, { params, signal }).then(data => data ?? [])
export const getTrain = (id: string, signal?: AbortSignal) => getData<Train>(trainPath(id), { signal })
export const recommendTrains = (params: RecommendationQuery, signal?: AbortSignal) =>
  getData<Train[] | null>(`${path}/recommend`, { params, signal }).then(data => data ?? [])
export const createTrain = async (body: CreateTrain) =>
  (await http.post<{ data: Train }>(path, body)).data.data
export const updateTrain = async (id: string, body: UpdateTrain) =>
  (await http.patch<{ data: Train }>(trainPath(id), body)).data.data
export const deleteTrain = (id: string) => http.delete(trainPath(id))
export const purchaseSync = async (id: string, body: PurchaseRequest) =>
  (await http.post<{ data: Order }>(`${trainPath(id)}/purchase`, body)).data.data
export const purchaseAsync = async (id: string, body: PurchaseRequest, signal?: AbortSignal) =>
  (await http.post<TaskReceipt>(`${trainPath(id)}/purchase/async`, body, { signal })).data
