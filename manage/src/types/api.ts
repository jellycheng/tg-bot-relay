/** 与后端 pkg/response 一致 */
export interface ApiResponse<T = unknown> {
  code: number
  msg: string
  data?: T
}

export interface AdminProfile {
  id: number
  username: string
  name: string
  status: number
  is_super_admin: number
}

export interface LoginData {
  token: string
  expires_at: string
  admin: AdminProfile
}