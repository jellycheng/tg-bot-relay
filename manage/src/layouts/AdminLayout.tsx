import {
  DashboardOutlined,
  LockOutlined,
  LogoutOutlined,
  ApiOutlined,
  MessageOutlined,
  RobotOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { Avatar, Breadcrumb, Dropdown, Layout, Menu, Typography, theme } from 'antd'
import type { MenuProps } from 'antd'
import { useMemo, useState } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { ChangePasswordModal } from '../components/ChangePasswordModal'
import { useAuth } from '../auth/AuthContext'
import './AdminLayout.css'
import { resolvePageTitle } from './pageTitles'

const { Header, Sider, Content } = Layout

const menuItems: MenuProps['items'] = [
  { key: '/', icon: <DashboardOutlined />, label: '概览' },
  { key: '/bots', icon: <RobotOutlined />, label: 'Bot 管理' },
  { key: '/messages', icon: <MessageOutlined />, label: '回调消息' },
  { key: '/apps', icon: <ApiOutlined />, label: '接入应用' },
  { key: '/admins', icon: <TeamOutlined />, label: '管理员' },
]

export function AdminLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const { admin, logout } = useAuth()
  const { token } = theme.useToken()
  const [passwordOpen, setPasswordOpen] = useState(false)

  const selectedKey = useMemo(() => {
    const path = location.pathname
    if (path.startsWith('/bots')) return '/bots'
    if (path.startsWith('/messages')) return '/messages'
    if (path.startsWith('/apps')) return '/apps'
    if (path.startsWith('/admins')) return '/admins'
    return '/'
  }, [location.pathname])

  const pageTitle = resolvePageTitle(location.pathname)

  const userMenu: MenuProps['items'] = [
    {
      key: 'account',
      icon: <UserOutlined />,
      label: '个人中心',
      onClick: () => navigate('/account'),
    },
    {
      key: 'password',
      icon: <LockOutlined />,
      label: '修改密码',
      onClick: () => setPasswordOpen(true),
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: async () => {
        await logout()
        navigate('/login', { replace: true })
      },
    },
  ]

  const displayName = admin?.name?.trim() || admin?.username || '管理员'

  return (
    <Layout className="admin-layout" style={{ minHeight: '100vh' }}>
      <Sider breakpoint="lg" collapsedWidth={64} theme="light" width={220}>
        <div className="admin-logo">
          <RobotOutlined style={{ fontSize: 22, color: token.colorPrimary }} />
          <Typography.Text strong className="admin-logo-text">
            TG 中继管理
          </Typography.Text>
        </div>
        <Menu
          mode="inline"
          selectedKeys={[selectedKey]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>
      <Layout>
        <Header className="admin-header" style={{ background: token.colorBgContainer }}>
          <div>
            <Breadcrumb
              items={[{ title: 'TG 中继' }, { title: pageTitle }]}
              style={{ marginBottom: 2 }}
            />
            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
              Telegram Bot API 中继网关
            </Typography.Text>
          </div>
          <Dropdown menu={{ items: userMenu }} placement="bottomRight">
            <button type="button" className="admin-user-trigger">
              <Avatar size="small" icon={<UserOutlined />} />
              <span>{displayName}</span>
              {admin?.is_super_admin === 1 && (
                <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                  超级管理员
                </Typography.Text>
              )}
            </button>
          </Dropdown>
        </Header>
        <Content className="admin-content">
          <Outlet />
        </Content>
      </Layout>
      <ChangePasswordModal
        open={passwordOpen}
        onClose={() => setPasswordOpen(false)}
      />
    </Layout>
  )
}