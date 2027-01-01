import { localeTag, t } from '@/i18n'

export function formatNumber(n: number | null | undefined): string {
  if (n === null || n === undefined || Number.isNaN(n)) return '0'
  return Math.round(n).toLocaleString(localeTag.value)
}

export function compactNumber(n: number | null | undefined, digits = 1): string {
  if (n === null || n === undefined || Number.isNaN(n)) return '0'
  const abs = Math.abs(n)
  if (abs < 1000) return String(Math.round(n))
  const units = [
    { v: 1e9, s: 'B' },
    { v: 1e6, s: 'M' },
    { v: 1e3, s: 'K' },
  ]
  for (const u of units) {
    if (abs >= u.v) {
      const val = n / u.v
      const fixed = Math.abs(val) >= 100 ? val.toFixed(0) : val.toFixed(digits)
      return `${fixed.replace(/\.0+$/, '')}${u.s}`
    }
  }
  return String(Math.round(n))
}

export function formatPercent(v: number | null | undefined, digits = 1): string {
  if (v === null || v === undefined || Number.isNaN(v)) return '—'
  return `${(v * 100).toFixed(digits)}%`
}

export function formatLatency(ms: number | null | undefined): string {
  if (ms === null || ms === undefined || Number.isNaN(ms) || ms <= 0) return '—'
  if (ms < 1000) return `${Math.round(ms)} ms`
  return `${(ms / 1000).toFixed(2)} s`
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function pad(n: number): string {
  return n < 10 ? `0${n}` : String(n)
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function formatRelative(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  const diff = Date.now() - d.getTime()
  if (diff < 0) return formatDateTime(iso)
  if (diff < 60_000) return t('time.justNow')
  if (diff < 3_600_000) return t('time.minutesAgo', { n: Math.floor(diff / 60_000) })
  if (diff < 86_400_000) return t('time.hoursAgo', { n: Math.floor(diff / 3_600_000) })
  if (diff < 7 * 86_400_000) return t('time.daysAgo', { n: Math.floor(diff / 86_400_000) })
  return formatDateTime(iso)
}

export function maskKey(key: string): string {
  if (!key) return '—'
  if (key.length <= 8) return '••••••••'
  const head = key.startsWith('ee-') ? key.slice(0, 3) : key.slice(0, 3)
  return `${head}••••••••${key.slice(-4)}`
}

export function relativeChange(current: number, previous: number): number | null {
  if (!previous) return current > 0 ? null : 0
  return (current - previous) / previous
}

export function localDateString(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function daysAgo(days: number): Date {
  const d = new Date()
  d.setHours(0, 0, 0, 0)
  d.setDate(d.getDate() - days)
  return d
}

export function protocolLabel(p: string): string {
  if (p === 'openai') return 'OpenAI'
  if (p === 'anthropic') return 'Anthropic'
  return p || t('common.unknown')
}

export function strategyLabel(s: string): string {
  switch (s) {
    case 'priority':
      return t('strategy.priority')
    case 'weighted':
      return t('strategy.weighted')
    case 'round_robin':
      return t('strategy.round_robin')
    case 'least_latency':
      return t('strategy.least_latency')
    default:
      return s
  }
}
