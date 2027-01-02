export const APP_STATUS_LABEL: Record<number, string> = {
  0: '停用',
  1: '启用',
}

export const BOT_STATUS = {
  disabled: 0,
  enabled: 1,
} as const

export const BOT_STATUS_LABEL: Record<number, string> = {
  0: '停用',
  1: '启用',
}

export const WEBHOOK_STATUS_LABEL: Record<number, string> = {
  0: '待设置',
  1: '设置成功',
  2: '设置失败',
  3: '已取消',
}

export const WEBHOOK_STATUS_COLOR: Record<
  number,
  'default' | 'success' | 'error' | 'warning' | 'processing'
> = {
  0: 'default',
  1: 'success',
  2: 'error',
  3: 'warning',
}

export const ADMIN_STATUS_LABEL: Record<number, string> = {
  0: '禁用',
  1: '正常',
}

export const MESSAGE_RELAY_STATUS_LABEL: Record<number, string> = {
  0: '待中转',
  1: '中转成功',
  2: '中转失败',
}

export const MESSAGE_RELAY_STATUS_COLOR: Record<
  number,
  'default' | 'success' | 'error' | 'processing'
> = {
  0: 'processing',
  1: 'success',
  2: 'error',
}