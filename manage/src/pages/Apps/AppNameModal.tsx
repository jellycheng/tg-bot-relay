import { Form, Input, Modal } from 'antd'
import { useEffect } from 'react'

export interface AppNameFormValues {
  app_name: string
}

interface AppNameModalProps {
  open: boolean
  title: string
  initialName?: string
  confirmLoading?: boolean
  onCancel: () => void
  onSubmit: (values: AppNameFormValues) => void
}

export function AppNameModal({
  open,
  title,
  initialName,
  confirmLoading,
  onCancel,
  onSubmit,
}: AppNameModalProps) {
  const [form] = Form.useForm<AppNameFormValues>()

  useEffect(() => {
    if (open) {
      form.setFieldsValue({ app_name: initialName ?? '' })
    }
  }, [open, initialName, form])

  return (
    <Modal
      title={title}
      open={open}
      confirmLoading={confirmLoading}
      onCancel={onCancel}
      destroyOnHidden
      onOk={() => {
        void form.validateFields().then(onSubmit)
      }}
    >
      <Form form={form} layout="vertical">
        <Form.Item
          name="app_name"
          label="应用名称"
          rules={[{ max: 128, message: '最多 128 个字符' }]}
        >
          <Input placeholder="可选" allowClear />
        </Form.Item>
      </Form>
    </Modal>
  )
}