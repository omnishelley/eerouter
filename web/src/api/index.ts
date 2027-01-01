import { qs, request } from './http'
import type {
  BreakdownRow,
  CacheListResponse,
  CacheRecord,
  CaptureSettings,
  FlushResponse,
  HealthInfo,
  Paginated,
  RealAccount,
  RealModel,
  RoutePreviewRequest,
  RoutePreviewResponse,
  StatsOverview,
  StatsUsageResponse,
  SystemInfo,
  UsageCleanupRequest,
  UsageCleanupResult,
  UsageEntitiesResponse,
  Target,
  UsageDimension,
  VirtualAccount,
  VirtualModel,
  VirtualModelDetail,
} from './types'

export interface ListParams {
  page?: number
  page_size?: number
  q?: string
  [key: string]: string | number | undefined
}

export interface CacheListParams extends ListParams {
  protocol?: string
  status?: string
  source?: string
  from?: string
  to?: string
}

let appModeCache: Promise<'standard' | 'lite'> | null = null

// appMode resolves the server mode once per page load so the UI can hide
// features that lite mode does not provide (cache records).
export function appMode(): Promise<'standard' | 'lite'> {
  if (!appModeCache) {
    appModeCache = api
      .health()
      .then((h) => (h.mode === 'lite' ? 'lite' : 'standard'))
      .catch(() => 'standard' as const)
  }
  return appModeCache
}

export function resetAppMode() {
  appModeCache = null
}

export const api = {
  // auth
  login: (username: string, password: string) =>
    request<{ username: string }>('POST', '/api/auth/login', { username, password }, { skipAuthRedirect: true }),
  logout: () => request<{ ok: boolean }>('POST', '/api/auth/logout'),
  me: () => request<{ username: string }>('GET', '/api/auth/me', undefined, { skipAuthRedirect: true }),
  // Health returns HTTP 503 with a JSON body when a dependency is down, so it
  // bypasses the throwing request helper and always resolves to a status object.
  health: async (): Promise<HealthInfo> => {
    try {
      const res = await fetch('/api/health', { credentials: 'same-origin', headers: { Accept: 'application/json' } })
      const data = (await res.json()) as HealthInfo
      return data
    } catch {
      return { status: 'degraded', mysql: false, redis: false, version: '', time: '' }
    }
  },
  systemInfo: () => request<SystemInfo>('GET', '/api/system/info'),

  // virtual accounts
  generateVirtualKey: () => request<{ api_key: string }>('GET', '/api/virtual-accounts/generate-key'),
  listVirtualAccounts: (params: ListParams = {}) =>
    request<Paginated<VirtualAccount>>('GET', `/api/virtual-accounts${qs(params)}`),
  createVirtualAccount: (data: { name: string; api_key?: string; description: string; enabled: boolean }) =>
    request<VirtualAccount>('POST', '/api/virtual-accounts', data),
  updateVirtualAccount: (id: number, data: { name: string; description: string; enabled: boolean }) =>
    request<VirtualAccount>('PUT', `/api/virtual-accounts/${id}`, data),
  deleteVirtualAccount: (id: number) => request<{ ok: boolean }>('DELETE', `/api/virtual-accounts/${id}`),
  rotateVirtualKey: (id: number) => request<{ api_key: string }>('POST', `/api/virtual-accounts/${id}/rotate-key`),

  // real accounts
  listRealAccounts: (params: ListParams = {}) =>
    request<Paginated<RealAccount>>('GET', `/api/real-accounts${qs(params)}`),
  createRealAccount: (data: Partial<RealAccount> & { api_key: string; name: string }) =>
    request<RealAccount>('POST', '/api/real-accounts', data),
  updateRealAccount: (id: number, data: Partial<RealAccount> & { name: string }) =>
    request<RealAccount>('PUT', `/api/real-accounts/${id}`, data),
  deleteRealAccount: (id: number) => request<{ ok: boolean }>('DELETE', `/api/real-accounts/${id}`),

  // real models
  listRealModels: (params: ListParams = {}) =>
    request<Paginated<RealModel>>('GET', `/api/real-models${qs(params)}`),
  createRealModel: (data: {
    real_account_id: number
    model_id: string
    context_window: number
    max_output_tokens: number
    description: string
    enabled: boolean
  }) => request<RealModel>('POST', '/api/real-models', data),
  updateRealModel: (
    id: number,
    data: Partial<{
      model_id: string
      context_window: number
      max_output_tokens: number
      description: string
      enabled: boolean
    }>,
  ) => request<RealModel>('PUT', `/api/real-models/${id}`, data),
  deleteRealModel: (id: number) => request<{ ok: boolean }>('DELETE', `/api/real-models/${id}`),

  // virtual models
  listVirtualModels: (params: ListParams = {}) =>
    request<Paginated<VirtualModel>>('GET', `/api/virtual-models${qs(params)}`),
  getVirtualModel: (id: number) => request<VirtualModelDetail>('GET', `/api/virtual-models/${id}`),
  createVirtualModel: (data: {
    virtual_account_id: number
    model_id: string
    context_window: number
    max_output_tokens: number
    description: string
    enabled: boolean
  }) => request<VirtualModel>('POST', '/api/virtual-models', data),
  updateVirtualModel: (
    id: number,
    data: Partial<{
      virtual_account_id: number
      model_id: string
      context_window: number
      max_output_tokens: number
      description: string
      enabled: boolean
      routing_mode: string
      routing_strategy: string
      routing_rules: VirtualModel['routing_rules']
      rule_fallback: boolean
    }>,
  ) => request<VirtualModel>('PUT', `/api/virtual-models/${id}`, data),
  deleteVirtualModel: (id: number) => request<{ ok: boolean }>('DELETE', `/api/virtual-models/${id}`),
  addTargets: (virtualModelId: number, data: { real_model_ids: number[]; priority?: number; weight?: number; enabled?: boolean }) =>
    request<{ items: Target[] }>('POST', `/api/virtual-models/${virtualModelId}/targets`, data),
  updateTarget: (targetId: number, data: { priority?: number; weight?: number; enabled?: boolean }) =>
    request<Target>('PUT', `/api/targets/${targetId}`, data),
  deleteTarget: (targetId: number) => request<{ ok: boolean }>('DELETE', `/api/targets/${targetId}`),
  previewRoute: (virtualModelId: number, data: RoutePreviewRequest) =>
    request<RoutePreviewResponse>('POST', `/api/virtual-models/${virtualModelId}/route-preview`, data),

  // cache
  getCaptureSettings: () => request<CaptureSettings>('GET', '/api/cache/settings'),
  updateCaptureSettings: (data: CaptureSettings) => request<CaptureSettings>('PUT', '/api/cache/settings', data),
  listCacheRecords: (params: CacheListParams = {}) =>
    request<CacheListResponse>('GET', `/api/cache/records${qs(params)}`),
  getCacheRecord: (id: string) => request<CacheRecord>('GET', `/api/cache/records/${encodeURIComponent(id)}`),
  flushCache: () => request<FlushResponse>('POST', '/api/cache/flush'),

  // stats
  statsOverview: (days: number) => request<StatsOverview>('GET', `/api/stats/overview${qs({ days })}`),
  statsUsage: (params: { dimension: UsageDimension; from?: string; to?: string; q?: string }) =>
    request<StatsUsageResponse>('GET', `/api/stats/usage${qs(params)}`),
  statsUsageEntities: (dimension: UsageDimension) =>
    request<UsageEntitiesResponse>('GET', `/api/stats/usage/entities${qs({ dimension })}`),
  cleanupStats: (data: UsageCleanupRequest) => request<UsageCleanupResult>('POST', '/api/stats/cleanup', data),
}

export type { BreakdownRow }
