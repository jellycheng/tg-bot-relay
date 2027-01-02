export interface PaginatedResult<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

export interface TgBot {
  id: number
  secret_token: string
  /** bots/list、bots/detail 返回（解密后） */
  bot_token?: string
  webhook_url?: string
  name: string
  relay_url: string
  remark: string
  status: number
  webhook_status: number
  /** 关联接入应用 app.app_id（X-App-Id） */
  app_id?: string
  created_at: string
  updated_at: string
}

export interface AdminAccount {
  id: number
  username: string
  name: string
  status: number
  is_super_admin: number
  created_at: string
  updated_at: string
}

export interface ExternalApp {
  id: number
  app_name: string
  app_id: string
  app_secret: string
  status: number
  created_at: string
  updated_at: string
}

export interface Message {
  id: number
  bot_id: number
  url: string
  method: string
  body: string
  relay_url: string
  relay_status: number
  relay_fail_count: number
  relay_count: number
  created_at: string
  updated_at: string
}