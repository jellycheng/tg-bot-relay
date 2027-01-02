/** 将后端常见英文 msg 转为界面中文 */
const MSG_ZH: Record<string, string> = {
  ok: '成功',
  'invalid request': '请求参数无效',
  'invalid username or password': '用户名或密码错误',
  'account is locked': '账号已锁定',
  'account is disabled': '账号已禁用',
  'unauthorized': '未登录或登录已失效',
  'secret_token already exists': 'Secret Token 已存在',
  'bot not found': 'Bot 不存在',
  'message not found': '消息不存在',
  'set webhook failed': '设置 Webhook 失败',
  'delete webhook failed': '取消 Webhook 失败',
  'username and password are required': '请输入用户名和密码',
  'username already exists': '用户名已存在',
  'admin not found': '管理员不存在',
  'super admin cannot be modified': '不可修改超级管理员',
  'cannot change own account status': '不能修改自己的状态',
  'super admin required': '需要超级管理员权限',
  'invalid old password': '原密码不正确',
}

const MSG_PREFIX_ZH: [string, string][] = [
  ['invalid password params: old_password and new_password are required', '请输入原密码和新密码'],
  ['invalid password params: new_password is required', '请输入新密码'],
  ['invalid password params: new_password must differ from old_password', '新密码不能与原密码相同'],
  ['invalid password params: use password change for own account', '请在个人中心修改自己的密码'],
]

export function toUserMessage(msg: string): string {
  const trimmed = msg.trim()
  const key = trimmed.toLowerCase()
  if (MSG_ZH[key]) {
    return MSG_ZH[key]
  }
  const lower = key
  for (const [prefix, zh] of MSG_PREFIX_ZH) {
    if (lower === prefix || lower.includes(prefix)) {
      return zh
    }
  }
  return trimmed
}