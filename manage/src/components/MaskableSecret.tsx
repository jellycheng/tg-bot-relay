import { EyeInvisibleOutlined, EyeOutlined } from '@ant-design/icons'
import { Button, Typography } from 'antd'
import { useState } from 'react'

interface MaskableSecretProps {
  value?: string | null
  placeholder?: string
}

export function MaskableSecret({
  value,
  placeholder = '—',
}: MaskableSecretProps) {
  const [visible, setVisible] = useState(false)
  const text = value?.trim() ?? ''

  if (!text) {
    return <Typography.Text type="secondary">{placeholder}</Typography.Text>
  }

  const masked = '••••••••'

  return (
    <span
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        gap: 4,
        maxWidth: '100%',
        whiteSpace: 'nowrap',
      }}
    >
      <Typography.Text
        code
        ellipsis={visible ? { tooltip: text } : undefined}
        style={{ margin: 0, maxWidth: 'calc(100% - 28px)', whiteSpace: 'nowrap' }}
      >
        {visible ? text : masked}
      </Typography.Text>
      <Button
        type="text"
        size="small"
        aria-label={visible ? '隐藏' : '显示'}
        icon={visible ? <EyeInvisibleOutlined /> : <EyeOutlined />}
        onClick={() => setVisible((v) => !v)}
        style={{ flexShrink: 0, width: 24, height: 24, padding: 0 }}
      />
    </span>
  )
}