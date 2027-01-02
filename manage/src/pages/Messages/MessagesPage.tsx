import {
  Button,
  DatePicker,
  Form,
  Input,
  Select,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from 'antd'
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table'
import type { Dayjs } from 'dayjs'
import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../../api/client'
import * as messagesApi from '../../api/messages'
import {
  MESSAGE_RELAY_STATUS_COLOR,
  MESSAGE_RELAY_STATUS_LABEL,
} from '../../constants/status'
import type { Message } from '../../types/models'
import { formatDateTime } from '../../utils/format'
import { MessageDetailDrawer } from './MessageDetailDrawer'

const FILTER_ALL = -1

interface SearchForm {
  bot_id?: string
  relay_status?: number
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

export function MessagesPage() {
  const [form] = Form.useForm<SearchForm>()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<Message[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [query, setQuery] = useState<messagesApi.MessageListParams>({})

  const [detailOpen, setDetailOpen] = useState(false)
  const [detailId, setDetailId] = useState<number | null>(null)
  const [detailMessage, setDetailMessage] = useState<Message | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)

  const fetchDetail = useCallback(async (id: number) => {
    setDetailLoading(true)
    try {
      const item = await messagesApi.getMessageDetail(id)
      setDetailMessage(item)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '加载详情失败')
      setDetailOpen(false)
      setDetailId(null)
      setDetailMessage(null)
    } finally {
      setDetailLoading(false)
    }
  }, [])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await messagesApi.listMessages({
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
    const params: messagesApi.MessageListParams = {}

    const botRaw = values.bot_id?.trim()
    if (botRaw) {
      const botId = Number(botRaw)
      if (!Number.isNaN(botId) && botId > 0) {
        params.bot_id = botId
      }
    }
    if (values.relay_status !== undefined && values.relay_status !== FILTER_ALL) {
      params.relay_status = values.relay_status
    }
    if (created.start) params.start_time = created.start
    if (created.end) params.end_time = created.end
    if (updated.start) params.updated_start_time = updated.start
    if (updated.end) params.updated_end_time = updated.end

    setPage(1)
    setQuery(params)
  }

  const openDetail = (record: Message) => {
    setDetailId(record.id)
    setDetailMessage(null)
    setDetailOpen(true)
    void fetchDetail(record.id)
  }

  const columns: ColumnsType<Message> = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 88,
      render: (id: number, record) => (
        <Button type="link" size="small" style={{ padding: 0 }} onClick={() => openDetail(record)}>
          {id}
        </Button>
      ),
    },
    {
      title: 'Bot ID',
      dataIndex: 'bot_id',
      width: 88,
    },
    {
      title: '中转状态',
      dataIndex: 'relay_status',
      width: 108,
      render: (rs: number) => (
        <Tag color={MESSAGE_RELAY_STATUS_COLOR[rs] ?? 'default'}>
          {MESSAGE_RELAY_STATUS_LABEL[rs] ?? rs}
        </Tag>
      ),
    },
    {
      title: '中转次数',
      width: 100,
      render: (_, r) => `${r.relay_count} / 失败 ${r.relay_fail_count}`,
    },
    {
      title: '方法',
      dataIndex: 'method',
      width: 72,
    },
    {
      title: 'URL',
      dataIndex: 'url',
      width: 200,
      ellipsis: true,
      render: (v: string) => v || '—',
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
    {
      title: '操作',
      key: 'actions',
      fixed: 'right',
      width: 72,
      render: (_, record) => (
        <Button type="link" size="small" onClick={() => openDetail(record)}>
          详情
        </Button>
      ),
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
      <Typography.Title level={4} style={{ marginTop: 0 }}>
        回调消息
      </Typography.Title>
      <Typography.Paragraph type="secondary" style={{ marginBottom: 16 }}>
        校验通过后写入 message 表的 Telegram 回调记录，可按 Bot、中转状态与时间筛选。
      </Typography.Paragraph>

      <Form<SearchForm>
        form={form}
        layout="inline"
        style={{ marginBottom: 16, rowGap: 8 }}
        onFinish={onSearch}
        initialValues={{ relay_status: FILTER_ALL }}
      >
        <Form.Item name="bot_id" label="Bot ID">
          <Input allowClear style={{ width: 100 }} />
        </Form.Item>
        <Form.Item name="relay_status" label="中转状态">
          <Select
            style={{ width: 120 }}
            options={[
              { value: FILTER_ALL, label: '全部' },
              { value: 0, label: '待中转' },
              { value: 1, label: '中转成功' },
              { value: 2, label: '中转失败' },
            ]}
          />
        </Form.Item>
        <Form.Item name="created_range" label="创建时间">
          <DatePicker.RangePicker allowEmpty={[true, true]} />
        </Form.Item>
        <Form.Item name="updated_range" label="更新时间">
          <DatePicker.RangePicker allowEmpty={[true, true]} />
        </Form.Item>
        <Form.Item>
          <Space>
            <Button type="primary" htmlType="submit">
              查询
            </Button>
            <Button
              onClick={() => {
                form.resetFields()
                form.setFieldsValue({ relay_status: FILTER_ALL })
                setPage(1)
                setQuery({})
              }}
            >
              重置
            </Button>
          </Space>
        </Form.Item>
      </Form>

      <Table<Message>
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={data}
        pagination={pagination}
        scroll={{ x: 1200 }}
      />

      <MessageDetailDrawer
        message={detailMessage}
        messageId={detailId}
        loading={detailLoading}
        open={detailOpen}
        onClose={() => {
          setDetailOpen(false)
          setDetailId(null)
          setDetailMessage(null)
        }}
      />
    </div>
  )
}