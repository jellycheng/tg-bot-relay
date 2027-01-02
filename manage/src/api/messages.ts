import { request } from './client'
import type { Message, PaginatedResult } from '../types/models'

export interface MessageListParams {
  page?: number
  page_size?: number
  bot_id?: number
  relay_status?: number
  start_time?: string
  end_time?: string
  updated_start_time?: string
  updated_end_time?: string
}

export function listMessages(params: MessageListParams = {}) {
  return request<PaginatedResult<Message>>('/api/manage/v1/messages/list', {
    method: 'POST',
    body: params,
  })
}

export function getMessageDetail(id: number) {
  return request<Message>('/api/manage/v1/messages/detail', {
    method: 'POST',
    body: { id },
  })
}