import dayjs, { APP_TIMEZONE } from './dayjs'

export function formatDateTime(value: string | undefined | null): string {
  if (!value) return '—'
  const d = dayjs(value).tz(APP_TIMEZONE)
  return d.isValid() ? d.format('YYYY-MM-DD HH:mm:ss') : value
}