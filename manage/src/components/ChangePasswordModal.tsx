import { Form, Input, Modal, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import * as adminsApi from '../api/admins'

interface PasswordForm {
  old_password: string
  new_password: string
  confirm_password: string
}

interface ChangePasswordModalProps {
  open: boolean
  onClose: () => void
}

export function ChangePasswordModal({ open, onClose }: ChangePasswordModalProps) {
  const [form] = Form.useForm<PasswordForm>()
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (!open) {
      form.resetFields()
    }
  }, [open, form])

  const handleClose = () => {
    form.resetFields()
    onClose()
  }

  const onFinish = async (values: PasswordForm) => {
    setSubmitting(true)
    try {
      await adminsApi.changePassword(values.old_password, values.new_password)
      message.success('密码已修改，其他设备的登录已失效')
      handleClose()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '修改失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      title="修改密码"
      open={open}
      destroyOnHidden
      confirmLoading={submitting}
      onCancel={handleClose}
      onOk={() => form.submit()}
      okText="保存"
      cancelText="取消"
    >
      <Typography.Paragraph type="secondary">
        修改成功后，除当前浏览器外的登录会话将失效。
      </Typography.Paragraph>
      <Form<PasswordForm> form={form} layout="vertical" onFinish={onFinish}>
        <Form.Item
          name="old_password"
          label="原密码"
          rules={[{ required: true, message: '请输入原密码' }]}
        >
          <Input.Password autoComplete="current-password" />
        </Form.Item>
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