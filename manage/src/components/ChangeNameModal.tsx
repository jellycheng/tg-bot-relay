import { Form, Input, Modal, message } from 'antd'
import { useEffect, useState } from 'react'
import { ApiError } from '../api/client'
import * as adminsApi from '../api/admins'
import { useAuth } from '../auth/AuthContext'
import type { AdminProfile } from '../types/api'

interface NameForm {
  name: string
}

interface ChangeNameModalProps {
  open: boolean
  onClose: () => void
}

function toProfile(account: {
  id: number
  username: string
  name: string
  status: number
  is_super_admin: number
}): AdminProfile {
  return {
    id: account.id,
    username: account.username,
    name: account.name,
    status: account.status,
    is_super_admin: account.is_super_admin,
  }
}

export function ChangeNameModal({ open, onClose }: ChangeNameModalProps) {
  const { admin, replaceAdmin } = useAuth()
  const [form] = Form.useForm<NameForm>()
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (open && admin) {
      form.setFieldsValue({ name: admin.name ?? '' })
    }
    if (!open) {
      form.resetFields()
    }
  }, [open, admin, form])

  const handleClose = () => {
    form.resetFields()
    onClose()
  }

  const onFinish = async (values: NameForm) => {
    setSubmitting(true)
    try {
      const account = await adminsApi.changeOwnName(values.name.trim())
      replaceAdmin(toProfile(account))
      message.success('姓名已更新')
      handleClose()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '保存失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      title="修改姓名"
      open={open}
      destroyOnHidden
      confirmLoading={submitting}
      onCancel={handleClose}
      onOk={() => form.submit()}
      okText="保存"
      cancelText="取消"
    >
      <Form<NameForm> form={form} layout="vertical" onFinish={onFinish}>
        <Form.Item
          name="name"
          label="展示姓名"
          rules={[{ max: 64, message: '最多 64 个字符' }]}
        >
          <Input placeholder="可留空" maxLength={64} showCount autoFocus />
        </Form.Item>
      </Form>
    </Modal>
  )
}