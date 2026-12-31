import { Card, Col, Row, Spin, Statistic, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { ApiError } from '../../api/client'
import * as adminsApi from '../../api/admins'
import * as botsApi from '../../api/bots'
import { BOT_STATUS } from '../../constants/status'
import { useAuth } from '../../auth/AuthContext'

export function DashboardPage() {
  const { admin } = useAuth()
  const [loading, setLoading] = useState(true)
  const [botTotal, setBotTotal] = useState(0)
  const [botEnabled, setBotEnabled] = useState(0)
  const [webhookOk, setWebhookOk] = useState(0)
  const [adminTotal, setAdminTotal] = useState(0)

  useEffect(() => {
    let cancelled = false
    ;(async () => {
      setLoading(true)
      try {
        const [allBots, enabledBots, admins, webhookList] = await Promise.all([
          botsApi.listBots({ page: 1, page_size: 1 }),
          botsApi.listBots({
            page: 1,
            page_size: 1,
            status: BOT_STATUS.enabled,
          }),
          adminsApi.listAdmins({ page: 1, page_size: 1 }),
          botsApi.listBots({ page: 1, page_size: 100 }),
        ])
        if (cancelled) return
        setBotTotal(allBots.total ?? 0)
        setBotEnabled(enabledBots.total ?? 0)
        setAdminTotal(admins.total ?? 0)
        setWebhookOk(
          (webhookList.list ?? []).filter((b) => b.webhook_status === 1).length,
        )
      } catch (e) {
        if (!cancelled) {
          message.error(e instanceof ApiError ? e.message : '加载统计失败')
        }
      } finally {
        if (!cancelled) setLoading(false)
      }
    })()
    return () => {
      cancelled = true
    }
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
              <Statistic
                title="Webhook 已设置"
                value={webhookOk}
                suffix={
                  botTotal > 100 ? (
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      仅统计前 100 条
                    </Typography.Text>
                  ) : undefined
                }
              />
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