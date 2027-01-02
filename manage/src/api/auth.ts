import { request } from './client'
import type { LoginData } from '../types/api'
import type { AdminAccount } from '../types/models'

export function login(username: string, password: string) {
  return request<LoginData>('/api/manage/v1/login', {
    method: 'POST',
    body: { username, password },
    auth: false,
  })
}

export function getMe(signal?: AbortSignal) {
  return request<AdminAccount>('/api/manage/v1/admins/me', {
    method: 'POST',
    body: {},
    signal,
  })
}

export function logout() {
  return request<void>('/api/manage/v1/logout', { method: 'POST' })
}