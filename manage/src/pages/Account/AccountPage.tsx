import { EditOutlined, UserOutlined } from '@ant-design/icons'
import {
  Avatar,
  Button,
  Card,
  Descriptions,
  Flex,
  Tag,
  Typography,
  theme,
} from 'antd'
import { useState } from 'react'
import { ChangeNameModal } from '../../components/ChangeNameModal'
import { useAuth } from '../../auth/AuthContext'
import { ADMIN_STATUS_LABEL } from '../../constants/status'

export function AccountPage() {
  const { admin } = useAuth()
  const { token } = theme.useToken()
  const [nameModalOpen, setNameModalOpen] = useState(false)

  if (!admin) {
    return <Typography.Text type="secondary">未获取到账号信息</Typography.Text>
  }

  const displayName = admin.name?.trim() || admin.username
  const isSuper = admin.is_super_admin === 1
  const enabled = admin.status === 1

  return (
    <div>
      <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
        欢迎，{displayName}。账号资料如下。
      </Typography.Paragraph>
      <Card style={{ maxWidth: 640 }}>
        <Flex align="center" gap={16} style={{ marginBottom: 20 }}>
          <Avatar
            size={56}
            icon={<UserOutlined />}
            style={{ backgroundColor: token.colorPrimary }}
          />
          <div>
            <Typography.Text strong style={{ fontSize: 16 }}>
              {displayName}
            </Typography.Text>
            <br />
            <Typography.Text type="secondary">{admin.username}</Typography.Text>
          </div>
        </Flex>
        <Descriptions column={{ xs: 1, sm: 2 }} bordered size="middle">
          <Descriptions.Item label="用户 ID">{admin.id}</Descriptions.Item>
          <Descriptions.Item label="用户名">{admin.username}</Descriptions.Item>
          <Descriptions.Item label="姓名">
            <Flex align="center" gap={8} wrap="wrap">
              <span>{admin.name?.trim() || '—'}</span>
              <Button
                type="link"
                size="small"
                icon={<EditOutlined />}
                style={{ paddingInline: 0, height: 'auto' }}
                onClick={() => setNameModalOpen(true)}
              >
                修改
              </Button>
            </Flex>
          </Descriptions.Item>
          <Descriptions.Item label="状态">
            <Tag color={enabled ? 'success' : 'default'}>
              {ADMIN_STATUS_LABEL[admin.status] ?? admin.status}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label="角色" span={2}>
            <Tag color={isSuper ? 'blue' : 'default'}>
              {isSuper ? '超级管理员' : '普通管理员'}
            </Tag>
          </Descriptions.Item>
        </Descriptions>
      </Card>
      <ChangeNameModal
        open={nameModalOpen}
        onClose={() => setNameModalOpen(false)}
      />
    </div>
  )
}