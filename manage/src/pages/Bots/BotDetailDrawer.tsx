import { EditOutlined } from '@ant-design/icons'
import { Button, Descriptions, Drawer, Space, Spin, Tag, Typography } from 'antd'
import {
  BOT_STATUS_LABEL,
  WEBHOOK_STATUS_COLOR,
  WEBHOOK_STATUS_LABEL,
} from '../../constants/status'
import type { TgBot } from '../../types/models'
import { formatDateTime } from '../../utils/format'

interface BotDetailDrawerProps {
  bot: TgBot | null
  botId?: number | null
  loading?: boolean
  open: boolean
  onClose: () => void
  onEdit: (bot: TgBot) => void
  setWebhookLoading?: boolean
  deleteWebhookLoading?: boolean
  onSetWebhook: (bot: TgBot) => void
  onDeleteWebhook: (bot: TgBot) => void
  formatApp?: (appId?: string) => string
}

export function BotDetailDrawer({
  bot,
  botId,
  loading,
  open,
  onClose,
  onEdit,
  setWebhookLoading,
  deleteWebhookLoading,
  onSetWebhook,
  onDeleteWebhook,
  formatApp,
}: BotDetailDrawerProps) {
  return (
    <Drawer
      title={bot ? `Bot #${bot.id}` : botId ? `Bot #${botId}` : 'Bot 详情'}
      open={open}
      onClose={onClose}
      width={480}
      destroyOnHidden
      extra={
        bot ? (
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => {
              onEdit(bot)
              onClose()
            }}
          >
            编辑
          </Button>
        ) : null
      }
    >
      <Spin spinning={Boolean(loading)}>
      {bot && (
        <>
          <Descriptions column={1} size="small" bordered>
            <Descriptions.Item label="名称">{bot.name || '—'}</Descriptions.Item>
            <Descriptions.Item label="Secret Token">
              <Typography.Text code copyable={{ text: bot.secret_token }}>
                {bot.secret_token}
              </Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label="Bot Token">
              {bot.bot_token ? (
                <Typography.Text code copyable={{ text: bot.bot_token }}>
                  {bot.bot_token}
                </Typography.Text>
              ) : (
                '—'
              )}
            </Descriptions.Item>
            <Descriptions.Item label="Webhook 地址">
              {bot.webhook_url ? (
                <Typography.Text code copyable={{ text: bot.webhook_url }}>
                  {bot.webhook_url}
                </Typography.Text>
              ) : (
                '—'
              )}
            </Descriptions.Item>
            <Descriptions.Item label="中转地址">
              {bot.relay_url ? (
                <Typography.Link href={bot.relay_url} target="_blank" rel="noreferrer">
                  {bot.relay_url}
                </Typography.Link>
              ) : (
                '—'
              )}
            </Descriptions.Item>
            <Descriptions.Item label="接入应用">
              {formatApp ? formatApp(bot.app_id) : bot.app_id ? `#${bot.app_id}` : '—'}
            </Descriptions.Item>
            <Descriptions.Item label="备注">{bot.remark || '—'}</Descriptions.Item>
            <Descriptions.Item label="创建时间">
              {formatDateTime(bot.created_at)}
            </Descriptions.Item>
            <Descriptions.Item label="更新时间">
              {formatDateTime(bot.updated_at)}
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag color={bot.status === 1 ? 'green' : 'default'}>
                {BOT_STATUS_LABEL[bot.status] ?? bot.status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Webhook状态">
              <Tag color={WEBHOOK_STATUS_COLOR[bot.webhook_status] ?? 'default'}>
                {WEBHOOK_STATUS_LABEL[bot.webhook_status] ?? bot.webhook_status}
              </Tag>
            </Descriptions.Item>
          </Descriptions>

          <Space style={{ marginTop: 24 }} wrap>
            <Button
              type="primary"
              loading={setWebhookLoading}
              onClick={() => onSetWebhook(bot)}
            >
              设置 Webhook
            </Button>
            <Button
              loading={deleteWebhookLoading}
              onClick={() => onDeleteWebhook(bot)}
            >
              取消 Webhook
            </Button>
          </Space>
        </>
      )}
      </Spin>
    </Drawer>
  )
}