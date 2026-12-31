import { message } from 'antd'

export async function copyText(text: string, successTip = '已复制'): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text)
    message.success(successTip)
    return true
  } catch {
    message.error('复制失败')
    return false
  }
}