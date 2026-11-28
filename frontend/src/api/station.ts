import { getData } from './client'

export const suggestStations = (prefix: string, signal?: AbortSignal) =>
  getData<string[] | null>('/api/stations/suggest', { params: { prefix, limit: 8 }, signal }).then(data => data ?? [])
