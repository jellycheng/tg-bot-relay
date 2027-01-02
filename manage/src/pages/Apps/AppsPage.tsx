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
import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../../api/client'
import * as appsApi from '../../api/apps'
import { APP_STATUS_LABEL, BOT_STATUS } from '../../constants/status'
import type { ExternalApp } from '../../types/models'
import { formatDateTime } from '../../utils/format'
import { AppDetailDrawer } from './AppDetailDrawer'
import { AppNameModal, type AppNameFormValues } from './AppNameModal'

const FILTER_ALL = -1
const STATUS_ENABLED = BOT_STATUS.enabled
const STATUS_DISABLED = BOT_STATUS.disabled

interface SearchForm {
  id?: string
  app_name?: string
  app_id?: string
  status?: number
}

export function AppsPage() {
  const [form] = Form.useForm<SearchForm>()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<ExternalApp[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [filters, setFilters] = useState<SearchForm>({})

  const [createOpen, setCreateOpen] = useState(false)
  const [creating, setCreating] = useState(false)
  const [editTarget, setEditTarget] = useState<ExternalApp | null>(null)
  const [saving, setSaving] = useState(false)
  const [statusId, setStatusId] = useState<number | null>(null)

  const [detailApp, setDetailApp] = useState<ExternalApp | null>(null)
  const [detailId, setDetailId] = useState<number | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [detailLoading, setDetailLoading] = useState(false)

  const fetchDetail = useCallback(async (id: number) => {
    setDetailLoading(true)
    try {
      const app = await appsApi.getAppDetail(id)
      setDetailApp(app)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '加载详情失败')
      setDetailOpen(false)
      setDetailId(null)
      setDetailApp(null)
    } finally {
      setDetailLoading(false)
    }
  }, [])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const idRaw = filters.id?.trim()
      const id = idRaw ? Number(idRaw) : undefined
      const res = await appsApi.listApps({
        page,
        page_size: pageSize,
        id: id && !Number.isNaN(id) ? id : undefined,
        app_name: filters.app_name?.trim() || undefined,
        app_id: filters.app_id?.trim() || undefined,
        status:
          filters.status !== undefined && filters.status !== FILTER_ALL
            ? filters.status
            : undefined,
      })
      setData(res.list ?? [])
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

  const openDetail = (record: ExternalApp) => {
    setDetailId(record.id)
    setDetailApp(null)
    setDetailOpen(true)
    void fetchDetail(record.id)
  }

  const handleCreate = async (values: AppNameFormValues) => {
    setCreating(true)
    try {
      const app = await appsApi.createApp({
        app_name: values.app_name?.trim() || undefined,
      })
      message.success('应用已创建，请妥善保存 App Secret')
      setCreateOpen(false)
      setPage(1)
      void load()
      openDetail(app)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '创建失败')
    } finally {
      setCreating(false)
    }
  }

  const handleUpdateName = async (values: AppNameFormValues) => {
    if (!editTarget) return
    setSaving(true)
    try {
      await appsApi.updateAppName(editTarget.id, values.app_name?.trim() ?? '')
      message.success('名称已更新')
      setEditTarget(null)
      void load()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '更新失败')
    } finally {
      setSaving(false)
    }
  }

  const toggleStatus = async (record: ExternalApp) => {
    const enabled = record.status === STATUS_ENABLED
    const next = enabled ? STATUS_DISABLED : STATUS_ENABLED
    setStatusId(record.id)
    try {
      await appsApi.setAppStatus(record.id, next)
      message.success(enabled ? '已停用' : '已启用')
      void load()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '操作失败')
    } finally {
      setStatusId(null)
    }
  }

  const columns: ColumnsType<ExternalApp> = [
    { title: 'ID', dataIndex: 'id', width: 80 },
    {
      title: '名称',
      dataIndex: 'app_name',
      render: (v: string) => v || '—',
    },
    {
      title: 'App ID',
      dataIndex: 'app_id',
      render: (v: string) => (
        <Typography.Text code copyable={{ text: v }} style={{ fontSize: 12 }}>
          {v}
        </Typography.Text>
      ),
    },
    {
      title: 'App Secret',
      dataIndex: 'app_secret',
      render: (v: string) =>
        v ? (
          <Typography.Text code style={{ fontSize: 12 }}>
            {v}
          </Typography.Text>
        ) : (
          '—'
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 88,
      render: (status: number) => (
        <Tag color={status === STATUS_ENABLED ? 'success' : 'default'}>
          {APP_STATUS_LABEL[status] ?? status}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 172,
      render: (v: string) => formatDateTime(v),
    },
    {
      title: '操作',
      key: 'actions',
      width: 200,
      render: (_, record) => {
        const enabled = record.status === STATUS_ENABLED
        return (
          <Space size="small" wrap>
            <Button type="link" size="small" onClick={() => openDetail(record)}>
              详情
            </Button>
            <Button
              type="link"
              size="small"
              onClick={() => setEditTarget(record)}
            >
              改名
            </Button>
            <Popconfirm
              title={enabled ? '确认停用该应用？' : '确认启用该应用？'}
              onConfirm={() => void toggleStatus(record)}
            >
              <Button
                type="link"
                size="small"
                danger={enabled}
                loading={statusId === record.id}
              >
                {enabled ? '停用' : '启用'}
              </Button>
            </Popconfirm>
          </Space>
        )
      },
    },
  ]

  const onTableChange = (pagination: TablePaginationConfig) => {
    setPage(pagination.current ?? 1)
    setPageSize(pagination.pageSize ?? 20)
  }

  return (
    <>
      <Space direction="vertical" size="middle" style={{ width: '100%' }}>
        <Form form={form} layout="inline" onFinish={onSearch}>
          <Form.Item name="id" label="ID">
            <Input placeholder="精确" allowClear style={{ width: 100 }} />
          </Form.Item>
          <Form.Item name="app_name" label="名称">
            <Input placeholder="模糊" allowClear style={{ width: 140 }} />
          </Form.Item>
          <Form.Item name="app_id" label="App ID">
            <Input placeholder="精确" allowClear style={{ width: 160 }} />
          </Form.Item>
          <Form.Item name="status" label="状态" initialValue={FILTER_ALL}>
            <Select
              style={{ width: 100 }}
              options={[
                { value: FILTER_ALL, label: '全部' },
                { value: STATUS_ENABLED, label: '启用' },
                { value: STATUS_DISABLED, label: '停用' },
              ]}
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

        <div>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => setCreateOpen(true)}
          >
            新增应用
          </Button>
        </div>

        <Table<ExternalApp>
          rowKey="id"
          loading={loading}
          columns={columns}
          dataSource={data}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (t) => `共 ${t} 条`,
          }}
          onChange={onTableChange}
          scroll={{ x: 960 }}
        />
      </Space>

      <AppNameModal
        open={createOpen}
        title="新增应用"
        confirmLoading={creating}
        onCancel={() => setCreateOpen(false)}
        onSubmit={handleCreate}
      />

      <AppNameModal
        open={editTarget !== null}
        title="修改应用名称"
        initialName={editTarget?.app_name}
        confirmLoading={saving}
        onCancel={() => setEditTarget(null)}
        onSubmit={handleUpdateName}
      />

      <AppDetailDrawer
        app={detailApp}
        appId={detailId}
        loading={detailLoading}
        open={detailOpen}
        onClose={() => {
          setDetailOpen(false)
          setDetailId(null)
          setDetailApp(null)
        }}
        onEditName={(app) => setEditTarget(app)}
      />
    </>
  )
}