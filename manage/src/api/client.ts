import { clearAuth, getToken } from '../auth/storage'
import type { ApiResponse } from '../types/api'
import { toUserMessage } from '../utils/apiMessage'

const API_PREFIX =
  import.meta.env.VITE_API_BASE_URL?.replace(/\/$/, '') ?? ''

export function isRequestAborted(error: unknown): boolean {
  return (
    (error instanceof DOMException || error instanceof Error) &&
    error.name === 'AbortError'
  )
}

export class ApiError extends Error {
  code: number
  httpStatus: number

  constructor(message: string, code: number, httpStatus: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.httpStatus = httpStatus
  }
}

type RequestOptions = Omit<RequestInit, 'body'> & {
  body?: unknown
  auth?: boolean
}

export async function request<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const { body, auth = true, headers: initHeaders, ...rest } = options
  const headers = new Headers(initHeaders)

  if (body !== undefined) {
    headers.set('Content-Type', 'application/json')
  }
  if (auth) {
    const token = getToken()
    if (token) {
      headers.set('Authorization', `Bearer ${token}`)
    }
  }

  const res = await fetch(`${API_PREFIX}${path}`, {
    ...rest,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  let json: ApiResponse<T>
  try {
    json = (await res.json()) as ApiResponse<T>
  } catch {
    throw new ApiError('响应解析失败', -1, res.status)
  }

  if (res.status === 401 && auth) {
    clearAuth()
    if (typeof window !== 'undefined' && !window.location.pathname.startsWith('/login')) {
      window.location.href = '/login'
    }
  }

  if (!res.ok || json.code !== 0) {
    throw new ApiError(
      toUserMessage(json.msg || '请求失败'),
      json.code ?? res.status,
      res.status,
    )
  }

  return json.data as T
}