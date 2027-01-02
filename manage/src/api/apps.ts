import type { PaginatedResult } from '../types/models'
import type { ExternalApp } from '../types/models'
import { request } from './client'

export interface AppListParams {
  page?: number
  page_size?: number
  id?: number
  app_name?: string
  app_id?: string
  status?: number
}

export interface AppSimpleOption {
  /** 接入方 app.app_id（X-App-Id），与 tg_bot.app_id 一致 */
  app_id: string
  app_name: string
  status: number
}

export function listAppsSimple() {
  return request<{ list: AppSimpleOption[] }>('/api/manage/v1/apps/simple-list', {
    method: 'POST',
    body: {},
  })
}

export function listApps(params: AppListParams = {}) {
  return request<PaginatedResult<ExternalApp>>('/api/manage/v1/apps/list', {
    method: 'POST',
    body: params,
  })
}

export function getAppDetail(id: number) {
  return request<ExternalApp>('/api/manage/v1/apps/detail', {
    method: 'POST',
    body: { id },
  })
}

export function createApp(body: { app_name?: string } = {}) {
  return request<ExternalApp>('/api/manage/v1/apps', { method: 'POST', body })
}

export function updateAppName(id: number, app_name: string) {
  return request<ExternalApp>('/api/manage/v1/apps/update', {
    method: 'POST',
    body: { id, app_name },
  })
}

export function setAppStatus(id: number, status: number) {
  return request<ExternalApp>('/api/manage/v1/apps/status', {
    method: 'POST',
    body: { id, status },
  })
}