import { request } from './client'
import type { LoginData } from '../types/api'

export function login(username: string, password: string) {
  return request<LoginData>('/api/manage/v1/login', {
    method: 'POST',
    body: { username, password },
    auth: false,
  })
}

export function logout() {
  return request<void>('/api/manage/v1/logout', { method: 'POST' })
}