import { Form, Input, Modal, Select, Spin } from 'antd'
import { useEffect } from 'react'
import type { TgBot } from '../../types/models'

export interface BotFormValues {
  secret_token: string
  bot_token?: string
  name?: string
  relay_url?: string
  remark?: string
  app_id?: string
}

export interface AppSelectOption {
  value: string
  label: string
}

interface BotFormModalProps {
  open: boolean
  editing: TgBot | null
  loading?: boolean
  confirmLoading: boolean
  appOptions: AppSelectOption[]
  onCancel: () => void
  onSubmit: (values: BotFormValues) => Promise<void>
}

export function BotFormModal({
  open,
  editing,
  loading,
  confirmLoading,
  appOptions,
  onCancel,
  onSubmit,
}: BotFormModalProps) {
  const [form] = Form.useForm<BotFormValues>()
  const isEditMode = open && (loading || editing !== null)

  useEffect(() => {
    if (!open) {
      form.resetFields()
      return
    }
    if (editing) {
      form.setFieldsValue({
        secret_token: editing.secret_token,
        bot_token: editing.bot_token || undefined,
        name: editing.name || undefined,
        relay_url: editing.relay_url || undefined,
        remark: editing.remark || undefined,
        app_id: editing.app_id || undefined,
      })
    } else if (!loading) {
      form.resetFields()
    }
  }, [open, editing, loading, form])

  return (
    <Modal
      title={editing ? `编辑 Bot #${editing.id}` : isEditMode ? '编辑 Bot' : '新增 Bot'}
      open={open}
      destroyOnHidden
      confirmLoading={confirmLoading}
      onCancel={onCancel}
      onOk={() => form.submit()}
      okButtonProps={{ disabled: Boolean(loading) }}
      width={520}
    >
      <Spin spinning={Boolean(loading)}>
      <Form<BotFormValues>
        form={form}
        layout="vertical"
        onFinish={onSubmit}
      >
        <Form.Item
          name="secret_token"
          label="Secret Token"
          rules={[{ required: true, message: '请输入 Secret Token' }]}
          extra="用于 X-Telegram-Bot-Api-Secret-Token 校验"
        >
          <Input.Password placeholder="secret_token" autoComplete="off" />
        </Form.Item>
        <Form.Item
          name="bot_token"
          label="Bot Token"
          rules={
            isEditMode
              ? []
              : [{ required: true, message: '请输入 Bot Token' }]
          }
          extra={isEditMode ? '留空表示不修改 Token' : undefined}
        >
          <Input.Password placeholder={isEditMode ? '不修改请留空' : 'Bot Token'} />
        </Form.Item>
        <Form.Item name="name" label="显示名称">
          <Input placeholder="可选" />
        </Form.Item>
        <Form.Item
          name="relay_url"
          label="中转地址"
          rules={[
            {
              validator: async (_, value: string | undefined) => {
                const v = value?.trim()
                if (!v) return
                if (!/^https?:\/\//i.test(v)) {
                  throw new Error('非空时须为 http 或 https 地址')
                }
              },
            },
          ]}
        >
          <Input placeholder="https://example.com/relay" />
        </Form.Item>
        <Form.Item name="remark" label="备注">
          <Input.TextArea rows={2} placeholder="可选" />
        </Form.Item>
        <Form.Item
          name="app_id"
          label="接入应用"
          extra="可选；须为已启用的接入应用，清空表示不关联"
        >
          <Select
            allowClear
            placeholder="不关联"
            options={appOptions}
            showSearch
            optionFilterProp="label"
          />
        </Form.Item>
      </Form>
      </Spin>
    </Modal>
  )
}