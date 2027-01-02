import { Descriptions, Drawer, Spin, Tag, Typography } from 'antd'
import {
  MESSAGE_RELAY_STATUS_COLOR,
  MESSAGE_RELAY_STATUS_LABEL,
} from '../../constants/status'
import type { Message } from '../../types/models'
import { formatDateTime } from '../../utils/format'

interface MessageDetailDrawerProps {
  message: Message | null
  messageId?: number | null
  loading?: boolean
  open: boolean
  onClose: () => void
}

export function MessageDetailDrawer({
  message,
  messageId,
  loading,
  open,
  onClose,
}: MessageDetailDrawerProps) {
  const title = message
    ? `消息 #${message.id}`
    : messageId
      ? `消息 #${messageId}`
      : '消息详情'

  return (
    <Drawer
      title={title}
      open={open}
      onClose={onClose}
      width={560}
      destroyOnHidden
    >
      <Spin spinning={Boolean(loading)}>
      {message && (
        <>
          <Descriptions column={1} size="small" bordered>
            <Descriptions.Item label="ID">{message.id}</Descriptions.Item>
            <Descriptions.Item label="Bot ID">{message.bot_id}</Descriptions.Item>
            <Descriptions.Item label="中转状态">
              <Tag color={MESSAGE_RELAY_STATUS_COLOR[message.relay_status] ?? 'default'}>
                {MESSAGE_RELAY_STATUS_LABEL[message.relay_status] ?? message.relay_status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="累计中转">{message.relay_count}</Descriptions.Item>
            <Descriptions.Item label="失败次数">{message.relay_fail_count}</Descriptions.Item>
            <Descriptions.Item label="方法">{message.method || '—'}</Descriptions.Item>
            <Descriptions.Item label="URL">
              <Typography.Text copyable={message.url ? { text: message.url } : undefined}>
                {message.url || '—'}
              </Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label="中转地址">
              {message.relay_url ? (
                <Typography.Link href={message.relay_url} target="_blank" rel="noreferrer">
                  {message.relay_url}
                </Typography.Link>
              ) : (
                '—'
              )}
            </Descriptions.Item>
            <Descriptions.Item label="创建时间">
              {formatDateTime(message.created_at)}
            </Descriptions.Item>
            <Descriptions.Item label="更新时间">
              {formatDateTime(message.updated_at)}
            </Descriptions.Item>
          </Descriptions>
          <Typography.Title level={5} style={{ marginTop: 20, marginBottom: 8 }}>
            Body
          </Typography.Title>
          <Typography.Paragraph
            copyable={message.body ? { text: message.body } : undefined}
            style={{
              maxHeight: 360,
              overflow: 'auto',
              marginBottom: 0,
              padding: 12,
              background: 'rgba(0,0,0,0.02)',
              borderRadius: 6,
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-all',
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
              fontSize: 12,
            }}
          >
            {message.body?.trim() || '（空）'}
          </Typography.Paragraph>
        </>
      )}
      </Spin>
    </Drawer>
  )
}