import { Form, Input, Modal } from 'antd'

export interface AdminCreateValues {
  username: string
  password: string
  name?: string
}

interface AdminCreateModalProps {
  open: boolean
  confirmLoading: boolean
  onCancel: () => void
  onSubmit: (values: AdminCreateValues) => Promise<void>
}

export function AdminCreateModal({
  open,
  confirmLoading,
  onCancel,
  onSubmit,
}: AdminCreateModalProps) {
  const [form] = Form.useForm<AdminCreateValues>()

  return (
    <Modal
      title="新增管理员"
      open={open}
      destroyOnHidden
      confirmLoading={confirmLoading}
      onCancel={() => {
        form.resetFields()
        onCancel()
      }}
      onOk={() => form.submit()}
      afterClose={() => form.resetFields()}
    >
      <Form<AdminCreateValues>
        form={form}
        layout="vertical"
        onFinish={onSubmit}
      >
        <Form.Item
          name="username"
          label="用户名"
          rules={[
            { required: true, message: '请输入用户名' },
            { max: 64, message: '最多 64 个字符' },
          ]}
        >
          <Input placeholder="登录用户名" autoComplete="off" />
        </Form.Item>
        <Form.Item
          name="password"
          label="密码"
          rules={[{ required: true, message: '请输入密码' }]}
        >
          <Input.Password placeholder="初始密码" autoComplete="new-password" />
        </Form.Item>
        <Form.Item name="name" label="姓名" rules={[{ max: 64, message: '最多 64 个字符' }]}>
          <Input placeholder="可选" />
        </Form.Item>
      </Form>
    </Modal>
  )
}