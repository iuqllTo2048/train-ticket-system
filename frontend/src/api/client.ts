import axios, { type AxiosRequestConfig } from 'axios'

export const http = axios.create({ timeout: 9000, headers: { Accept: 'application/json' } })

export function errorMessage(error: unknown): string {
  if (axios.isAxiosError<{ error?: string; message?: string }>(error)) {
    const data = error.response?.data
    if (data?.error || data?.message) return data.error ?? data.message ?? ''
    if (error.code === 'ECONNABORTED' || error.code === 'ETIMEDOUT') return '请求超时，请检查连接后再试。'
    if (!error.response || error.response.status === 502) return '暂时无法连接铁路服务，请确认后端已启动。'
    return `铁路服务返回 HTTP ${error.response.status}，请稍后重试。`
  }
  return error instanceof Error ? error.message : '发生未知错误，请稍后重试。'
}

export async function getData<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
  return (await http.get<{ data: T }>(url, config)).data.data
}

export const segment = encodeURIComponent
