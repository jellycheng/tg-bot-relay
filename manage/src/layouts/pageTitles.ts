export const PAGE_TITLES: { match: (path: string) => boolean; title: string }[] =
  [
    { match: (p) => p === '/account', title: '个人中心' },
    { match: (p) => p.startsWith('/bots'), title: 'Bot 管理' },
    { match: (p) => p.startsWith('/messages'), title: '回调消息' },
    { match: (p) => p.startsWith('/apps'), title: '接入应用' },
    { match: (p) => p.startsWith('/admins'), title: '管理员' },
    { match: (p) => p === '/', title: '概览' },
  ]

export function resolvePageTitle(pathname: string): string {
  return PAGE_TITLES.find((x) => x.match(pathname))?.title ?? '管理后台'
}