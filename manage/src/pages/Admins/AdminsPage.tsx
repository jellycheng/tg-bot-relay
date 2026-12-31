import { PlusOutlined } from '@ant-design/icons'
import {
  Alert,
  Button,
  DatePicker,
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
import type { Dayjs } from 'dayjs'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { ApiError } from '../../api/client'
import * as adminsApi from '../../api/admins'
import { useAuth } from '../../auth/AuthContext'
import { ADMIN_STATUS_LABEL } from '../../constants/status'
import type { AdminAccount } from '../../types/models'
import { formatDateTime } from '../../utils/format'
import { AdminCreateModal, type AdminCreateValues } from './AdminCreateModal'
import { AdminResetPasswordModal } from './AdminResetPasswordModal'

const FILTER_ALL = -1
const STATUS_ENABLED = 1
const STATUS_DISABLED = 0

interface SearchForm {
  name?: string
  username?: string
  status?: number
  is_super_admin?: number
  created_range?: [Dayjs, Dayjs]
  updated_range?: [Dayjs, Dayjs]
}

function rangeToTimes(range: [Dayjs, Dayjs] | undefined): {
  start?: string
  end?: string
} {
  if (!range?.[0] || !range[1]) return {}
  return {
    start: range[0].format('YYYY-MM-DD'),
    end: range[1].format('YYYY-MM-DD'),
  }
}

export function AdminsPage() {
  const { admin: currentAdmin } = useAuth()
  const isSuper = currentAdmin?.is_super_admin === 1

  const [form] = Form.useForm<SearchForm>()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<AdminAccount[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [query, setQuery] = useState<adminsApi.AdminListParams>({})

  const [createOpen, setCreateOpen] = useState(false)
  const [creating, setCreating] = useState(false)
  const [actionId, setActionId] = useState<number | null>(null)
  const [resetTarget, setResetTarget] = useState<AdminAccount | null>(null)
  const [resetting, setResetting] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await adminsApi.listAdmins({
        page,
        page_size: pageSize,
        ...query,
      })
      setData(res.list ?? [])
      setTotal(res.total ?? 0)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [page, pageSize, query])

  useEffect(() => {
    void load()
  }, [load])

  const onSearch = (values: SearchForm) => {
    const created = rangeToTimes(values.created_range)
    const updated = rangeToTimes(values.updated_range)
    const params: adminsApi.AdminListParams = {
      name: values.name?.trim() || undefined,
      username: values.username?.trim() || undefined,
    }
    if (values.status !== undefined && values.status !== FILTER_ALL) {
      params.status = values.status
    }
    if (
      values.is_super_admin !== undefined &&
      values.is_super_admin !== FILTER_ALL
    ) {
      params.is_super_admin = values.is_super_admin
    }
    if (created.start) params.start_time = created.start
    if (created.end) params.end_time = created.end
    if (updated.start) params.updated_start_time = updated.start
    if (updated.end) params.updated_end_time = updated.end

    setPage(1)
    setQuery(params)
  }

  const handleCreate = async (values: AdminCreateValues) => {
    setCreating(true)
    try {
      await adminsApi.createAdmin({
        username: values.username.trim(),
        password: values.password,
        name: values.name?.trim() || undefined,
      })
      message.success('管理员已创建')
      setCreateOpen(false)
      void load()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '创建失败')
    } finally {
      setCreating(false)
    }
  }

  const handleResetPassword = async (newPassword: string) => {
    if (!resetTarget) return
    setResetting(true)
    try {
      await adminsApi.resetAdminPassword(resetTarget.id, newPassword)
      message.success('密码已重置')
      setResetTarget(null)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '重置失败')
    } finally {
      setResetting(false)
    }
  }

  const toggleStatus = async (record: AdminAccount) => {
    const enabled = record.status === STATUS_ENABLED
    const next = enabled ? STATUS_DISABLED : STATUS_ENABLED
    setActionId(record.id)
    try {
      await adminsApi.setAdminStatus(record.id, next)
      message.success(enabled ? '已禁用' : '已启用')
      void load()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '操作失败')
    } finally {
      setActionId(null)
    }
  }

  const columns: ColumnsType<AdminAccount> = useMemo(() => {
    const base: ColumnsType<AdminAccount> = [
      { title: 'ID', dataIndex: 'id', width: 72 },
      { title: '用户名', dataIndex: 'username', width: 140 },
      {
        title: '姓名',
        dataIndex: 'name',
        width: 120,
        render: (v: string) => v || '—',
      },
      {
        title: '状态',
        dataIndex: 'status',
        width: 88,
        render: (s: number) => (
          <Tag color={s === STATUS_ENABLED ? 'green' : 'default'}>
            {ADMIN_STATUS_LABEL[s] ?? s}
          </Tag>
        ),
      },
      {
        title: '超级管理员',
        dataIndex: 'is_super_admin',
        width: 112,
        render: (v: number) =>
          v === 1 ? <Tag color="blue">是</Tag> : <Tag>否</Tag>,
      },
      {
        title: '创建时间',
        dataIndex: 'created_at',
        width: 172,
        render: formatDateTime,
      },
      {
        title: '更新时间',
        dataIndex: 'updated_at',
        width: 172,
        render: formatDateTime,
      },
    ]

    if (!isSuper) {
      return base
    }

    return [
      ...base,
      {
        title: '操作',
        key: 'actions',
        fixed: 'right',
        width: 168,
        render: (_, record) => {
          if (record.is_super_admin === 1) {
            return <Typography.Text type="secondary">—</Typography.Text>
          }
          if (currentAdmin?.id === record.id) {
            return <Typography.Text type="secondary">本人</Typography.Text>
          }
          const enabled = record.status === STATUS_ENABLED
          const busy = actionId === record.id
          return (
            <Space size="small" wrap>
              <Popconfirm
                title={enabled ? '确认禁用该账号？' : '确认启用该账号？'}
                description={
                  enabled ? '禁用后该账号所有登录会话将失效。' : undefined
                }
                onConfirm={() => void toggleStatus(record)}
              >
                <Button type="link" size="small" loading={busy} danger={enabled}>
                  {enabled ? '禁用' : '启用'}
                </Button>
              </Popconfirm>
              <Button
                type="link"
                size="small"
                onClick={() => setResetTarget(record)}
              >
                重置密码
              </Button>
            </Space>
          )
        },
      },
    ]
  }, [isSuper, currentAdmin?.id, actionId])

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
            管理员
          </Typography.Title>
          <Typography.Text type="secondary">
            查询后台账号；超级管理员可新增、启停与重置普通管理员密码。
          </Typography.Text>
        </div>
        {isSuper && (
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
            新增管理员
          </Button>
        )}
      </div>

      {!isSuper && (
        <Alert
          type="info"
          showIcon
          message="当前为普通管理员，仅可查看列表；新增与启停需超级管理员。"
          style={{ marginBottom: 16 }}
        />
      )}

      <Form<SearchForm>
        form={form}
        layout="vertical"
        style={{ marginBottom: 16, maxWidth: 960 }}
        onFinish={onSearch}
        initialValues={{
          status: FILTER_ALL,
          is_super_admin: FILTER_ALL,
        }}
      >
        <Space wrap align="start" size="middle">
          <Form.Item name="name" label="姓名">
            <Input allowClear placeholder="模糊搜索" style={{ width: 140 }} />
          </Form.Item>
          <Form.Item name="username" label="用户名">
            <Input allowClear style={{ width: 140 }} />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select
              style={{ width: 120 }}
              options={[
                { value: FILTER_ALL, label: '全部' },
                { value: STATUS_ENABLED, label: '正常' },
                { value: STATUS_DISABLED, label: '禁用' },
              ]}
            />
          </Form.Item>
          <Form.Item name="is_super_admin" label="超级管理员">
            <Select
              style={{ width: 120 }}
              options={[
                { value: FILTER_ALL, label: '全部' },
                { value: 1, label: '是' },
                { value: 0, label: '否' },
              ]}
            />
          </Form.Item>
        </Space>
        <Space wrap align="start" size="middle">
          <Form.Item name="created_range" label="创建时间">
            <DatePicker.RangePicker />
          </Form.Item>
          <Form.Item name="updated_range" label="更新时间">
            <DatePicker.RangePicker />
          </Form.Item>
        </Space>
        <Form.Item>
          <Space>
            <Button type="primary" htmlType="submit">
              查询
            </Button>
            <Button
              onClick={() => {
                form.resetFields()
                setPage(1)
                setQuery({})
              }}
            >
              重置
            </Button>
          </Space>
        </Form.Item>
      </Form>

      <Table<AdminAccount>
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={data}
        pagination={pagination}
        scroll={{ x: isSuper ? 1080 : 900 }}
      />

      <AdminCreateModal
        open={createOpen}
        confirmLoading={creating}
        onCancel={() => setCreateOpen(false)}
        onSubmit={handleCreate}
      />

      <AdminResetPasswordModal
        target={resetTarget}
        open={resetTarget !== null}
        confirmLoading={resetting}
        onCancel={() => setResetTarget(null)}
        onSubmit={handleResetPassword}
      />
    </div>
  )
}