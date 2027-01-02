import { EditOutlined } from '@ant-design/icons'
import { Button, Descriptions, Drawer, Spin, Tag, Typography } from 'antd'
import { APP_STATUS_LABEL } from '../../constants/status'
import type { ExternalApp } from '../../types/models'
import { formatDateTime } from '../../utils/format'

interface AppDetailDrawerProps {
  app: ExternalApp | null
  appId?: number | null
  loading?: boolean
  open: boolean
  onClose: () => void
  onEditName: (app: ExternalApp) => void
}

export function AppDetailDrawer({
  app,
  appId,
  loading,
  open,
  onClose,
  onEditName,
}: AppDetailDrawerProps) {
  return (
    <Drawer
      title={
        app ? `应用 #${app.id}` : appId ? `应用 #${appId}` : '应用详情'
      }
      open={open}
      onClose={onClose}
      width={480}
      destroyOnHidden
      extra={
        app ? (
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => {
              onEditName(app)
              onClose()
            }}
          >
            修改名称
          </Button>
        ) : null
      }
    >
      <Spin spinning={Boolean(loading)}>
        {app && (
          <Descriptions column={1} size="small" bordered>
            <Descriptions.Item label="名称">
              {app.app_name || '—'}
            </Descriptions.Item>
            <Descriptions.Item label="App ID (X-App-Id)">
              <Typography.Text code copyable={{ text: app.app_id }}>
                {app.app_id}
              </Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label="App Secret">
              <Typography.Text code copyable={{ text: app.app_secret }}>
                {app.app_secret}
              </Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag color={app.status === 1 ? 'success' : 'default'}>
                {APP_STATUS_LABEL[app.status] ?? app.status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="创建时间">
              {formatDateTime(app.created_at)}
            </Descriptions.Item>
            <Descriptions.Item label="更新时间">
              {formatDateTime(app.updated_at)}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Spin>
    </Drawer>
  )
}