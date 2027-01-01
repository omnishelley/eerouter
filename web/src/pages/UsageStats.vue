<template>
  <div class="page">
    <PageHeader
      :title="t('route.usage')"
      :description="t('usage.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :title="t('usage.cleanupBtn')" @click="openCleanup">
          <Trash2 :size="15" />
          {{ t('usage.cleanupBtn') }}
        </button>
        <button class="btn btn-secondary" type="button" :disabled="loading" :title="t('usage.refreshTitle')" @click="load()">
          <RefreshCw :size="15" :class="{ spin: loading }" />
          {{ t('common.refresh') }}
        </button>
      </template>
    </PageHeader>

    <!-- dimension tabs -->
    <div class="dim-tabs" role="tablist" :aria-label="t('usage.dimAria')">
      <button
        v-for="d in dimensions"
        :key="d.value"
        type="button"
        role="tab"
        :aria-selected="dimension === d.value"
        class="dim-tab"
        :class="{ active: dimension === d.value }"
        @click="setDimension(d.value)"
      >
        <component :is="d.icon" :size="16" />
        <span>{{ d.label }}</span>
      </button>
    </div>

    <div v-if="error" class="banner banner-danger" role="alert">
      <AlertCircle :size="16" />
      <span class="grow">{{ error }}</span>
      <button class="btn btn-secondary btn-sm" type="button" @click="load()">{{ t('common.retry') }}</button>
    </div>

    <section class="card">
      <div class="card-head with-border filter-head">
        <div class="filters">
          <div class="search-box">
            <Search :size="16" />
            <input v-model="searchInput" class="input" type="search" :placeholder="t('usage.searchPlaceholder', { label: dimensionMeta.label })" :aria-label="t('usage.searchAria', { label: dimensionMeta.label })" />
          </div>
          <div class="segmented" role="group" :aria-label="t('usage.rangeAria')">
            <button v-for="p in presets" :key="p.days" type="button" :class="{ active: activePreset === p.days }" @click="applyPreset(p.days)">{{ p.label }}</button>
          </div>
          <div class="date-range">
            <input v-model="fromDate" class="input input-sm num" type="text" inputmode="numeric" placeholder="YYYY-MM-DD" maxlength="10" :aria-label="t('usage.startDate')" />
            <span class="muted">{{ t('usage.to') }}</span>
            <input v-model="toDate" class="input input-sm num" type="text" inputmode="numeric" placeholder="YYYY-MM-DD" maxlength="10" :aria-label="t('usage.endDate')" />
          </div>
        </div>
        <div class="range-text">
          <CalendarRange :size="14" />
          <span>{{ t('usage.rangeSummaryPrefix') }} <strong class="num">{{ data?.from || fromDate }}</strong> {{ t('usage.to') }} <strong class="num">{{ data?.to || toDate }}</strong></span>
        </div>
      </div>

      <div v-if="rangeError" class="inline-error" role="alert">
        <AlertCircle :size="14" /> {{ rangeError }}
      </div>

      <div v-if="loading && items.length === 0" class="loading-rows">
        <div v-for="i in 5" :key="i" class="loading-row">
          <div class="skeleton" style="width: 24px; height: 14px" />
          <div class="skeleton" style="width: 180px; height: 14px" />
          <div class="skeleton" style="width: 60px; height: 14px" />
          <div class="skeleton" style="width: 70px; height: 14px" />
          <div class="skeleton" style="width: 80px; height: 14px" />
          <div class="skeleton" style="width: 80px; height: 14px" />
          <div class="skeleton" style="width: 100px; height: 14px" />
        </div>
      </div>

      <template v-else-if="items.length > 0">
        <div class="table-wrap" :class="{ refreshing: loading }">
          <table class="data-table usage-table">
            <thead>
              <tr>
                <th class="col-rank">#</th>
                <th>{{ dimensionMeta.label }}{{ dimensionMeta.parentLabel ? ` / ${dimensionMeta.parentLabel}` : '' }}</th>
                <th class="col-num">{{ t('usage.requestsCol') }}</th>
                <th class="col-num">{{ t('usage.successRateCol') }}</th>
                <th class="col-num">{{ t('chart.promptTokens') }}</th>
                <th class="col-num">{{ t('chart.completionTokens') }}</th>
                <th class="col-num">{{ t('usage.totalTokensCol') }}</th>
                <th class="col-num">{{ t('usage.avgLatencyCol') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, idx) in items" :key="row.entity_id">
                <td class="col-rank num muted">{{ idx + 1 }}</td>
                <td>
                  <component
                    :is="dimension === 'virtual_model' ? RouterLink : 'span'"
                    v-bind="dimension === 'virtual_model' ? { to: `/virtual-models/${row.entity_id}` } : {}"
                    class="entity-main"
                    :class="{ link: dimension === 'virtual_model' }"
                    :title="row.entity_name"
                  >
                    {{ row.entity_name || t('usage.unknownEntity') }}
                  </component>
                  <div v-if="dimensionMeta.parentLabel" class="cell-sub">{{ row.parent_name || '—' }}</div>
                  <div v-else class="cell-sub">{{ t('usage.idLabel', { id: row.entity_id }) }}</div>
                </td>
                <td class="col-num">
                  <span class="strong num">{{ formatNumber(row.requests) }}</span>
                </td>
                <td class="col-num">
                  <span class="num rate" :class="rateClass(row)">{{ row.requests ? formatPercent(row.success_rate, 1) : '—' }}</span>
                  <div v-if="row.errors > 0" class="cell-sub num">{{ t('dashboard.failCount', { n: formatNumber(row.errors) }) }}</div>
                  <div v-else-if="row.requests > 0" class="cell-sub">{{ t('usage.noFailures') }}</div>
                </td>
                <td class="col-num num">{{ formatNumber(row.prompt_tokens) }}</td>
                <td class="col-num num">{{ formatNumber(row.completion_tokens) }}</td>
                <td class="col-num">
                  <div class="share-cell">
                    <div class="share-text">
                      <span class="strong num">{{ formatNumber(row.total_tokens) }}</span>
                      <span class="cell-sub num share-pct">{{ shareOf(row.total_tokens) }}</span>
                    </div>
                    <div class="share-bar" aria-hidden="true"><i :style="{ width: Math.max(2, (row.total_tokens / Math.max(1, totals.total_tokens)) * 100) + '%' }" /></div>
                  </div>
                </td>
                <td class="col-num num">{{ row.requests ? formatLatency(row.avg_latency_ms) : '—' }}</td>
              </tr>
            </tbody>
            <tfoot>
              <tr>
                <td></td>
                <td>
                  <div class="total-label">{{ t('common.total') }}</div>
                  <div class="cell-sub">{{ t('usage.itemCount', { n: items.length, label: dimensionMeta.label }) }}</div>
                </td>
                <td class="col-num strong num">{{ formatNumber(totals.requests) }}</td>
                <td class="col-num">
                  <span class="num rate" :class="rateClass(totals)">{{ totals.requests ? formatPercent(totals.success_rate, 1) : '—' }}</span>
                  <div v-if="totals.errors > 0" class="cell-sub num">{{ t('dashboard.failCount', { n: formatNumber(totals.errors) }) }}</div>
                </td>
                <td class="col-num num">{{ formatNumber(totals.prompt_tokens) }}</td>
                <td class="col-num num">{{ formatNumber(totals.completion_tokens) }}</td>
                <td class="col-num strong num">{{ formatNumber(totals.total_tokens) }}</td>
                <td class="col-num">—</td>
              </tr>
            </tfoot>
          </table>
        </div>
        <div class="table-note">
          <Info :size="13" />
          <span>{{ t('usage.note') }}</span>
        </div>
      </template>

      <EmptyState
        v-else-if="q"
        :title="t('usage.emptySearchTitle', { q, label: dimensionMeta.label })"
        :description="t('usage.emptySearchDesc')"
      >
        <template #icon><Search :size="20" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="searchInput = ''">{{ t('common.clearSearch') }}</button>
        </template>
      </EmptyState>

      <EmptyState
        v-else
        :title="t('usage.emptyTitle', { from: data?.from || fromDate, to: data?.to || toDate })"
        :description="t('usage.emptyDesc', { label: dimensionMeta.label })"
      >
        <template #icon><BarChart3 :size="21" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="applyPreset(29)">{{ t('usage.viewLast30') }}</button>
        </template>
      </EmptyState>
    </section>
    <AppModal
      :open="cleanupOpen"
      size="sm"
      :title="t('usage.cleanupTitle')"
      :subtitle="t('usage.cleanupDesc')"
      :busy="cleanupBusy"
      @close="closeCleanup"
    >
      <div class="cleanup-form">
        <label class="field">
          <span class="field-label">{{ t('usage.cleanupScope') }}</span>
          <select v-model="cleanupScope" class="input" :disabled="cleanupBusy">
            <option value="all">{{ t('usage.cleanupScopeAll') }}</option>
            <option v-for="d in dimensions" :key="d.value" :value="d.value">{{ d.label }}</option>
          </select>
        </label>
        <label v-if="cleanupScope !== 'all'" class="field">
          <span class="field-label">{{ t('usage.cleanupEntity') }}</span>
          <select v-model.number="cleanupEntityId" class="input" :disabled="cleanupBusy || cleanupEntitiesLoading">
            <option :value="0">{{ cleanupEntitiesLoading ? t('common.loading') : t('usage.cleanupEntityPlaceholder') }}</option>
            <option v-for="e in cleanupEntities" :key="e.entity_id" :value="e.entity_id">
              {{ e.entity_name || t('usage.unknownEntity') }}{{ e.parent_name ? ` · ${e.parent_name}` : '' }} (ID {{ e.entity_id }})
            </option>
          </select>
          <span v-if="!cleanupEntitiesLoading && cleanupEntities.length === 0" class="field-hint">{{ t('usage.cleanupNoEntities') }}</span>
        </label>
        <label class="field">
          <span class="field-label">{{ t('usage.cleanupBefore') }}</span>
          <input
            v-model="cleanupBefore"
            class="input num"
            type="text"
            inputmode="numeric"
            placeholder="YYYY-MM-DD"
            maxlength="10"
            :disabled="cleanupBusy"
          />
          <span class="field-hint">{{ t('usage.cleanupBeforeHint') }}</span>
        </label>
        <div class="cleanup-preview" :class="{ danger: cleanupMatched > 0 && cleanupPreviewReady }" role="status">
          <AlertCircle :size="14" />
          <span v-if="cleanupPreviewError">{{ cleanupPreviewError }}</span>
          <span v-else-if="cleanupPreviewLoading">{{ t('usage.cleanupChecking') }}</span>
          <span v-else-if="cleanupPreviewReady && cleanupMatched > 0">{{ t('usage.cleanupMatched', { n: formatNumber(cleanupMatched) }) }}</span>
          <span v-else-if="cleanupPreviewReady">{{ t('usage.cleanupNoMatch') }}</span>
          <span v-else>{{ t('usage.cleanupPreviewHint') }}</span>
        </div>
      </div>
      <template #footer>
        <button class="btn btn-secondary" type="button" :disabled="cleanupBusy" @click="closeCleanup">{{ t('common.cancel') }}</button>
        <button class="btn btn-danger" type="button" :disabled="!canCleanup" @click="submitCleanup">
          {{ t('usage.cleanupSubmit') }}
        </button>
      </template>
    </AppModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  AlertCircle,
  BarChart3,
  Boxes,
  CalendarRange,
  Cpu,
  Info,
  RefreshCw,
  Search,
  Server,
  ShieldCheck,
  Trash2,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import AppModal from '@/components/AppModal.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import { confirmDialog } from '@/composables/confirm'
import { useToast } from '@/composables/toast'
import { t } from '@/i18n'
import type { BreakdownRow, StatsUsageResponse, UsageDimension, UsageEntity } from '@/api/types'
import {
  daysAgo,
  formatLatency,
  formatNumber,
  formatPercent,
  localDateString,
} from '@/utils/format'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const dimensionDefs: Array<{ value: UsageDimension; labelKey: string; parentKey: string; icon: unknown }> = [
  { value: 'virtual_account', labelKey: 'route.virtualAccounts', parentKey: '', icon: ShieldCheck },
  { value: 'virtual_model', labelKey: 'route.virtualModels', parentKey: 'usage.parentVirtualAccount', icon: Boxes },
  { value: 'real_account', labelKey: 'route.realAccounts', parentKey: '', icon: Server },
  { value: 'real_model', labelKey: 'route.realModels', parentKey: 'usage.parentRealAccount', icon: Cpu },
]
const dimensions = computed(() =>
  dimensionDefs.map((d) => ({
    value: d.value,
    label: t(d.labelKey),
    parentLabel: d.parentKey ? t(d.parentKey) : '',
    icon: d.icon,
  })),
)
const validDims = dimensionDefs.map((d) => d.value)

function initialDimension(): UsageDimension {
  const q = route.query.dimension
  if (typeof q === 'string' && (validDims as string[]).includes(q)) return q as UsageDimension
  return 'virtual_model'
}

const dimension = ref<UsageDimension>(initialDimension())
const dimensionMeta = computed(() => dimensions.value.find((d) => d.value === dimension.value) || dimensions.value[1])

const presets = computed(() => [
  { label: t('usage.today'), days: 0 },
  { label: t('usage.last7'), days: 6 },
  { label: t('usage.last30'), days: 29 },
  { label: t('usage.last90'), days: 89 },
])
const fromDate = ref(localDateString(daysAgo(29)))
const toDate = ref(localDateString(new Date()))
const activePreset = ref<number | null>(29)

const searchInput = ref('')
const q = ref('')
let searchTimer: number | undefined
watch(searchInput, (v) => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    const next = v.trim()
    if (next !== q.value) {
      q.value = next
      load()
    }
  }, 280)
})
onBeforeUnmount(() => {
  window.clearTimeout(searchTimer)
  window.clearTimeout(previewTimer)
})

const loading = ref(false)
const error = ref('')
const rangeError = ref('')
const data = ref<StatsUsageResponse | null>(null)
const items = ref<BreakdownRow[]>([])
const totals = ref<BreakdownRow>({
  entity_id: 0, entity_name: '', parent_name: '', requests: 0, successes: 0, errors: 0,
  success_rate: 0, prompt_tokens: 0, completion_tokens: 0, total_tokens: 0, avg_latency_ms: 0,
})

function isValidISODate(s: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(s)) return false
  const d = new Date(`${s}T00:00:00`)
  return !Number.isNaN(d.getTime()) && localDateString(d) === s
}

let seq = 0
async function load() {
  rangeError.value = ''
  if (!fromDate.value || !toDate.value) {
    rangeError.value = t('usage.selectDates')
    return
  }
  if (!isValidISODate(fromDate.value) || !isValidISODate(toDate.value)) {
    rangeError.value = t('usage.dateFormat')
    return
  }
  if (fromDate.value > toDate.value) {
    rangeError.value = t('usage.dateOrder')
    return
  }
  const my = ++seq
  loading.value = true
  error.value = ''
  try {
    const res = await api.statsUsage({
      dimension: dimension.value,
      from: fromDate.value,
      to: toDate.value,
      q: q.value || undefined,
    })
    if (my !== seq) return
    data.value = res
    items.value = res.items
    totals.value = res.totals
  } catch (e) {
    if (my !== seq) return
    error.value = e instanceof ApiError ? e.message : t('usage.loadFailed')
  } finally {
    if (my === seq) loading.value = false
  }
}

onMounted(load)

function setDimension(d: UsageDimension) {
  if (dimension.value === d) return
  dimension.value = d
  router.replace({ query: { ...route.query, dimension: d } }).catch(() => {})
  data.value = null
  items.value = []
  load()
}

watch(
  () => route.query.dimension,
  (v) => {
    if (typeof v === 'string' && (validDims as string[]).includes(v) && v !== dimension.value) {
      dimension.value = v as UsageDimension
      data.value = null
      items.value = []
      load()
    }
  },
)

function applyPreset(days: number) {
  activePreset.value = days
  fromDate.value = localDateString(daysAgo(days))
  toDate.value = localDateString(new Date())
}

watch([fromDate, toDate], () => {
  const today = localDateString(new Date())
  const matched = presets.value.find((p) => p.days >= 0 && localDateString(daysAgo(p.days)) === fromDate.value && today === toDate.value)
  activePreset.value = matched ? matched.days : null
  load()
})

// --- cleanup ---------------------------------------------------------------
const cleanupOpen = ref(false)
const cleanupBusy = ref(false)
const cleanupScope = ref<'all' | UsageDimension>('all')
const cleanupEntityId = ref(0)
const cleanupBefore = ref(localDateString(daysAgo(30)))
const cleanupEntities = ref<UsageEntity[]>([])
const cleanupEntitiesLoading = ref(false)
const cleanupPreviewLoading = ref(false)
const cleanupPreviewReady = ref(false)
const cleanupPreviewError = ref('')
const cleanupMatched = ref(0)
let cleanupSeq = 0
let entitySeq = 0
let previewTimer: number | undefined

const cleanupScopeLabel = computed(() => {
  if (cleanupScope.value === 'all') return t('usage.cleanupScopeAll')
  const base = dimensions.value.find((d) => d.value === cleanupScope.value)?.label || cleanupScope.value
  if (cleanupEntityId.value) {
    const e = cleanupEntities.value.find((x) => x.entity_id === cleanupEntityId.value)
    if (e) return `${base}: ${e.entity_name || t('usage.unknownEntity')} (ID ${e.entity_id})`
  }
  return base
})

const canCleanup = computed(
  () =>
    !cleanupBusy.value &&
    !cleanupPreviewLoading.value &&
    cleanupPreviewReady.value &&
    !cleanupPreviewError.value &&
    cleanupMatched.value > 0 &&
    (cleanupScope.value === 'all' || cleanupEntityId.value > 0),
)

function openCleanup() {
  cleanupScope.value = 'all'
  cleanupEntityId.value = 0
  cleanupBefore.value = localDateString(daysAgo(30))
  cleanupEntities.value = []
  cleanupOpen.value = true
  scheduleCleanupPreview()
}

function closeCleanup() {
  if (cleanupBusy.value) return
  window.clearTimeout(previewTimer)
  cleanupSeq++
  cleanupOpen.value = false
}

async function loadCleanupEntities(scope: UsageDimension) {
  cleanupEntities.value = []
  cleanupEntityId.value = 0
  cleanupEntitiesLoading.value = true
  const my = ++entitySeq
  try {
    const res = await api.statsUsageEntities(scope)
    if (my !== entitySeq) return
    cleanupEntities.value = res.items
    if (res.items.length === 1) cleanupEntityId.value = res.items[0].entity_id
  } catch (e) {
    if (my !== entitySeq) return
    toast.error(e instanceof ApiError ? e.message : t('usage.loadFailed'))
  } finally {
    if (my === entitySeq) cleanupEntitiesLoading.value = false
  }
}

function scheduleCleanupPreview() {
  window.clearTimeout(previewTimer)
  cleanupPreviewReady.value = false
  cleanupPreviewError.value = ''
  cleanupMatched.value = 0
  cleanupSeq++
  if (!cleanupOpen.value) return
  if (cleanupScope.value !== 'all' && !cleanupEntityId.value) return
  previewTimer = window.setTimeout(runCleanupPreview, 280)
}

async function runCleanupPreview() {
  if (!isValidISODate(cleanupBefore.value)) {
    cleanupPreviewError.value = t('usage.dateFormat')
    return
  }
  if (cleanupBefore.value > localDateString(new Date())) {
    cleanupPreviewError.value = t('usage.cleanupBeforeFuture')
    return
  }
  const my = ++cleanupSeq
  cleanupPreviewLoading.value = true
  cleanupPreviewError.value = ''
  try {
    const res = await api.cleanupStats({
      before: cleanupBefore.value,
      dimension: cleanupScope.value === 'all' ? '' : cleanupScope.value,
      entity_id: cleanupScope.value === 'all' ? 0 : cleanupEntityId.value,
      dry_run: true,
    })
    if (my !== cleanupSeq) return
    cleanupMatched.value = res.matched ?? 0
    cleanupPreviewReady.value = true
  } catch (e) {
    if (my !== cleanupSeq) return
    cleanupPreviewError.value = e instanceof ApiError ? e.message : t('usage.cleanupFailed')
  } finally {
    if (my === cleanupSeq) cleanupPreviewLoading.value = false
  }
}

watch(cleanupScope, (scope) => {
  if (!cleanupOpen.value) return
  if (scope === 'all') {
    cleanupEntities.value = []
    cleanupEntityId.value = 0
    scheduleCleanupPreview()
  } else {
    loadCleanupEntities(scope)
  }
})
watch(cleanupEntityId, () => {
  if (cleanupOpen.value) scheduleCleanupPreview()
})
watch(cleanupBefore, () => {
  if (cleanupOpen.value) scheduleCleanupPreview()
})

async function submitCleanup() {
  if (!canCleanup.value) return
  const ok = await confirmDialog({
    title: t('usage.cleanupConfirmTitle'),
    message: t('usage.cleanupConfirmMsg', {
      n: formatNumber(cleanupMatched.value),
      scope: cleanupScopeLabel.value,
      before: cleanupBefore.value,
    }),
    confirmText: t('usage.cleanupConfirmBtn'),
    danger: true,
  })
  if (!ok) return
  cleanupBusy.value = true
  try {
    const res = await api.cleanupStats({
      before: cleanupBefore.value,
      dimension: cleanupScope.value === 'all' ? '' : cleanupScope.value,
      entity_id: cleanupScope.value === 'all' ? 0 : cleanupEntityId.value,
      dry_run: false,
    })
    window.clearTimeout(previewTimer)
    cleanupPreviewReady.value = false
    cleanupMatched.value = 0
    cleanupBusy.value = false
    cleanupOpen.value = false
    toast.success(t('usage.cleanupSuccess', { n: formatNumber(res.deleted ?? 0) }))
    await load()
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('usage.cleanupFailed'))
  } finally {
    cleanupBusy.value = false
  }
}

function shareOf(tokens: number): string {
  const total = totals.value.total_tokens
  if (!total) return '0%'
  return `${((tokens / total) * 100).toFixed(1)}%`
}

function rateClass(row: BreakdownRow) {
  if (!row.requests) return ''
  if (row.success_rate >= 0.98) return 'good'
  if (row.success_rate >= 0.9) return 'warn'
  return 'bad'
}
</script>

<style scoped>
.spin {
  animation: rotate 0.9s linear infinite;
}
@keyframes rotate {
  to {
    transform: rotate(360deg);
  }
}

.dim-tabs {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px;
  background: var(--surface-strong);
  border-radius: 12px;
  align-self: flex-start;
  max-width: 100%;
  overflow-x: auto;
}

.dim-tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 36px;
  padding: 0 14px;
  border: none;
  background: transparent;
  border-radius: 9px;
  font-size: 13px;
  font-weight: 600;
  color: var(--ink-2);
  white-space: nowrap;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.dim-tab:hover:not(.active) {
  color: var(--ink);
}

.dim-tab.active {
  background: var(--surface);
  color: var(--ink);
  box-shadow: var(--shadow-xs);
}

.dim-tab.active svg {
  color: oklch(0.4 0.11 140);
}

.filter-head {
  display: flex;
  flex-direction: column;
  gap: 10px;
  align-items: stretch;
}

.filters {
  display: flex;
  align-items: center;
  gap: 8px 10px;
  flex-wrap: wrap;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 200px;
  max-width: 300px;
}
.search-box > svg {
  position: absolute;
  left: 11px;
  color: var(--muted);
  pointer-events: none;
}
.search-box .input {
  padding-left: 34px;
  background: var(--surface-muted);
  border-color: var(--border);
}
.search-box .input:focus {
  background: var(--surface);
}

.date-range {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}
.date-range .input {
  width: 132px;
  height: 32px;
  font-size: 12px;
  padding: 0 8px;
  background: var(--surface-muted);
  border-color: var(--border);
}

.range-text {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--muted);
}
.range-text svg {
  flex: none;
}
.range-text strong {
  color: var(--ink-2);
  font-weight: 600;
}

.inline-error {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 20px;
  font-size: 12.5px;
  color: var(--red-ink);
  background: var(--red-soft);
  border-top: 1px solid oklch(0.9 0.04 25);
  border-bottom: 1px solid oklch(0.9 0.04 25);
}

.loading-rows {
  padding: 6px 16px 12px;
}
.loading-row {
  display: flex;
  align-items: center;
  gap: 26px;
  padding: 16px 0;
  border-bottom: 1px solid var(--border);
}
.loading-row:last-child {
  border-bottom: none;
}

.usage-table {
  transition: opacity 0.15s ease;
}
.usage-table.refreshing {
  opacity: 0.62;
}
.usage-table td,
.usage-table th {
  padding-left: 14px;
  padding-right: 14px;
}
.usage-table th:first-child,
.usage-table td:first-child {
  padding-left: 20px;
}
.usage-table th:last-child,
.usage-table td:last-child {
  padding-right: 20px;
}
.col-rank {
  width: 44px;
}
.entity-main {
  display: inline-block;
  font-size: 13.5px;
  font-weight: 650;
  color: var(--ink);
  line-height: 1.4;
  max-width: 340px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}
.entity-main.link:hover {
  color: var(--green-ink);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.strong {
  font-weight: 650;
}
.rate {
  font-weight: 650;
}
.rate.good {
  color: var(--green-ink);
}
.rate.warn {
  color: var(--amber-ink);
}
.rate.bad {
  color: var(--red-ink);
}

.share-cell {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
  min-width: 116px;
}
.share-text {
  display: flex;
  align-items: baseline;
  gap: 7px;
}
.share-pct {
  margin-top: 0;
  font-weight: 500;
}
.share-bar {
  width: 100%;
  height: 4px;
  border-radius: 999px;
  background: var(--surface-strong);
  overflow: hidden;
}
.share-bar i {
  display: block;
  height: 100%;
  background: #257de0;
  border-radius: 999px;
}

.data-table tfoot td {
  padding-top: 13px;
  padding-bottom: 13px;
  background: var(--surface-muted);
  border-top: 1px solid var(--border-strong);
  border-bottom: none;
  vertical-align: top;
}
.total-label {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--ink);
}

.table-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 12px 20px 14px;
  border-top: 1px solid var(--border);
  font-size: 12px;
  line-height: 1.65;
  color: var(--muted);
}
.table-note svg {
  flex: none;
  margin-top: 2px;
}

.cleanup-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}
.field-label {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--ink);
}
.field-hint {
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--muted);
}
.cleanup-preview {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-muted);
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--ink-2);
}
.cleanup-preview svg {
  flex: none;
  margin-top: 2px;
}
.cleanup-preview.danger {
  border-color: oklch(0.9 0.04 25);
  background: var(--red-soft);
  color: var(--red-ink);
  font-weight: 600;
}

@media (max-width: 720px) {
  .date-range .input {
    width: 124px;
  }
  .dim-tabs {
    width: 100%;
  }
  .dim-tab {
    flex: 1;
    justify-content: center;
    padding: 0 10px;
  }
}
</style>
