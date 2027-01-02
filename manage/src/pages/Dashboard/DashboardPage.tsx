import { Card, Col, Row, Spin, Statistic, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { ApiError, isRequestAborted } from '../../api/client'
import * as dashboardApi from '../../api/dashboard'
import { useAuth } from '../../auth/AuthContext'

export function DashboardPage() {
  const { admin } = useAuth()
  const [loading, setLoading] = useState(true)
  const [botTotal, setBotTotal] = useState(0)
  const [botEnabled, setBotEnabled] = useState(0)
  const [webhookOk, setWebhookOk] = useState(0)
  const [adminTotal, setAdminTotal] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    ;(async () => {
      setLoading(true)
      try {
        const stats = await dashboardApi.getDashboardStats(controller.signal)
        setBotTotal(stats.bot_total)
        setBotEnabled(stats.bot_enabled)
        setAdminTotal(stats.admin_total)
        setWebhookOk(stats.webhook_success)
      } catch (e) {
        if (isRequestAborted(e)) return
        message.error(e instanceof ApiError ? e.message : '加载统计失败')
      } finally {
        if (!controller.signal.aborted) setLoading(false)
      }
    })()
    return () => controller.abort()
  }, [])

  return (
    <div>
      <Typography.Title level={4} style={{ marginTop: 0 }}>
        概览
      </Typography.Title>
      <Typography.Paragraph type="secondary">
        欢迎回来，{admin?.name || admin?.username}。
      </Typography.Paragraph>
      <Spin spinning={loading}>
        <Row gutter={[16, 16]} style={{ marginTop: 8 }}>
          <Col xs={24} sm={12} lg={6}>
            <Card>
              <Statistic title="Bot 总数" value={botTotal} />
            </Card>
          </Col>
          <Col xs={24} sm={12} lg={6}>
            <Card>
              <Statistic title="已启用 Bot" value={botEnabled} />
            </Card>
          </Col>
          <Col xs={24} sm={12} lg={6}>
            <Card>
              <Statistic title="Webhook 已设置" value={webhookOk} />
            </Card>
          </Col>
          <Col xs={24} sm={12} lg={6}>
            <Card>
              <Statistic title="管理员账号" value={adminTotal} />
            </Card>
          </Col>
        </Row>
      </Spin>
    </div>
  )
}