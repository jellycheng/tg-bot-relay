import { request } from './client'
import type { AdminAccount, PaginatedResult } from '../types/models'

export interface AdminListParams {
  page?: number
  page_size?: number
  name?: string
  username?: string
  status?: number
  is_super_admin?: number
  start_time?: string
  end_time?: string
  updated_start_time?: string
  updated_end_time?: string
}

export function listAdmins(params: AdminListParams = {}) {
  return request<PaginatedResult<AdminAccount>>('/api/manage/v1/admins', {
    method: 'POST',
    body: params,
  })
}

export function getAdminDetail(id: number) {
  return request<AdminAccount>('/api/manage/v1/admins/detail', {
    method: 'POST',
    body: { id },
  })
}

export interface AdminCreateBody {
  username: string
  password: string
  name?: string
}

export function createAdmin(body: AdminCreateBody) {
  return request<AdminAccount>('/api/manage/v1/admins/create', {
    method: 'POST',
    body,
  })
}

export function setAdminStatus(id: number, status: number) {
  return request<AdminAccount>('/api/manage/v1/admins/status', {
    method: 'POST',
    body: { id, status },
  })
}

export function changeOwnName(name: string) {
  return request<AdminAccount>('/api/manage/v1/admins/name/change', {
    method: 'POST',
    body: { name },
  })
}

export function changePassword(oldPassword: string, newPassword: string) {
  return request<void>('/api/manage/v1/admins/password/change', {
    method: 'POST',
    body: { old_password: oldPassword, new_password: newPassword },
  })
}

export function resetAdminPassword(id: number, newPassword: string) {
  return request<AdminAccount>('/api/manage/v1/admins/password/reset', {
    method: 'POST',
    body: { id, new_password: newPassword },
  })
}