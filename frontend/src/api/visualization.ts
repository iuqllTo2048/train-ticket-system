import { getData, segment } from './client'
import type { HeapRun, RecommendationQuery, RuntimeSnapshot, SeatPreview, SeatSnapshot, TrieNode, TrieRun } from '../types/api'

const path = '/api/visualization'
const bitmapPath = (id: string) => `${path}/bitmap/${segment(id)}`

export const getRuntime = (signal?: AbortSignal) => getData<RuntimeSnapshot>(`${path}/runtime`, { signal })
export const getTrie = (signal?: AbortSignal) => getData<TrieNode>(`${path}/trie`, { signal })
export const traceTrie = (prefix: string, limit: number, signal?: AbortSignal) =>
  getData<TrieRun>(`${path}/trie/trace`, { params: { prefix, limit }, signal })
export const traceHeap = (params: RecommendationQuery, signal?: AbortSignal) =>
  getData<HeapRun>(`${path}/heap`, { params, signal })
export const getBitmap = (id: string, signal?: AbortSignal) =>
  getData<SeatSnapshot>(bitmapPath(id), { signal })
export const previewBitmap = (id: string, quantity: number, signal?: AbortSignal) =>
  getData<SeatPreview>(`${bitmapPath(id)}/preview`, { params: { quantity }, signal })
