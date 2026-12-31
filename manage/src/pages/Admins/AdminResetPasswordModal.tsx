import { Form, Input, Modal, Typography } from 'antd'
import { useEffect } from 'react'
import type { AdminAccount } from '../../types/models'

export interface AdminResetPasswordValues {
  new_password: string
  confirm_password: string
}

interface AdminResetPasswordModalProps {
  target: AdminAccount | null
  open: boolean
  confirmLoading: boolean
  onCancel: () => void
  onSubmit: (newPassword: string) => Promise<void>
}

export function AdminResetPasswordModal({
  target,
  open,
  confirmLoading,
  onCancel,
  onSubmit,
}: AdminResetPasswordModalProps) {
  const [form] = Form.useForm<AdminResetPasswordValues>()

  useEffect(() => {
    if (!open) {
      form.resetFields()
    }
  }, [open, form])

  return (
    <Modal
      title={target ? `重置密码：${target.username}` : '重置密码'}
      open={open}
      destroyOnHidden
      confirmLoading={confirmLoading}
      onCancel={onCancel}
      onOk={() => form.submit()}
    >
      <Typography.Paragraph type="secondary">
        重置后该账号需使用新密码重新登录，所有会话将失效。
      </Typography.Paragraph>
      <Form<AdminResetPasswordValues>
        form={form}
        layout="vertical"
        onFinish={(values) => onSubmit(values.new_password)}
      >
        <Form.Item
          name="new_password"
          label="新密码"
          rules={[{ required: true, message: '请输入新密码' }]}
        >
          <Input.Password autoComplete="new-password" />
        </Form.Item>
        <Form.Item
          name="confirm_password"
          label="确认新密码"
          dependencies={['new_password']}
          rules={[
            { required: true, message: '请再次输入新密码' },
            ({ getFieldValue }) => ({
              validator(_, value: string) {
                if (!value || getFieldValue('new_password') === value) {
                  return Promise.resolve()
                }
                return Promise.reject(new Error('两次输入的新密码不一致'))
              },
            }),
          ]}
        >
          <Input.Password autoComplete="new-password" />
        </Form.Item>
      </Form>
    </Modal>
  )
}