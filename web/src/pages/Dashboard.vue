<template>
  <div class="page">
    <PageHeader :title="t('route.dashboard')" :description="headerDesc">
      <template #actions>
        <div class="segmented" role="group" :aria-label="t('dashboard.rangeAria')">
          <button v-for="d in [7, 30, 90]" :key="d" type="button" :class="{ active: days === d }" @click="days = d">
            {{ t('dashboard.lastDays', { days: d }) }}
          </button>
        </div>
        <button class="btn btn-secondary" type="button" :disabled="refreshing" @click="load(true)">
          <RefreshCw :size="15" :class="{ spin: refreshing }" />
          {{ t('dashboard.refresh') }}
        </button>
      </template>
    </PageHeader>

    <div v-if="error" class="banner banner-danger" role="alert">
      <AlertCircle :size="16" />
      <span class="grow">{{ error }}</span>
      <button class="btn btn-secondary btn-sm" type="button" @click="load()">{{ t('common.retry') }}</button>
    </div>

    <template v-if="loading && !data">
      <div class="kpi-band card">
        <div v-for="i in 4" :key="i" class="kpi">
          <div class="skeleton" style="width: 72px; height: 12px" />
          <div class="skeleton" style="width: 120px; height: 30px; margin-top: 14px" />
          <div class="skeleton" style="width: 150px; height: 12px; margin-top: 14px" />
        </div>
      </div>
      <div class="dash-main">
        <div class="card"><div class="skeleton" style="height: 340px; margin: 22px; border-radius: 12px" /></div>
        <div class="card"><div class="skeleton" style="height: 340px; margin: 22px; border-radius: 12px" /></div>
      </div>
    </template>

    <template v-else-if="data">
      <!-- KPI band -->
      <section class="kpi-band card" :aria-label="t('dashboard.kpiAria')">
        <div class="kpi">
          <div class="kpi-label">{{ t('dashboard.totalRequests') }}</div>
          <div class="kpi-value num">{{ formatNumber(summary.requests) }}</div>
          <div class="kpi-foot">
            <span class="delta" :class="deltas.requests.tone">
              <component :is="deltaIcon(deltas.requests)" v-if="deltas.requests.icon !== 'none'" :size="13" />
              {{ deltas.requests.text }}
            </span>
            <span class="kpi-sub">{{ t('dashboard.successFail', { success: formatNumber(summary.successes), errors: formatNumber(summary.errors) }) }}</span>
          </div>
        </div>
        <div class="kpi">
          <div class="kpi-label">{{ t('dashboard.tokenUsage') }}</div>
          <div class="kpi-value num" :title="formatNumber(summary.total_tokens)">{{ compactNumber(summary.total_tokens) }}</div>
          <div class="kpi-foot">
            <span class="delta" :class="deltas.tokens.tone">
              <component :is="deltaIcon(deltas.tokens)" v-if="deltas.tokens.icon !== 'none'" :size="13" />
              {{ deltas.tokens.text }}
            </span>
            <span class="kpi-sub">{{ t('dashboard.inputOutput', { prompt: compactNumber(summary.prompt_tokens), completion: compactNumber(summary.completion_tokens) }) }}</span>
          </div>
        </div>
        <div class="kpi">
          <div class="kpi-label">{{ t('dashboard.successRate') }}</div>
          <div class="kpi-value num">{{ summary.requests ? formatPercent(summary.success_rate, 1) : '—' }}</div>
          <div class="kpi-foot">
            <span class="delta" :class="deltas.success.tone">
              <component :is="deltaIcon(deltas.success)" v-if="deltas.success.icon !== 'none'" :size="13" />
              {{ deltas.success.text }}
            </span>
            <span class="kpi-sub">{{ t('dashboard.failCount', { n: formatNumber(summary.errors) }) }}</span>
          </div>
        </div>
        <div class="kpi">
          <div class="kpi-label">{{ t('dashboard.avgLatency') }}</div>
          <div class="kpi-value num">{{ summary.successes ? formatLatency(summary.avg_latency_ms) : '—' }}</div>
          <div class="kpi-foot">
            <span class="delta" :class="deltas.latency.tone">
              <component :is="deltaIcon(deltas.latency)" v-if="deltas.latency.icon !== 'none'" :size="13" />
              {{ deltas.latency.text }}
            </span>
            <span class="kpi-sub">{{ t('dashboard.latencyHint') }}</span>
          </div>
        </div>
      </section>

      <!-- Onboarding when no traffic yet -->
      <section v-if="data.summary.requests === 0" class="card onboard">
        <div class="onboard-head">
          <div>
            <h2 class="card-title">{{ t('dashboard.onboardTitle') }}</h2>
            <p class="card-sub">{{ t('dashboard.onboardDesc') }}</p>
          </div>
        </div>
        <ol class="steps">
          <li class="step">
            <span class="step-no">1</span>
            <div class="grow">
              <div class="step-title">{{ t('dashboard.step1Title') }}</div>
              <p class="step-desc">{{ t('dashboard.step1Desc') }}</p>
              <RouterLink class="btn btn-secondary btn-sm" to="/real-accounts">{{ t('dashboard.step1Cta') }} <ArrowRight :size="14" /></RouterLink>
            </div>
          </li>
          <li class="step">
            <span class="step-no">2</span>
            <div class="grow">
              <div class="step-title">{{ t('dashboard.step2Title') }}</div>
              <p class="step-desc">{{ t('dashboard.step2Desc') }}</p>
              <RouterLink class="btn btn-secondary btn-sm" to="/real-models">{{ t('dashboard.step2Cta') }} <ArrowRight :size="14" /></RouterLink>
            </div>
          </li>
          <li class="step">
            <span class="step-no">3</span>
            <div class="grow">
              <div class="step-title">{{ t('dashboard.step3Title') }}</div>
              <p class="step-desc">{{ t('dashboard.step3Desc') }}</p>
              <RouterLink class="btn btn-primary btn-sm" to="/virtual-accounts">{{ t('dashboard.step3Cta') }} <ArrowRight :size="14" /></RouterLink>
            </div>
          </li>
        </ol>
      </section>

      <!-- Trend + protocol share -->
      <section class="dash-main">
        <div class="card">
          <div class="card-head">
            <div>
              <h2 class="card-title">{{ t('dashboard.trendTitle') }}</h2>
              <p class="card-sub">{{ t('dashboard.trendDesc', { from: data.from, to: data.to }) }}</p>
            </div>
          </div>
          <div class="card-body">
            <TokenTrendChart :points="data.trend" />
          </div>
        </div>

        <div class="card">
          <div class="card-head">
            <div>
              <h2 class="card-title">{{ t('dashboard.protocolTitle') }}</h2>
              <p class="card-sub">{{ t('dashboard.protocolDesc', { days: data.days }) }}</p>
            </div>
          </div>
          <div class="card-body">
            <template v-if="protocolRows.length">
              <div class="proto-bar" role="img" :aria-label="protocolAria">
                <i
                  v-for="row in protocolRows"
                  :key="row.protocol"
                  :style="{ width: row.share * 100 + '%', background: row.color }"
                />
              </div>
              <ul class="proto-list">
                <li v-for="row in protocolRows" :key="row.protocol">
                  <i class="proto-dot" :style="{ background: row.color }" />
                  <div class="grow">
                    <div class="proto-name">{{ row.label }}</div>
                    <div class="proto-meta">{{ row.sublabel }}</div>
                  </div>
                  <div class="proto-num">
                    <div class="num proto-count">{{ t('dashboard.requestCount', { n: formatNumber(row.requests) }) }}</div>
                    <div class="proto-tokens num">{{ formatPercent(row.share, 0) }} · {{ compactNumber(row.tokens) }} token</div>
                  </div>
                </li>
              </ul>
            </template>
            <div v-else class="proto-empty">
              <PieChart :size="22" />
              <span>{{ t('dashboard.noRequestData') }}</span>
            </div>
            <div class="proto-note">
              <Info :size="14" />
              <span>{{ t('dashboard.protocolNote') }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- Top lists -->
      <section class="dash-lists">
        <div v-for="board in boards" :key="board.key" class="card">
          <div class="card-head">
            <div>
              <h2 class="card-title">{{ board.title }}</h2>
              <p class="card-sub">{{ board.sub }}</p>
            </div>
            <RouterLink class="link board-link" :to="{ path: '/usage', query: { dimension: board.dimension } }">{{ t('dashboard.details') }}</RouterLink>
          </div>
          <div class="card-body board-body">
            <ul v-if="board.rows.length" class="top-list">
              <li v-for="(row, idx) in board.rows" :key="row.entity_id">
                <span class="rank num">{{ idx + 1 }}</span>
                <div class="grow top-main">
                  <div class="row-between">
                    <span class="top-name truncate" :title="row.entity_name">{{ row.entity_name || t('common.unknown') }}</span>
                    <span class="top-val num" :title="formatNumber(row.total_tokens) + ' ' + t('common.tokens')">{{ compactNumber(row.total_tokens) }}</span>
                  </div>
                  <div class="row-between top-meta">
                    <span class="truncate">{{ row.parent_name || t('dashboard.requestCount', { n: formatNumber(row.requests) }) }}</span>
                    <span class="num">{{ t('dashboard.requestCount', { n: formatNumber(row.requests) }) }}</span>
                  </div>
                  <div class="meter" aria-hidden="true">
                    <i :style="{ width: Math.max(2, (row.total_tokens / board.max) * 100) + '%' }" />
                  </div>
                </div>
              </li>
            </ul>
            <div v-else class="board-empty">{{ t('dashboard.noCalls') }}</div>
          </div>
        </div>
      </section>

      <!-- Recent requests -->
      <section class="card">
        <div class="card-head">
          <div>
            <h2 class="card-title">{{ t('dashboard.recentTitle') }}</h2>
            <p class="card-sub">{{ t('dashboard.recentDesc', { n: data.recent.length }) }}</p>
          </div>
          <RouterLink class="btn btn-secondary btn-sm" to="/usage">{{ t('dashboard.viewUsage') }}</RouterLink>
        </div>
        <div v-if="data.recent.length" class="table-wrap recent-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th>{{ t('common.time') }}</th>
                <th>{{ t('common.virtualModel') }}</th>
                <th>{{ t('common.realModel') }}</th>
                <th>{{ t('common.protocol') }}</th>
                <th>{{ t('common.result') }}</th>
                <th class="col-num">{{ t('common.tokens') }}</th>
                <th class="col-num">{{ t('common.latency') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in data.recent" :key="r.id">
                <td class="nowrap muted" :title="formatDateTime(r.created_at)">{{ formatRelative(r.created_at) }}</td>
                <td>
                  <div class="cell-main mono">{{ r.virtual_model_name }}</div>
                  <div class="cell-sub">{{ r.virtual_account_name }}</div>
                </td>
                <td>
                  <template v-if="r.real_model_id">
                    <div class="cell-main mono">{{ r.real_model_name }}</div>
                    <div class="cell-sub">{{ r.real_account_name }}</div>
                  </template>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <span class="badge" :class="r.protocol === 'anthropic' ? 'badge-warning' : 'badge-info'">{{ protocolLabel(r.protocol) }}</span>
                </td>
                <td>
                  <span class="badge" :class="r.success ? 'badge-success' : 'badge-danger'" :title="r.error_message || ''">
                    <i class="dot" />{{ r.success ? t('common.success') : t('common.failedStatus', { status: r.status_code || '' }) }}
                  </span>
                </td>
                <td class="col-num">
                  <span class="strong num">{{ formatNumber(r.total_tokens) }}</span>
                  <div class="cell-sub num">{{ t('dashboard.inOutShort', { i: formatNumber(r.prompt_tokens), o: formatNumber(r.completion_tokens) }) }}</div>
                </td>
                <td class="col-num num">{{ formatLatency(r.latency_ms) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-else :title="t('dashboard.emptyTitle')" :description="t('dashboard.emptyDesc')">
          <template #icon><Activity :size="21" /></template>
        </EmptyState>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Activity, AlertCircle, ArrowDownRight, ArrowRight, ArrowUpRight, BarChart3, Info, Minus, PieChart, RefreshCw } from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import TokenTrendChart from '@/components/TokenTrendChart.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { StatsOverview } from '@/api/types'
import { locale, t } from '@/i18n'
import {
  compactNumber,
  formatDateTime,
  formatLatency,
  formatNumber,
  formatPercent,
  formatRelative,
  protocolLabel,
} from '@/utils/format'

const days = ref(7)
const data = ref<StatsOverview | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const error = ref('')

const headerDesc = computed(() => {
  if (!data.value) return t('dashboard.headerDesc')
  return t('dashboard.headerDescRange', { from: data.value.from, to: data.value.to })
})

async function load(silent = false) {
  if (silent) refreshing.value = true
  else loading.value = true
  error.value = ''
  try {
    data.value = await api.statsOverview(days.value)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : t('dashboard.loadFailed')
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

watch(days, () => load())
onMounted(() => load())

const summary = computed(() => data.value?.summary || {
  requests: 0, successes: 0, errors: 0, success_rate: 0, prompt_tokens: 0, completion_tokens: 0, total_tokens: 0, avg_latency_ms: 0,
})

interface Delta {
  text: string
  tone: 'good' | 'bad' | 'neutral'
  icon: 'up' | 'down' | 'none'
}

function buildDelta(current: number, previous: number, higherIsBetter: boolean, isRate = false): Delta {
  if (isRate) {
    const cur = current
    const prev = previous
    const pp = (cur - prev) * 100
    if (Math.abs(pp) < 0.05) return { text: t('dashboard.deltaFlat'), tone: 'neutral', icon: 'none' }
    const up = pp > 0
    return {
      text: t('dashboard.deltaPp', { value: `${up ? '+' : ''}${pp.toFixed(1)}` }),
      tone: higherIsBetter === up ? 'good' : 'bad',
      icon: up ? 'up' : 'down',
    }
  }
  if (previous === 0) {
    if (current === 0) return { text: t('dashboard.deltaFromZero'), tone: 'neutral', icon: 'none' }
    return { text: t('dashboard.deltaNew'), tone: 'neutral', icon: 'up' }
  }
  const ratio = (current - previous) / previous
  if (Math.abs(ratio) < 0.0005) return { text: t('dashboard.deltaFlat'), tone: 'neutral', icon: 'none' }
  const up = ratio > 0
  return {
    text: t('dashboard.deltaPct', { value: `${up ? '+' : ''}${(ratio * 100).toFixed(1)}` }),
    tone: higherIsBetter === up ? 'good' : 'bad',
    icon: up ? 'up' : 'down',
  }
}

const deltas = computed(() => {
  const cur = data.value?.summary
  const prev = data.value?.previous
  if (!cur || !prev) {
    const empty: Delta = { text: '—', tone: 'neutral', icon: 'none' }
    return { requests: empty, tokens: empty, success: empty, latency: empty }
  }
  return {
    requests: buildDelta(cur.requests, prev.requests, true),
    tokens: buildDelta(cur.total_tokens, prev.total_tokens, true),
    success: cur.requests || prev.requests
      ? buildDelta(cur.success_rate, prev.success_rate, true, true)
      : { text: '—', tone: 'neutral' as const, icon: 'none' as const },
    latency: buildDelta(cur.avg_latency_ms, prev.avg_latency_ms, false),
  }
})

function deltaIcon(d: Delta) {
  if (d.icon === 'up') return ArrowUpRight
  if (d.icon === 'down') return ArrowDownRight
  return Minus
}

const protocols = computed(() => {
  const rows = data.value?.protocol_share || []
  const totalReq = rows.reduce((sum, r) => sum + r.requests, 0)
  return { rows, totalReq }
})

const protocolRows = computed(() => {
  const { rows, totalReq } = protocols.value
  if (!totalReq) return []
  const palette: Record<string, { color: string; label: string; sublabel: string }> = {
    openai: { color: '#257de0', label: 'OpenAI', sublabel: 'Chat Completions · /chat/completions' },
    anthropic: { color: '#f47230', label: 'Anthropic', sublabel: 'Messages · /v1/messages' },
  }
  const list = rows
    .map((r) => ({
      protocol: r.protocol,
      requests: r.requests,
      tokens: r.total_tokens,
      share: r.requests / totalReq,
      color: palette[r.protocol]?.color || 'oklch(0.62 0.02 160)',
      label: palette[r.protocol]?.label || r.protocol || t('common.other'),
      sublabel: palette[r.protocol]?.sublabel || t('common.unknownProtocol'),
    }))
    .sort((a, b) => b.requests - a.requests)
  return list
})

const protocolAria = computed(() =>
  protocolRows.value.map((r) => t('dashboard.protocolShare', { label: r.label, pct: (r.share * 100).toFixed(1) })).join(locale.value === 'ar' ? '، ' : ', '),
)

const boards = computed(() => {
  const d = data.value
  const make = (
    key: string,
    title: string,
    sub: string,
    dimension: 'virtual_model' | 'real_model' | 'real_account',
    rows: StatsOverview['top_virtual_models'],
  ) => ({
    key,
    title,
    sub,
    dimension,
    rows,
    max: Math.max(1, ...rows.map((r) => r.total_tokens)),
  })
  return [
    make('vm', t('dashboard.topVirtualModels'), t('dashboard.sortedByTokens'), 'virtual_model', d?.top_virtual_models || []),
    make('rm', t('dashboard.topRealModels'), t('dashboard.sortedByTokens'), 'real_model', d?.top_real_models || []),
    make('ra', t('dashboard.topRealAccounts'), t('dashboard.sortedByTokens'), 'real_account', d?.top_real_accounts || []),
  ]
})
</script>

<style scoped>
.kpi-band {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.kpi {
  padding: 20px 24px 18px;
  min-width: 0;
}

.kpi + .kpi {
  border-left: 1px solid var(--border);
}

.kpi-label {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--muted);
}

.kpi-value {
  margin-top: 8px;
  font-size: 32px;
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: -0.03em;
  color: var(--ink);
}

.kpi-foot {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 6px 10px;
  flex-wrap: wrap;
  font-size: 12px;
}

.delta {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-weight: 650;
  white-space: nowrap;
}

.delta.good {
  color: var(--green-ink);
}

.delta.bad {
  color: var(--red-ink);
}

.delta.neutral {
  color: var(--muted);
}

.kpi-sub {
  color: var(--muted);
  white-space: nowrap;
}

.spin {
  animation: rotate 0.9s linear infinite;
}
@keyframes rotate {
  to {
    transform: rotate(360deg);
  }
}

.dash-main {
  display: grid;
  grid-template-columns: minmax(0, 2.05fr) minmax(290px, 1fr);
  gap: 18px;
  align-items: stretch;
}

.proto-bar {
  display: flex;
  gap: 2px;
  height: 8px;
  border-radius: 999px;
  overflow: hidden;
  background: var(--surface-strong);
  margin: 4px 0 18px;
}

.proto-bar i {
  display: block;
  height: 100%;
  border-radius: 999px;
  min-width: 3px;
  transition: width 0.3s var(--ease-out);
}

.proto-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.proto-list li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.proto-dot {
  width: 9px;
  height: 9px;
  border-radius: 3px;
  margin-top: 5px;
  flex: none;
}

.proto-name {
  font-size: 13.5px;
  font-weight: 650;
  line-height: 1.4;
}

.proto-meta {
  font-size: 12px;
  color: var(--muted);
  margin-top: 1px;
  line-height: 1.5;
}

.proto-num {
  text-align: right;
  flex: none;
}

.proto-count {
  font-size: 13.5px;
  font-weight: 650;
}

.proto-tokens {
  font-size: 12px;
  color: var(--muted);
  margin-top: 1px;
  white-space: nowrap;
}

.proto-note {
  display: flex;
  gap: 8px;
  margin-top: 20px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
  font-size: 12px;
  line-height: 1.65;
  color: var(--muted);
}

.proto-note svg {
  flex: none;
  margin-top: 2px;
}

.proto-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 150px;
  color: var(--muted);
  font-size: 13px;
}

.dash-lists {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.board-link {
  font-size: 12.5px;
  white-space: nowrap;
  flex: none;
}

.board-body {
  padding-top: 12px;
}

.top-list {
  display: flex;
  flex-direction: column;
}

.top-list li {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  padding: 10px 0;
}

.top-list li + li {
  border-top: 1px solid var(--border);
}

.rank {
  width: 22px;
  height: 22px;
  border-radius: 7px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  display: grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 650;
  color: var(--ink-2);
  flex: none;
  margin-top: 1px;
}

.top-list li:first-child .rank {
  background: var(--brand-soft);
  border-color: var(--brand-line);
  color: oklch(0.34 0.09 130);
}

.top-main {
  min-width: 0;
}

.top-name {
  font-size: 13px;
  font-weight: 650;
  color: var(--ink);
}

.top-val {
  font-size: 13px;
  font-weight: 650;
  color: var(--ink);
  flex: none;
  padding-left: 8px;
}

.top-meta {
  margin-top: 1px;
  font-size: 12px;
  color: var(--muted);
  gap: 8px;
}

.meter {
  margin-top: 7px;
  height: 4px;
  background: var(--surface-strong);
  border-radius: 999px;
  overflow: hidden;
}

.meter i {
  display: block;
  height: 100%;
  background: #257de0;
  border-radius: 999px;
}

.board-empty {
  padding: 28px 0 30px;
  text-align: center;
  font-size: 13px;
  color: var(--muted);
}

.recent-wrap {
  margin-top: 16px;
}

.strong {
  font-weight: 650;
}

/* onboarding */
.onboard {
  padding: 20px 22px 22px;
}

.onboard-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.steps {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-top: 16px;
}

.step {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
}

.step-no {
  width: 26px;
  height: 26px;
  border-radius: 8px;
  background: var(--brand);
  color: var(--brand-ink);
  display: grid;
  place-items: center;
  font-weight: 700;
  font-size: 13px;
  flex: none;
}

.step-title {
  font-size: 14px;
  font-weight: 650;
}

.step-desc {
  margin: 4px 0 12px;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--muted);
}

@media (max-width: 1180px) {
  .kpi-band {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .kpi:nth-child(3) {
    border-left: none;
  }
  .kpi:nth-child(n + 3) {
    border-top: 1px solid var(--border);
  }
  .dash-main {
    grid-template-columns: minmax(0, 1fr);
  }
  .dash-lists {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .dash-lists > :last-child {
    grid-column: 1 / -1;
  }
  .steps {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 720px) {
  .kpi-band {
    grid-template-columns: minmax(0, 1fr);
  }
  .kpi + .kpi {
    border-left: none;
    border-top: 1px solid var(--border);
  }
  .kpi {
    padding: 16px 18px;
  }
  .kpi-value {
    font-size: 28px;
  }
  .dash-lists {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
