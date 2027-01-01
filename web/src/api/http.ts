import { locale, t } from '@/i18n'

export class ApiError extends Error {
  status: number
  code: string
  data: unknown

  constructor(message: string, status: number, code = '', data: unknown = null) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.data = data
  }
}

type UnauthorizedHandler = () => void
let unauthorizedHandler: UnauthorizedHandler | null = null

export function setUnauthorizedHandler(handler: UnauthorizedHandler | null) {
  unauthorizedHandler = handler
}

interface RequestOptions {
  signal?: AbortSignal
  skipAuthRedirect?: boolean
}

export async function request<T>(
  method: string,
  url: string,
  body?: unknown,
  options: RequestOptions = {},
): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json', 'Accept-Language': locale.value }
  let payload: string | undefined
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }
  let res: Response
  try {
    res = await fetch(url, {
      method,
      headers,
      body: payload,
      credentials: 'same-origin',
      signal: options.signal,
    })
  } catch (err) {
    if ((err as Error)?.name === 'AbortError') throw err
    throw new ApiError(t('error.network'), 0, 'network_error')
  }

  const text = await res.text()
  let data: any = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }
  if (!res.ok) {
    const code = data?.error?.code || ''
    const message =
      translateErrorCode(code, res.status) || data?.error?.message || data?.message || text?.slice(0, 200) || t('error.http', { status: res.status })
    if (res.status === 401 && !options.skipAuthRedirect) {
      unauthorizedHandler?.()
    }
    throw new ApiError(message, res.status, code, data)
  }
  return data as T
}

export function qs(params: Record<string, string | number | boolean | undefined | null>): string {
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') continue
    sp.set(key, String(value))
  }
  const str = sp.toString()
  return str ? `?${str}` : ''
}


const ERROR_CODE_KEYS: Record<string, string> = {
  unauthorized: 'error.unauthorized',
  invalid_credentials: 'error.invalidCredentials',
  session_unavailable: 'error.sessionUnavailable',
  not_found: 'error.notFound',
  conflict: 'error.conflict',
  internal_error: 'error.internal',
  network_error: 'error.network',
}

function translateErrorCode(code: string, status: number): string {
  if (code && ERROR_CODE_KEYS[code]) return t(ERROR_CODE_KEYS[code])
  if (status === 401) return t('error.unauthorized')
  return ''
}
