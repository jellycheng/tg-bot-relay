import { request } from './client'
import type { PaginatedResult, TgBot } from '../types/models'

export interface BotListParams {
  page?: number
  page_size?: number
  id?: number
  name?: string
  secret_token?: string
  status?: number
  app_id?: string
}

export interface BotCreateBody {
  secret_token: string
  bot_token: string
  name?: string
  relay_url?: string
  remark?: string
  app_id?: string
}

export interface BotUpdateBody {
  id: number
  secret_token?: string
  name?: string
  bot_token?: string
  relay_url?: string
  remark?: string
  /** 传入时更新；空字符串表示取消关联 */
  app_id?: string
}

export function listBots(params: BotListParams = {}) {
  return request<PaginatedResult<TgBot>>('/api/manage/v1/bots/list', {
    method: 'POST',
    body: params,
  })
}

export function getBotDetail(id: number) {
  return request<TgBot>('/api/manage/v1/bots/detail', {
    method: 'POST',
    body: { id },
  })
}

export function createBot(body: BotCreateBody) {
  return request<TgBot>('/api/manage/v1/bots', { method: 'POST', body })
}

export function updateBot(body: BotUpdateBody) {
  return request<TgBot>('/api/manage/v1/bots/update', { method: 'POST', body })
}

export function setBotStatus(id: number, status: number) {
  return request<TgBot>('/api/manage/v1/bots/status', {
    method: 'POST',
    body: { id, status },
  })
}

export function setBotWebhook(id: number) {
  return request<TgBot>('/api/manage/v1/bots/webhook', {
    method: 'POST',
    body: { id },
  })
}

export function deleteBotWebhook(id: number) {
  return request<TgBot>('/api/manage/v1/bots/webhook/delete', {
    method: 'POST',
    body: { id },
  })
}