import { PlusOutlined } from '@ant-design/icons'
import {
  Button,
  Form,
  Input,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from 'antd'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { ApiError } from '../../api/client'
import * as appsApi from '../../api/apps'
import * as botsApi from '../../api/bots'
import {
  BOT_STATUS,
  BOT_STATUS_LABEL,
  WEBHOOK_STATUS_COLOR,
  WEBHOOK_STATUS_LABEL,
} from '../../constants/status'
import type { TgBot } from '../../types/models'
import type { AppSimpleOption } from '../../api/apps'
import { formatDateTime } from '../../utils/format'
import { MaskableSecret } from '../../components/MaskableSecret'
import { BotDetailDrawer } from './BotDetailDrawer'
import {
  BotFormModal,
  type AppSelectOption,
  type BotFormValues,
} from './BotFormModal'

interface SearchForm {
  id?: string
  name?: string
  secret_token?: string
  status?: number
  app_id?: string
}

type BotPendingAction = 'status' | 'setWebhook' | 'deleteWebhook'

export function BotsPage() {
  const [form] = Form.useForm<SearchForm>()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<TgBot[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [filters, setFilters] = useState<SearchForm>({})

  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<TgBot | null>(null)
  const [editLoading, setEditLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [pendingAction, setPendingAction] = useState<{
    id: number
    kind: BotPendingAction
  } | null>(null)
  const [detailBot, setDetailBot] = useState<TgBot | null>(null)
  const [detailId, setDetailId] = useState<number | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [detailLoading, setDetailLoading] = useState(false)
  const [apps, setApps] = useState<AppSimpleOption[]>([])

  useEffect(() => {
    void appsApi
      .listAppsSimple()
      .then((res) => setApps(res.list ?? []))
      .catch(() => {
        /* 下拉展示降级为 ID */
      })
  }, [])

  const formatApp = useCallback(
    (appId?: string) => {
      const id = appId?.trim()
      if (!id) return '—'
      const app = apps.find((a) => a.app_id === id)
      if (!app) return id
      const name = app.app_name?.trim() || '未命名'
      return `${name} · ${app.app_id}`
    },
    [apps],
  )

  const bindAppOptions: AppSelectOption[] = useMemo(() => {
    const opts = apps
      .filter((a) => a.status === BOT_STATUS.enabled)
      .map((a) => ({
        value: a.app_id,
        label: `${a.app_name?.trim() || '未命名'} · ${a.app_id}`,
      }))
    const boundId = editing?.app_id
    if (boundId) {
      const cur = apps.find((a) => a.app_id === boundId)
      if (cur && !opts.some((o) => o.value === cur.app_id)) {
        opts.unshift({
          value: cur.app_id,
          label: `${cur.app_name?.trim() || '未命名'}（已停用）`,
        })
      }
    }
    return opts
  }, [apps, editing?.app_id])

  const filterAppOptions = useMemo(
    () =>
      apps.map((a) => ({
        value: a.app_id,
        label: `${a.app_name?.trim() || '未命名'} · ${a.app_id}`,
      })),
    [apps],
  )

  const fetchDetail = useCallback(async (id: number) => {
    setDetailLoading(true)
    try {
      const bot = await botsApi.getBotDetail(id)
      setDetailBot(bot)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '加载详情失败')
      setDetailOpen(false)
      setDetailId(null)
      setDetailBot(null)
    } finally {
      setDetailLoading(false)
    }
  }, [])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const idRaw = filters.id?.trim()
      const id = idRaw ? Number(idRaw) : undefined
      const res = await botsApi.listBots({
        page,
        page_size: pageSize,
        id: id && !Number.isNaN(id) ? id : undefined,
        name: filters.name?.trim() || undefined,
        secret_token: filters.secret_token?.trim() || undefined,
        status: filters.status,
        app_id: filters.app_id,
      })
      const list = res.list ?? []
      setData(list)
      setTotal(res.total ?? 0)
      if (detailOpen && detailId !== null) {
        void fetchDetail(detailId)
      }
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page, pageSize, filters, detailOpen, detailId, fetchDetail])

  useEffect(() => {
    void load()
  }, [load])

  const onSearch = (values: SearchForm) => {
    setPage(1)
    setFilters(values)
  }

  const closeFormModal = () => {
    setModalOpen(false)
    setEditing(null)
    setEditLoading(false)
  }

  const openCreate = () => {
    setEditing(null)
    setEditLoading(false)
    setModalOpen(true)
  }

  const openEdit = (record: TgBot) => {
    setEditing(null)
    setModalOpen(true)
    setEditLoading(true)
    void botsApi
      .getBotDetail(record.id)
      .then((bot) => setEditing(bot))
      .catch((e) => {
        message.error(e instanceof ApiError ? e.message : '加载 Bot 详情失败')
        closeFormModal()
      })
      .finally(() => setEditLoading(false))
  }

  const handleSave = async (values: BotFormValues) => {
    setSaving(true)
    try {
      if (editing) {
        const body: botsApi.BotUpdateBody = {
          id: editing.id,
          secret_token: values.secret_token.trim(),
          name: values.name?.trim(),
          relay_url: values.relay_url?.trim(),
          remark: values.remark?.trim(),
          app_id: values.app_id?.trim() ?? '',
        }
        if (values.bot_token?.trim()) {
          body.bot_token = values.bot_token.trim()
        }
        await botsApi.updateBot(body)
        message.success('已更新')
      } else {
        await botsApi.createBot({
          secret_token: values.secret_token.trim(),
          bot_token: values.bot_token!.trim(),
          name: values.name?.trim(),
          relay_url: values.relay_url?.trim(),
          remark: values.remark?.trim(),
          app_id: values.app_id?.trim() || undefined,
        })
        message.success('已创建')
      }
      closeFormModal()
      void load()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const runAction = async (
    id: number,
    kind: BotPendingAction,
    fn: () => Promise<unknown>,
    successMsg: string,
  ) => {
    setPendingAction({ id, kind })
    try {
      await fn()
      message.success(successMsg)
      void load()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '操作失败')
    } finally {
      setPendingAction(null)
    }
  }

  const openDetail = (record: TgBot) => {
    setDetailId(record.id)
    setDetailBot(null)
    setDetailOpen(true)
    void fetchDetail(record.id)
  }

  const columns: ColumnsType<TgBot> = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 72,
      render: (id: number, record) => (
        <Button type="link" size="small" style={{ padding: 0 }} onClick={() => openDetail(record)}>
          {id}
        </Button>
      ),
    },
    {
      title: '名称',
      dataIndex: 'name',
      width: 120,
      render: (v: string) => v || '—',
    },
    {
      title: '接入应用',
      dataIndex: 'app_id',
      width: 160,
      render: (id: string | undefined) => formatApp(id),
    },
    {
      title: 'Secret Token',
      dataIndex: 'secret_token',
      width: 180,
      render: (v: string) => <MaskableSecret value={v} />,
    },
    {
      title: 'Bot Token',
      dataIndex: 'bot_token',
      width: 180,
      render: (v: string | undefined) => <MaskableSecret value={v} />,
    },
    {
      title: '中转地址',
      dataIndex: 'relay_url',
      width: 160,
      render: (v: string) => {
        const url = v?.trim()
        if (!url) return '—'
        return (
          <Typography.Text
            code
            ellipsis={{ tooltip: url }}
            style={{ margin: 0, maxWidth: '100%' }}
          >
            {url}
          </Typography.Text>
        )
      },
    },
    {
      title: '备注',
      dataIndex: 'remark',
      ellipsis: true,
      width: 120,
      render: (v: string) => v || '—',
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 88,
      render: (status: number) => (
        <Tag color={status === BOT_STATUS.enabled ? 'green' : 'default'}>
          {BOT_STATUS_LABEL[status] ?? status}
        </Tag>
      ),
    },
    {
      title: 'Webhook状态',
      dataIndex: 'webhook_status',
      width: 108,
      render: (ws: number) => (
        <Tag color={WEBHOOK_STATUS_COLOR[ws] ?? 'default'}>
          {WEBHOOK_STATUS_LABEL[ws] ?? ws}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 172,
      render: formatDateTime,
    },
    {
      title: '操作',
      key: 'actions',
      fixed: 'right',
      width: 200,
      render: (_, record) => {
        const busy =
          pendingAction?.id === record.id && pendingAction.kind === 'status'
        const enabled = record.status === BOT_STATUS.enabled
        return (
          <Space size="small" wrap>
            <Button type="link" size="small" onClick={() => openDetail(record)}>
              详情
            </Button>
            <Button type="link" size="small" onClick={() => openEdit(record)}>
              编辑
            </Button>
            <Popconfirm
              title={enabled ? '确认停用该 Bot？' : '确认启用该 Bot？'}
              onConfirm={() =>
                runAction(
                  record.id,
                  'status',
                  () =>
                    botsApi.setBotStatus(
                      record.id,
                      enabled ? BOT_STATUS.disabled : BOT_STATUS.enabled,
                    ),
                  enabled ? '已停用' : '已启用',
                )
              }
            >
              <Button type="link" size="small" loading={busy}>
                {enabled ? '停用' : '启用'}
              </Button>
            </Popconfirm>
          </Space>
        )
      },
    },
  ]

  const pagination: TablePaginationConfig = {
    current: page,
    pageSize,
    total,
    showSizeChanger: true,
    showTotal: (t) => `共 ${t} 条`,
    onChange: (p, ps) => {
      setPage(p)
      setPageSize(ps)
    },
  }

  return (
    <div>
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
          marginBottom: 16,
          gap: 16,
          flexWrap: 'wrap',
        }}
      >
        <div>
          <Typography.Title level={4} style={{ marginTop: 0 }}>
            Bot 管理
          </Typography.Title>
          <Typography.Text type="secondary">
            维护 Token、中转与 Webhook；敏感字段默认隐藏，可点击眼睛查看。
          </Typography.Text>
        </div>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          新增 Bot
        </Button>
      </div>

      <Form<SearchForm>
        form={form}
        layout="inline"
        style={{ marginBottom: 16, rowGap: 8 }}
        onFinish={onSearch}
      >
        <Form.Item name="id" label="ID">
          <Input allowClear style={{ width: 88 }} />
        </Form.Item>
        <Form.Item name="name" label="名称">
          <Input allowClear placeholder="模糊搜索" style={{ width: 140 }} />
        </Form.Item>
        <Form.Item name="secret_token" label="Secret Token">
          <Input allowClear style={{ width: 160 }} />
        </Form.Item>
        <Form.Item name="status" label="状态">
          <Select
            allowClear
            placeholder="全部"
            style={{ width: 100 }}
            options={[
              { value: BOT_STATUS.enabled, label: '启用' },
              { value: BOT_STATUS.disabled, label: '停用' },
            ]}
          />
        </Form.Item>
        <Form.Item name="app_id" label="接入应用">
          <Select
            allowClear
            placeholder="全部"
            style={{ width: 200 }}
            options={filterAppOptions}
            showSearch
            optionFilterProp="label"
          />
        </Form.Item>
        <Form.Item>
          <Space>
            <Button type="primary" htmlType="submit">
              查询
            </Button>
            <Button
              onClick={() => {
                form.resetFields()
                setPage(1)
                setFilters({})
              }}
            >
              重置
            </Button>
          </Space>
        </Form.Item>
      </Form>

      <Table<TgBot>
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={data}
        pagination={pagination}
        scroll={{ x: 1280 }}
      />

      <BotFormModal
        open={modalOpen}
        editing={editing}
        loading={editLoading}
        confirmLoading={saving}
        appOptions={bindAppOptions}
        onCancel={closeFormModal}
        onSubmit={handleSave}
      />

      <BotDetailDrawer
        bot={detailBot}
        botId={detailId}
        loading={detailLoading}
        open={detailOpen}
        onClose={() => {
          setDetailOpen(false)
          setDetailId(null)
          setDetailBot(null)
        }}
        onEdit={openEdit}
        formatApp={formatApp}
        setWebhookLoading={
          detailBot !== null &&
          pendingAction?.id === detailBot.id &&
          pendingAction.kind === 'setWebhook'
        }
        deleteWebhookLoading={
          detailBot !== null &&
          pendingAction?.id === detailBot.id &&
          pendingAction.kind === 'deleteWebhook'
        }
        onSetWebhook={(b) =>
          runAction(
            b.id,
            'setWebhook',
            () => botsApi.setBotWebhook(b.id),
            'Webhook 设置已提交',
          )
        }
        onDeleteWebhook={(b) =>
          runAction(
            b.id,
            'deleteWebhook',
            () => botsApi.deleteBotWebhook(b.id),
            'Webhook 已取消',
          )
        }
      />
    </div>
  )
}