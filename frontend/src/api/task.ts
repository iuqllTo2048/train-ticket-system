import { getData } from './client'
import type { TaskInfo } from '../types/api'

export const listTasks = (signal?: AbortSignal) =>
  getData<TaskInfo[] | null>('/api/tasks', { signal }).then(data => data ?? [])
export const getTask = (id: number, signal?: AbortSignal) =>
  getData<TaskInfo>(`/api/tasks/${id}`, { signal })
