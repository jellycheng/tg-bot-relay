import { request } from './client'

export interface DashboardStats {
  bot_total: number
  bot_enabled: number
  webhook_success: number
  admin_total: number
}

export function getDashboardStats(signal?: AbortSignal) {
  return request<DashboardStats>('/api/manage/v1/dashboard/stats', {
    method: 'POST',
    body: {},
    signal,
  })
}