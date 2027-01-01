export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface VirtualAccount {
  id: number
  name: string
  api_key: string
  description: string
  enabled: boolean
  model_count: number
  total_tokens: number
  created_at: string
  updated_at: string
}

export interface RealAccount {
  id: number
  name: string
  api_key: string
  openai_base_url: string
  openai_enabled: boolean
  anthropic_base_url: string
  anthropic_enabled: boolean
  description: string
  enabled: boolean
  model_count: number
  total_tokens: number
  created_at: string
  updated_at: string
}

export interface RealModel {
  id: number
  real_account_id: number
  account_name: string
  model_id: string
  context_window: number
  max_output_tokens: number
  description: string
  enabled: boolean
  mapping_count: number
  created_at: string
  updated_at: string
}

export interface RoutingRule {
  id: string
  name: string
  condition: string
  targets: number[]
  enabled: boolean
}

export type RoutingStrategy = 'priority' | 'weighted' | 'round_robin' | 'least_latency'
export type RoutingMode = 'preset' | 'rules'

export interface VirtualModel {
  id: number
  virtual_account_id: number
  virtual_account_name: string
  model_id: string
  context_window: number
  max_output_tokens: number
  routing_mode: RoutingMode
  routing_strategy: RoutingStrategy
  routing_rules: RoutingRule[]
  rule_fallback: boolean
  description: string
  enabled: boolean
  target_count: number
  created_at: string
  updated_at: string
}

export interface Target {
  id: number
  virtual_model_id: number
  real_model_id: number
  real_account_id: number
  real_account_name: string
  real_account_enabled: boolean
  model_id: string
  context_window: number
  max_output_tokens: number
  real_model_enabled: boolean
  openai_enabled: boolean
  anthropic_enabled: boolean
  priority: number
  weight: number
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface VirtualModelDetail {
  model: VirtualModel
  targets: Target[]
}

export interface RoutePreviewRequest {
  protocol: 'openai' | 'anthropic'
  tokens: number
  max_output_tokens: number
  stream: boolean
  has_tools: boolean
  has_images: boolean
  message_count: number
  user: string
  headers: Record<string, string>
}

export interface RoutePreviewResponse {
  routing_mode: RoutingMode
  routing_strategy: RoutingStrategy
  rule_fallback: boolean
  matched_rule_id: string
  matched_rule_name: string
  candidates: Target[]
  skipped: Array<{ target_id: number; real_account_name: string; real_model_id: string; reason: string }>
}

export interface UsageRecord {
  id: number
  request_id: string
  virtual_account_id: number
  virtual_account_name: string
  virtual_model_id: number
  virtual_model_name: string
  real_account_id: number
  real_account_name: string
  real_model_id: number
  real_model_name: string
  protocol: string
  success: boolean
  status_code: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  latency_ms: number
  ttft_ms: number
  attempt_count: number
  error_message: string
  created_at: string
}

export interface CacheRecordMeta {
  id: string
  request_id: string
  virtual_account_id: number
  virtual_account_name: string
  virtual_model_id: number
  virtual_model_name: string
  real_account_id: number
  real_account_name: string
  real_model_id: number
  real_model_name: string
  protocol: string
  stream: boolean
  status_code: number
  success: boolean
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  latency_ms: number
  attempt_count: number
  request_truncated: boolean
  response_truncated: boolean
  has_request_body: boolean
  has_response_body: boolean
  error_message: string
  created_at: string
  source?: 'redis' | 'mysql'
}

export interface CacheRecord extends Omit<CacheRecordMeta, 'has_request_body' | 'has_response_body'> {
  request_body: string
  response_body: string
}

export interface CacheListResponse extends Paginated<CacheRecordMeta> {
  pending_count: number
  source: string
}

export interface CaptureSettings {
  enabled: boolean
  ttl_seconds: number
  retention_days: number
  flush_interval_seconds: number
  batch_size: number
  only_successful: boolean
  capture_request: boolean
  capture_response: boolean
  virtual_account_ids: number[]
  virtual_model_ids: number[]
  keyword: string
  min_total_tokens: number
  max_total_tokens: number
  max_body_bytes: number
  queue_max_items: number
  updated_at?: string
}

export interface FlushResponse {
  flushed: number
  pending_count: number
}

export interface StatsSummary {
  requests: number
  successes: number
  errors: number
  success_rate: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  avg_latency_ms: number
}

export interface TrendPoint {
  date: string
  requests: number
  successes: number
  errors: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
}

export interface BreakdownRow {
  entity_id: number
  entity_name: string
  parent_name: string
  requests: number
  successes: number
  errors: number
  success_rate: number
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  avg_latency_ms: number
}

export interface ProtocolShareRow {
  protocol: string
  requests: number
  total_tokens: number
}

export interface StatsOverview {
  days: number
  from: string
  to: string
  summary: StatsSummary
  previous: StatsSummary
  trend: TrendPoint[]
  protocol_share: ProtocolShareRow[]
  top_virtual_models: BreakdownRow[]
  top_real_models: BreakdownRow[]
  top_real_accounts: BreakdownRow[]
  recent: UsageRecord[]
}

export interface StatsUsageResponse {
  dimension: UsageDimension
  from: string
  to: string
  items: BreakdownRow[]
  totals: BreakdownRow
}

export interface UsageEntity {
  entity_id: number
  entity_name: string
  parent_name: string
}

export interface UsageEntitiesResponse {
  dimension: UsageDimension
  items: UsageEntity[]
}

export interface UsageCleanupRequest {
  before: string
  dimension?: UsageDimension | ''
  entity_id?: number
  dry_run?: boolean
}

export interface UsageCleanupResult {
  dry_run: boolean
  before: string
  dimension: string
  entity_id: number
  matched?: number
  deleted?: number
}

export type UsageDimension = 'virtual_account' | 'virtual_model' | 'real_account' | 'real_model'

export interface SystemInfo {
  version: string
  mode?: 'standard' | 'lite'
  sqlite_path?: string
  public_base_url: string
  openai_base_url: string
  openai_format: string
  openai_endpoint: string
  anthropic_base_url: string
  anthropic_format: string
  anthropic_endpoint: string
  database: string
  mysql_addr: string
  redis_addr: string
  redis_db: number
  config_file: string
  key_prefix: string
}

export interface HealthInfo {
  status: string
  mode?: 'standard' | 'lite'
  sqlite?: boolean
  mysql: boolean
  redis: boolean
  version: string
  time: string
}
