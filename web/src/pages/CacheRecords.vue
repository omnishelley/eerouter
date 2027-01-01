<template>
  <div class="page">
    <PageHeader
      :title="t('route.cache')"
      :description="t('cache.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :disabled="flushing" :title="t('cache.flushTitle')" @click="flushNow">
          <span v-if="flushing" class="spinner" />
          <ArrowDownToLine v-else :size="15" />
          {{ t('cache.flushNow') }}
        </button>
        <button class="btn btn-primary" type="button" @click="openSettings">
          <SlidersHorizontal :size="15" />
          {{ t('cache.settingsBtn') }}
        </button>
      </template>
    </PageHeader>

    <!-- summary strip -->
    <section class="card cache-summary" :aria-label="t('cache.summaryAria')">
      <div class="sum-item">
        <div class="sum-label">{{ t('cache.statusLabel') }}</div>
        <div class="sum-value-line">
          <span class="badge" :class="settings?.enabled ? 'badge-success' : 'badge-neutral'"><i class="dot" />{{ settings?.enabled ? t('cache.running') : settings ? t('cache.paused') : t('common.loading') }}</span>
        </div>
        <div class="sum-hint">{{ settings?.enabled ? t('cache.statusOnHint') : settings ? t('cache.statusOffHint') : t('cache.loadingSettings') }}</div>
      </div>
      <div class="sum-item">
        <div class="sum-label">{{ t('cache.pendingLabel') }}</div>
        <div class="sum-value num">{{ formatNumber(pendingCount) }} <small>{{ t('common.items') }}</small></div>
        <div class="sum-hint">{{ t('cache.pendingHint', { max: formatNumber(settings?.queue_max_items || 10000), ttl: ttlText }) }}</div>
      </div>
      <div class="sum-item">
        <div class="sum-label">{{ t('cache.filteredLabel') }}</div>
        <div class="sum-value num">{{ formatNumber(total) }} <small>{{ t('common.items') }}</small></div>
        <div class="sum-hint">{{ t('cache.sourceLabel', { summary: sourceSummary }) }}</div>
      </div>
      <div class="sum-item">
        <div class="sum-label">{{ t('cache.policyLabel') }}</div>
        <div class="sum-policy">
          <span><Clock :size="13" />{{ t('cache.flushEvery', { sec: settings?.flush_interval_seconds ?? '—' }) }}</span>
          <span><Database :size="13" />MySQL {{ retentionText }}</span>
        </div>
        <div class="sum-hint">{{ t('cache.bodyLimitHint', { size: formatBytes(settings?.max_body_bytes || 262144) }) }}</div>
      </div>
    </section>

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
            <input v-model="searchInput" class="input" type="search" :placeholder="t('cache.searchPlaceholder')" :aria-label="t('cache.searchAria')" />
          </div>
          <select v-model="protocol" class="select filter-select" :aria-label="t('cache.protocolFilterAria')">
            <option value="">{{ t('cache.allProtocols') }}</option>
            <option value="openai">OpenAI</option>
            <option value="anthropic">Anthropic</option>
          </select>
          <select v-model="status" class="select filter-select" :aria-label="t('cache.statusFilterAria')">
            <option value="">{{ t('cache.allResults') }}</option>
            <option value="success">{{ t('cache.onlySuccess') }}</option>
            <option value="error">{{ t('cache.onlyError') }}</option>
          </select>
          <div class="segmented" role="group" :aria-label="t('cache.sourceFilterAria')">
            <button type="button" :class="{ active: source === 'all' }" @click="source = 'all'">{{ t('cache.sourceAll') }}</button>
            <button type="button" :class="{ active: source === 'redis' }" @click="source = 'redis'">Redis</button>
            <button type="button" :class="{ active: source === 'mysql' }" @click="source = 'mysql'">MySQL</button>
          </div>
        </div>
        <div class="filter-second">
          <label class="date-field">
            <span>{{ t('usage.from') }}</span>
            <input v-model="fromDate" class="input input-sm num" type="text" inputmode="numeric" placeholder="YYYY-MM-DD" maxlength="10" :aria-label="t('usage.startDate')" />
          </label>
          <label class="date-field">
            <span>{{ t('usage.to') }}</span>
            <input v-model="toDate" class="input input-sm num" type="text" inputmode="numeric" placeholder="YYYY-MM-DD" maxlength="10" :aria-label="t('usage.endDate')" />
          </label>
          <button v-if="filtersActive" class="btn btn-ghost btn-sm" type="button" @click="clearFilters"><X :size="14" /> {{ t('common.clearFilters') }}</button>
          <button class="btn btn-secondary btn-sm" type="button" :disabled="loading" :title="t('common.refreshList')" @click="load()">
            <RefreshCw :size="14" :class="{ spin: loading }" /> {{ t('common.refresh') }}
          </button>
        </div>
      </div>

      <div v-if="loading && items.length === 0" class="table-wrap">
        <div class="loading-rows">
          <div v-for="i in 5" :key="i" class="loading-row">
            <div class="skeleton" style="width: 130px; height: 14px" />
            <div class="skeleton" style="width: 150px; height: 14px" />
            <div class="skeleton" style="width: 130px; height: 14px" />
            <div class="skeleton" style="width: 60px; height: 22px" />
            <div class="skeleton" style="width: 80px; height: 14px" />
            <div class="skeleton" style="width: 100px; height: 22px" />
          </div>
        </div>
      </div>

      <div v-else-if="items.length > 0" class="table-wrap">
        <table class="data-table cache-table">
          <thead>
            <tr>
              <th>{{ t('common.time') }}</th>
              <th>{{ t('common.virtualModel') }}</th>
              <th>{{ t('common.realModel') }}</th>
              <th>{{ t('common.protocol') }}</th>
              <th>{{ t('common.result') }}</th>
              <th class="col-num">{{ t('common.tokens') }}</th>
              <th class="col-num">{{ t('common.latency') }}</th>
              <th>{{ t('cache.sourceCol') }}</th>
              <th class="col-right">{{ t('common.details') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in items" :key="r.id" class="clickable" @click="openDetail(r)">
              <td class="nowrap">
                <div class="num">{{ formatDateTime(r.created_at) }}</div>
                <div class="cell-sub">{{ formatRelative(r.created_at) }}</div>
              </td>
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
                <span v-if="r.stream" class="stream-tag">{{ t('cache.stream') }}</span>
              </td>
              <td>
                <span class="badge" :class="r.success ? 'badge-success' : 'badge-danger'" :title="r.error_message"><i class="dot" />{{ r.success ? t('common.success') : t('common.failedStatus', { status: r.status_code || '' }) }}</span>
              </td>
              <td class="col-num">
                <span class="strong num">{{ formatNumber(r.total_tokens) }}</span>
                <div class="cell-sub num">{{ t('dashboard.inOutShort', { i: formatNumber(r.prompt_tokens), o: formatNumber(r.completion_tokens) }) }}</div>
              </td>
              <td class="col-num num">{{ formatLatency(r.latency_ms) }}</td>
              <td>
                <span class="badge" :class="r.source === 'redis' ? 'badge-info' : 'badge-neutral'">
                  <i class="dot" />{{ r.source === 'redis' ? t('cache.sourceRedisPending') : 'MySQL' }}
                </span>
              </td>
              <td class="col-right">
                <button class="btn btn-ghost btn-icon btn-sm" type="button" :aria-label="t('cache.viewRecordAria', { id: r.request_id })" :title="t('cache.viewDetailTitle')" @click.stop="openDetail(r)">
                  <ArrowUpRight :size="16" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <EmptyState v-else-if="filtersActive" :title="t('cache.emptyFilterTitle')" :description="t('cache.emptyFilterDesc')">
        <template #icon><Search :size="20" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="clearFilters">{{ t('common.clearFilters') }}</button>
        </template>
      </EmptyState>

      <EmptyState
        v-else
        :title="t('cache.emptyTitle')"
        :description="t('cache.emptyDesc')"
      >
        <template #icon><DatabaseZap :size="21" /></template>
        <template #actions>
          <button class="btn btn-primary" type="button" @click="openSettings"><SlidersHorizontal :size="15" />{{ t('cache.viewSettings') }}</button>
        </template>
      </EmptyState>

      <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => (page = p)" />
    </section>

    <!-- detail drawer -->
    <AppModal
      :open="detailOpen"
      variant="drawer"
      size="xl"
      :title="t('cache.detailTitle')"
      :subtitle="detail ? t('cache.detailSubtitle', { id: detail.request_id, source: detail.source === 'redis' ? t('cache.sourceRedisQueue') : 'MySQL', time: formatDateTime(detail.created_at) }) : ''"
      @close="detailOpen = false"
    >
      <div v-if="detailLoading" class="detail-skeleton">
        <div class="skeleton" style="height: 110px; border-radius: 12px" />
        <div class="skeleton" style="height: 220px; border-radius: 12px" />
        <div class="skeleton" style="height: 220px; border-radius: 12px" />
      </div>
      <div v-else-if="detailError" class="banner banner-danger" role="alert">
        <AlertCircle :size="16" />
        <span class="grow">{{ detailError }}</span>
        <button class="btn btn-secondary btn-sm" type="button" @click="reloadDetail">{{ t('common.retry') }}</button>
      </div>
      <template v-else-if="detail">
        <div v-if="!detail.success && detail.error_message" class="banner banner-danger detail-error" role="alert">
          <AlertCircle :size="16" />
          <span>{{ detail.error_message }}</span>
        </div>

        <dl class="detail-meta">
          <div><dt>{{ t('cache.metaVirtual') }}</dt><dd>{{ detail.virtual_account_name }} <span class="meta-sep">/</span> <span class="mono">{{ detail.virtual_model_name }}</span></dd></div>
          <div><dt>{{ t('cache.metaReal') }}</dt><dd>{{ detail.real_model_id ? `${detail.real_account_name}` : '—' }} <span v-if="detail.real_model_id" class="meta-sep">/</span> <span v-if="detail.real_model_id" class="mono">{{ detail.real_model_name }}</span></dd></div>
          <div><dt>{{ t('cache.metaProtocol') }}</dt><dd><span class="badge" :class="detail.protocol === 'anthropic' ? 'badge-warning' : 'badge-info'">{{ protocolLabel(detail.protocol) }}</span> <span class="meta-sep">/</span> {{ detail.stream ? t('cache.streaming') : t('cache.nonStreaming') }}</dd></div>
          <div><dt>{{ t('cache.metaResult') }}</dt><dd><span class="badge" :class="detail.success ? 'badge-success' : 'badge-danger'"><i class="dot" />{{ detail.success ? t('common.success') : t('common.failure') }}</span> <span class="mono">{{ detail.status_code || '—' }}</span></dd></div>
          <div><dt>{{ t('cache.metaTokens') }}</dt><dd class="num">{{ formatNumber(detail.prompt_tokens) }} / {{ formatNumber(detail.completion_tokens) }} / <strong>{{ formatNumber(detail.total_tokens) }}</strong></dd></div>
          <div><dt>{{ t('cache.metaLatency') }}</dt><dd class="num">{{ formatLatency(detail.latency_ms) }} <span class="meta-sep">/</span> {{ t('cache.attemptsCount', { n: detail.attempt_count }) }}</dd></div>
          <div class="span-2"><dt>{{ t('cache.metaRequestId') }}</dt><dd class="mono meta-id">{{ detail.request_id }} <CopyButton :value="detail.request_id" :title="t('cache.copyRequestId')" small /></dd></div>
        </dl>

        <div class="detail-viewers">
          <CodeViewer
            :label="t('cache.requestViewerLabel')"
            :content="detail.request_body"
            lang="json"
            :empty-text="t('cache.requestEmpty')"
          />
          <div v-if="detail.request_truncated" class="trunc-note"><Info :size="13" />{{ t('cache.requestTruncated', { size: formatBytes(settings?.max_body_bytes || 262144) }) }}</div>

          <CodeViewer
            :label="detail.stream ? t('cache.responseViewerStream') : t('cache.responseViewerJson')"
            :content="detail.response_body"
            :lang="detail.stream ? 'raw' : 'json'"
            :empty-text="t('cache.responseEmpty')"
          />
          <div v-if="detail.response_truncated" class="trunc-note"><Info :size="13" />{{ t('cache.responseTruncated', { size: formatBytes(settings?.max_body_bytes || 262144) }) }}</div>
        </div>
      </template>
    </AppModal>

    <!-- capture settings drawer -->
    <AppModal
      :open="settingsOpen"
      variant="drawer"
      size="lg"
      :title="t('cache.settingsTitle')"
      :subtitle="t('cache.settingsSubtitle')"
      :busy="settingsSaving"
      @close="closeSettings"
    >
      <form id="capture-form" class="stack settings-form" novalidate @submit.prevent="saveSettings">
        <div v-if="settingsError" class="banner banner-danger" role="alert">
          <AlertCircle :size="16" />
          <span>{{ settingsError }}</span>
        </div>

        <div class="settings-note">
          <Info :size="15" />
          <span>{{ t('cache.flowNote') }}</span>
        </div>

        <!-- master & content -->
        <div class="s-section">
          <div class="s-title">{{ t('cache.sectionMaster') }}</div>
          <div class="switch-row">
            <div>
              <div class="switch-title">{{ t('cache.enableCapture') }}</div>
              <div class="field-hint">{{ t('cache.enableCaptureHint') }}</div>
            </div>
            <ToggleSwitch v-model="sform.enabled" :label="t('cache.enableCapture')" />
          </div>
          <div class="check-row">
            <label class="checkbox"><input v-model="sform.capture_request" type="checkbox" :disabled="!sform.enabled" /><span>{{ t('cache.captureRequest') }}<small>{{ t('cache.captureRequestSub') }}</small></span></label>
            <label class="checkbox"><input v-model="sform.capture_response" type="checkbox" :disabled="!sform.enabled" /><span>{{ t('cache.captureResponse') }}<small>{{ t('cache.captureResponseSub') }}</small></span></label>
          </div>
          <span v-if="sform.enabled && !sform.capture_request && !sform.capture_response" class="field-error">{{ t('cache.needOneCapture') }}</span>
        </div>

        <!-- filters -->
        <div class="s-section">
          <div class="s-title">{{ t('cache.sectionFilter') }} <span class="s-sub">{{ t('cache.sectionFilterSub') }}</span></div>

          <div class="switch-row compact">
            <div>
              <div class="switch-title">{{ t('cache.onlySuccessTitle') }}</div>
              <div class="field-hint">{{ t('cache.onlySuccessHint') }}</div>
            </div>
            <ToggleSwitch v-model="sform.only_successful" :label="t('cache.onlySuccessTitle')" />
          </div>

          <div class="field">
            <span class="label">{{ t('cache.limitAccounts') }} <span class="optional">{{ t('cache.noSelectionAllAccounts') }}</span></span>
            <div v-if="optAccounts.length" class="opt-box">
              <label v-for="a in optAccounts" :key="a.id" class="checkbox opt-check">
                <input type="checkbox" :checked="selectedAccounts.has(a.id)" @change="toggleSet(selectedAccounts, a.id)" />
                <span>{{ a.name }}</span>
              </label>
            </div>
            <div v-else class="opt-empty">{{ t('cache.noAccounts') }}</div>
          </div>

          <div class="field">
            <span class="label">{{ t('cache.limitModels') }} <span class="optional">{{ t('cache.noSelectionAllModels') }}</span></span>
            <div v-if="optModels.length" class="opt-box">
              <label v-for="m in optModels" :key="m.id" class="checkbox opt-check">
                <input type="checkbox" :checked="selectedModels.has(m.id)" @change="toggleSet(selectedModels, m.id)" />
                <span><span class="mono">{{ m.model_id }}</span><small>{{ m.virtual_account_name }}</small></span>
              </label>
            </div>
            <div v-else class="opt-empty">{{ t('cache.noModels') }}</div>
          </div>

          <div class="form-grid">
            <div class="field span-2">
              <label class="label" for="s-keyword">{{ t('cache.keyword') }} <span class="optional">{{ t('common.optional') }}</span></label>
              <input id="s-keyword" v-model="sform.keyword" class="input" type="text" maxlength="200" :placeholder="t('cache.keywordPlaceholder')" />
              <span class="field-hint">{{ t('cache.keywordHint') }}</span>
            </div>
            <div class="field">
              <label class="label" for="s-min-tok">{{ t('cache.minTokens') }}</label>
              <input id="s-min-tok" v-model="sform.min_total_tokens" class="input num" type="number" min="0" step="1" inputmode="numeric" />
              <span class="field-hint">{{ t('cache.zeroNoLimit') }}</span>
            </div>
            <div class="field">
              <label class="label" for="s-max-tok">{{ t('cache.maxTokens') }}</label>
              <input id="s-max-tok" v-model="sform.max_total_tokens" class="input num" type="number" min="0" step="1" inputmode="numeric" />
              <span class="field-hint">{{ t('cache.zeroNoMax') }}</span>
            </div>
          </div>
        </div>

        <!-- storage lifecycle -->
        <div class="s-section">
          <div class="s-title">{{ t('cache.sectionStorage') }}</div>
          <div class="form-grid">
            <div class="field">
              <label class="label" for="s-ttl">{{ t('cache.ttlLabel') }}</label>
              <input id="s-ttl" v-model="sform.ttl_seconds" class="input num" type="number" min="60" max="2592000" step="60" inputmode="numeric" />
              <div class="preset-row">
                <button v-for="p in ttlPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(sform.ttl_seconds) === p.value }" @click="sform.ttl_seconds = String(p.value)">{{ p.label }}</button>
              </div>
              <span class="field-hint">{{ t('cache.ttlHint') }}</span>
            </div>
            <div class="field">
              <label class="label" for="s-retention">{{ t('cache.retentionLabel') }}</label>
              <input id="s-retention" v-model="sform.retention_days" class="input num" type="number" min="0" max="3650" step="1" inputmode="numeric" />
              <div class="preset-row">
                <button v-for="p in retentionPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(sform.retention_days) === p.value }" @click="sform.retention_days = String(p.value)">{{ p.label }}</button>
              </div>
              <span class="field-hint">{{ t('cache.retentionHint') }}</span>
            </div>
            <div class="field">
              <label class="label" for="s-interval">{{ t('cache.intervalLabel') }}</label>
              <input id="s-interval" v-model="sform.flush_interval_seconds" class="input num" type="number" min="5" max="3600" step="5" inputmode="numeric" />
              <span class="field-hint">{{ t('cache.intervalHint') }}</span>
            </div>
            <div class="field">
              <label class="label" for="s-batch">{{ t('cache.batchLabel') }}</label>
              <input id="s-batch" v-model="sform.batch_size" class="input num" type="number" min="1" max="1000" step="1" inputmode="numeric" />
              <span class="field-hint">{{ t('cache.batchHint') }}</span>
            </div>
            <div class="field span-2">
              <label class="label" for="s-body">{{ t('cache.bodyLabel') }}</label>
              <input id="s-body" v-model="sform.max_body_bytes" class="input num" type="number" min="1024" max="5242880" step="1024" inputmode="numeric" />
              <div class="preset-row">
                <button v-for="p in bodyPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(sform.max_body_bytes) === p.value }" @click="sform.max_body_bytes = String(p.value)">{{ p.label }}</button>
              </div>
              <span class="field-hint">{{ t('cache.bodyHint') }}</span>
            </div>
          </div>
          <details class="advanced">
            <summary>{{ t('cache.advanced') }}</summary>
            <div class="field" style="margin-top: 10px">
              <label class="label" for="s-queue">{{ t('cache.queueLabel') }}</label>
              <input id="s-queue" v-model="sform.queue_max_items" class="input num" type="number" min="100" max="200000" step="100" inputmode="numeric" />
              <span class="field-hint">{{ t('cache.queueHint') }}</span>
            </div>
          </details>
        </div>
      </form>

      <template #footer>
        <button class="btn btn-secondary" type="button" :disabled="settingsSaving" @click="closeSettings">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" type="submit" form="capture-form" :disabled="settingsSaving || settingsLoading">
          <span v-if="settingsSaving" class="spinner" />
          {{ t('cache.saveSettings') }}
        </button>
      </template>
    </AppModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import {
  AlertCircle,
  ArrowDownToLine,
  ArrowUpRight,
  Clock,
  Database,
  DatabaseZap,
  Info,
  RefreshCw,
  Search,
  SlidersHorizontal,
  X,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import AppModal from '@/components/AppModal.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import CopyButton from '@/components/CopyButton.vue'
import CodeViewer from '@/components/CodeViewer.vue'
import EmptyState from '@/components/EmptyState.vue'
import Pagination from '@/components/Pagination.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { CacheRecord, CacheRecordMeta, CaptureSettings, VirtualAccount, VirtualModel } from '@/api/types'
import { useToast } from '@/composables/toast'
import { t } from '@/i18n'
import {
  formatBytes,
  formatDateTime,
  formatLatency,
  formatNumber,
  formatRelative,
  localDateString,
  protocolLabel,
} from '@/utils/format'

const toast = useToast()

const page = ref(1)
const pageSize = 20
const total = ref(0)
const pendingCount = ref(0)
const items = ref<CacheRecordMeta[]>([])
const loading = ref(false)
const error = ref('')
const flushing = ref(false)

const searchInput = ref('')
const q = ref('')
const protocol = ref('')
const status = ref('')
const source = ref<'all' | 'redis' | 'mysql'>('all')
const fromDate = ref('')
const toDate = ref('')
let searchTimer: number | undefined

watch(searchInput, (v) => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    const next = v.trim()
    if (next !== q.value) q.value = next
  }, 280)
})

const filtersActive = computed(() => !!(q.value || protocol.value || status.value || source.value !== 'all' || fromDate.value || toDate.value))

watch([q, protocol, status, source, fromDate, toDate], () => {
  if (page.value !== 1) page.value = 1
  else load()
})
watch(page, () => load())
onBeforeUnmount(() => window.clearTimeout(searchTimer))

function clearFilters() {
  searchInput.value = ''
  q.value = ''
  protocol.value = ''
  status.value = ''
  source.value = 'all'
  fromDate.value = ''
  toDate.value = ''
}

const settings = ref<CaptureSettings | null>(null)
const settingsLoading = ref(false)

async function loadSettings() {
  settingsLoading.value = true
  try {
    settings.value = await api.getCaptureSettings()
  } catch {
    // summary strip falls back to placeholders; list errors surface in the main banner
  } finally {
    settingsLoading.value = false
  }
}

function isValidISODateInput(s: string): boolean {
  if (!s) return true
  if (!/^\d{4}-\d{2}-\d{2}$/.test(s)) return false
  const d = new Date(`${s}T00:00:00`)
  return !Number.isNaN(d.getTime()) && localDateString(d) === s
}

let seq = 0
async function load() {
  if (!isValidISODateInput(fromDate.value) || !isValidISODateInput(toDate.value)) {
    error.value = t('usage.dateFormat')
    return
  }
  if (fromDate.value && toDate.value && fromDate.value > toDate.value) {
    error.value = t('usage.dateOrder')
    return
  }
  const my = ++seq
  loading.value = true
  error.value = ''
  try {
    const res = await api.listCacheRecords({
      page: page.value,
      page_size: pageSize,
      q: q.value,
      protocol: protocol.value,
      status: status.value,
      source: source.value,
      from: fromDate.value || undefined,
      to: toDate.value || undefined,
    })
    if (my !== seq) return
    items.value = res.items
    total.value = res.total
    pendingCount.value = res.pending_count
    if (res.items.length === 0 && page.value > 1 && res.total > 0) {
      page.value = Math.max(1, Math.ceil(res.total / pageSize))
    }
  } catch (e) {
    if (my !== seq) return
    error.value = e instanceof ApiError ? e.message : t('cache.loadFailed')
  } finally {
    if (my === seq) loading.value = false
  }
}

onMounted(() => {
  loadSettings()
  load()
})

const sourceSummary = computed(() => {
  const p = pendingCount.value
  if (source.value === 'redis') return t('cache.sourceSummaryRedis', { p })
  if (source.value === 'mysql') return t('cache.sourceSummaryMysql')
  return t('cache.sourceSummaryAll', { p })
})

function formatDuration(sec: number | undefined): string {
  if (!sec) return '—'
  if (sec % 86400 === 0) return t('time.days', { n: sec / 86400 })
  if (sec % 3600 === 0) return t('time.hours', { n: sec / 3600 })
  if (sec % 60 === 0) return t('time.minutes', { n: sec / 60 })
  return t('time.seconds', { n: sec })
}
const ttlText = computed(() => formatDuration(settings.value?.ttl_seconds))
const retentionText = computed(() => {
  if (!settings.value) return '—'
  return settings.value.retention_days === 0 ? t('cache.retentionForever') : t('cache.retentionDays', { n: settings.value.retention_days })
})

async function flushNow() {
  if (flushing.value) return
  flushing.value = true
  try {
    const res = await api.flushCache()
    toast.success(res.flushed > 0 ? t('cache.flushedToast', { n: res.flushed }) : t('cache.queueEmptyToast'))
    await load()
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('cache.flushFailed'))
  } finally {
    flushing.value = false
  }
}

// ---------- detail drawer ----------
const detailOpen = ref(false)
const detailLoading = ref(false)
const detailError = ref('')
const detail = ref<CacheRecord | null>(null)
let detailSeq = 0

async function openDetail(r: CacheRecordMeta) {
  detailOpen.value = true
  detail.value = null
  detailError.value = ''
  await fetchDetail(r.id)
}
async function reloadDetail() {
  if (detail.value?.id) await fetchDetail(detail.value.id)
  else if (currentDetailId) await fetchDetail(currentDetailId)
}
let currentDetailId = ''
async function fetchDetail(id: string) {
  currentDetailId = id
  const my = ++detailSeq
  detailLoading.value = true
  detailError.value = ''
  try {
    const res = await api.getCacheRecord(id)
    if (my !== detailSeq) return
    detail.value = res
  } catch (e) {
    if (my !== detailSeq) return
    detailError.value = e instanceof ApiError ? e.message : t('cache.detailLoadFailed')
  } finally {
    if (my === detailSeq) detailLoading.value = false
  }
}

// ---------- settings drawer ----------
const settingsOpen = ref(false)
const settingsSaving = ref(false)
const settingsError = ref('')
const optAccounts = ref<VirtualAccount[]>([])
const optModels = ref<VirtualModel[]>([])
const selectedAccounts = reactive(new Set<number>())
const selectedModels = reactive(new Set<number>())
const sform = reactive({
  enabled: true,
  capture_request: true,
  capture_response: true,
  only_successful: false,
  keyword: '',
  min_total_tokens: '0',
  max_total_tokens: '0',
  ttl_seconds: '86400',
  retention_days: '30',
  flush_interval_seconds: '30',
  batch_size: '200',
  max_body_bytes: '262144',
  queue_max_items: '10000',
})
const ttlPresets = computed(() => [
  { label: t('time.hours', { n: 1 }), value: 3600 },
  { label: t('time.days', { n: 1 }), value: 86400 },
  { label: t('time.days', { n: 7 }), value: 604800 },
  { label: t('time.days', { n: 30 }), value: 2592000 },
])
const retentionPresets = computed(() => [
  { label: t('time.days', { n: 7 }), value: 7 },
  { label: t('time.days', { n: 30 }), value: 30 },
  { label: t('time.days', { n: 90 }), value: 90 },
  { label: t('cache.forever'), value: 0 },
])
const bodyPresets = [
  { label: '64 KB', value: 65536 },
  { label: '256 KB', value: 262144 },
  { label: '1 MB', value: 1048576 },
]

function toggleSet(set: Set<number>, id: number) {
  if (set.has(id)) set.delete(id)
  else set.add(id)
}

async function loadAllVirtualModels(): Promise<VirtualModel[]> {
  const all: VirtualModel[] = []
  for (let p = 1; p <= 20; p++) {
    const res = await api.listVirtualModels({ page: p, page_size: 100 })
    all.push(...res.items)
    if (all.length >= res.total || res.items.length === 0) break
  }
  return all
}

async function openSettings() {
  settingsOpen.value = true
  settingsError.value = ''
  let s: CaptureSettings
  try {
    s = await api.getCaptureSettings()
    settings.value = s
  } catch (e) {
    settingsError.value = e instanceof ApiError ? e.message : t('cache.settingsLoadFailed')
    return
  }
  sform.enabled = s.enabled
  sform.capture_request = s.capture_request
  sform.capture_response = s.capture_response
  sform.only_successful = s.only_successful
  sform.keyword = s.keyword || ''
  sform.min_total_tokens = String(s.min_total_tokens)
  sform.max_total_tokens = String(s.max_total_tokens)
  sform.ttl_seconds = String(s.ttl_seconds)
  sform.retention_days = String(s.retention_days)
  sform.flush_interval_seconds = String(s.flush_interval_seconds)
  sform.batch_size = String(s.batch_size)
  sform.max_body_bytes = String(s.max_body_bytes)
  sform.queue_max_items = String(s.queue_max_items)
  selectedAccounts.clear()
  for (const id of s.virtual_account_ids || []) selectedAccounts.add(id)
  selectedModels.clear()
  for (const id of s.virtual_model_ids || []) selectedModels.add(id)

  try {
    const [accountsRes, models] = await Promise.all([
      api.listVirtualAccounts({ page: 1, page_size: 100 }),
      loadAllVirtualModels(),
    ])
    optAccounts.value = accountsRes.items
    optModels.value = models
  } catch {
    optAccounts.value = []
    optModels.value = []
  }
}

function closeSettings() {
  if (settingsSaving.value) return
  settingsOpen.value = false
}

function intField(raw: string): number | null {
  const s = String(raw).trim()
  if (!/^\d+$/.test(s)) return null
  const n = Number(s)
  return Number.isSafeInteger(n) ? n : null
}

async function saveSettings() {
  if (settingsSaving.value) return
  settingsError.value = ''
  if (sform.enabled && !sform.capture_request && !sform.capture_response) {
    settingsError.value = t('cache.needOneCapture')
    return
  }
  const nums = {
    min_total_tokens: intField(sform.min_total_tokens),
    max_total_tokens: intField(sform.max_total_tokens),
    ttl_seconds: intField(sform.ttl_seconds),
    retention_days: intField(sform.retention_days),
    flush_interval_seconds: intField(sform.flush_interval_seconds),
    batch_size: intField(sform.batch_size),
    max_body_bytes: intField(sform.max_body_bytes),
    queue_max_items: intField(sform.queue_max_items),
  }
  const labels: Record<string, string> = {
    min_total_tokens: t('cache.minTokens'),
    max_total_tokens: t('cache.maxTokens'),
    ttl_seconds: t('cache.ttlShort'),
    retention_days: t('cache.retentionShort'),
    flush_interval_seconds: t('cache.intervalShort'),
    batch_size: t('cache.batchShort'),
    max_body_bytes: t('cache.bodyShort'),
    queue_max_items: t('cache.queueShort'),
  }
  for (const [k, v] of Object.entries(nums)) {
    if (v === null) {
      settingsError.value = t('cache.errorNonNegative', { label: labels[k] })
      return
    }
  }
  const n = nums as Record<string, number>
  if (n.ttl_seconds < 60 || n.ttl_seconds > 2592000) {
    settingsError.value = t('cache.errorTtl')
    return
  }
  if (n.retention_days > 3650) {
    settingsError.value = t('cache.errorRetention')
    return
  }
  if (n.flush_interval_seconds < 5 || n.flush_interval_seconds > 3600) {
    settingsError.value = t('cache.errorInterval')
    return
  }
  if (n.batch_size < 1 || n.batch_size > 1000) {
    settingsError.value = t('cache.errorBatch')
    return
  }
  if (n.max_body_bytes < 1024 || n.max_body_bytes > 5242880) {
    settingsError.value = t('cache.errorBody')
    return
  }
  if (n.queue_max_items < 100 || n.queue_max_items > 200000) {
    settingsError.value = t('cache.errorQueue')
    return
  }
  if (n.max_total_tokens > 0 && n.min_total_tokens > n.max_total_tokens) {
    settingsError.value = t('cache.errorTokenOrder')
    return
  }
  if (sform.keyword.trim().length > 200) {
    settingsError.value = t('cache.errorKeyword')
    return
  }
  settingsSaving.value = true
  try {
    const saved = await api.updateCaptureSettings({
      enabled: sform.enabled,
      ttl_seconds: n.ttl_seconds,
      retention_days: n.retention_days,
      flush_interval_seconds: n.flush_interval_seconds,
      batch_size: n.batch_size,
      only_successful: sform.only_successful,
      capture_request: sform.capture_request,
      capture_response: sform.capture_response,
      virtual_account_ids: Array.from(selectedAccounts),
      virtual_model_ids: Array.from(selectedModels),
      keyword: sform.keyword.trim(),
      min_total_tokens: n.min_total_tokens,
      max_total_tokens: n.max_total_tokens,
      max_body_bytes: n.max_body_bytes,
      queue_max_items: n.queue_max_items,
    })
    settings.value = saved
    settingsOpen.value = false
    toast.success(t('cache.saved'))
    await load()
  } catch (e) {
    settingsError.value = e instanceof ApiError ? e.message : t('cache.saveFailed')
  } finally {
    settingsSaving.value = false
  }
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

.cache-summary {
  display: grid;
  grid-template-columns: minmax(170px, 0.9fr) minmax(170px, 0.95fr) minmax(180px, 1fr) minmax(240px, 1.4fr);
  padding: 18px 0;
}

.sum-item {
  padding: 0 22px;
  min-width: 0;
}
.sum-item + .sum-item {
  border-left: 1px solid var(--border);
}
.sum-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}
.sum-value-line {
  margin-top: 7px;
}
.sum-value {
  margin-top: 5px;
  font-size: 23px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.25;
}
.sum-value small {
  font-size: 12px;
  font-weight: 500;
  color: var(--muted);
  letter-spacing: 0;
}
.sum-hint {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--muted);
}
.sum-policy {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 6px;
  font-size: 12.5px;
  font-weight: 550;
  color: var(--ink-2);
}
.sum-policy span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.sum-policy svg {
  color: var(--muted);
  flex: none;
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
  gap: 8px;
  flex-wrap: wrap;
}
.search-box {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 220px;
  max-width: 340px;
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
.filter-select {
  width: 122px;
  background-color: var(--surface-muted);
  border-color: var(--border);
  height: 38px;
}
.filter-select:focus {
  background-color: var(--surface);
}
.filter-second {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.date-field {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--muted);
}
.date-field .input {
  width: 132px;
  height: 32px;
  font-size: 12px;
  padding: 0 8px;
  background: var(--surface-muted);
  border-color: var(--border);
}
.filter-second .btn-secondary {
  margin-left: auto;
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

.cache-table td {
  padding-top: 11px;
  padding-bottom: 11px;
}
.stream-tag {
  display: inline-block;
  margin-left: 5px;
  font-size: 11px;
  color: var(--muted);
}
.strong {
  font-weight: 650;
}

/* detail */
.detail-skeleton {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-error {
  margin-bottom: 14px;
}
.detail-meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 18px;
  padding: 14px 16px;
  margin: 0 0 16px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  border-radius: 12px;
}
.detail-meta > div {
  min-width: 0;
}
.detail-meta .span-2 {
  grid-column: 1 / -1;
}
.detail-meta dt {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--muted);
  margin-bottom: 3px;
}
.detail-meta dd {
  margin: 0;
  font-size: 13px;
  color: var(--ink);
  line-height: 1.55;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  overflow-wrap: anywhere;
}
.meta-sep {
  color: var(--ink-3);
}
.meta-id {
  word-break: break-all;
}
.detail-viewers {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.trunc-note {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--amber-ink);
  padding: 0 2px;
}
.trunc-note svg {
  flex: none;
  margin-top: 2px;
}

/* settings */
.settings-form {
  gap: 18px;
}
.settings-note {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 11px 13px;
  border-radius: 11px;
  background: var(--blue-soft);
  border: 1px solid oklch(0.88 0.045 245);
  color: var(--blue-ink);
  font-size: 12.5px;
  line-height: 1.65;
}
.settings-note svg {
  flex: none;
  margin-top: 2px;
}
.s-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--border);
}
.s-section:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.s-title {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--ink);
}
.s-sub {
  font-weight: 400;
  font-size: 12px;
  color: var(--muted);
  margin-left: 6px;
}
.switch-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
}
.switch-row.compact {
  padding: 10px 14px;
}
.switch-title {
  font-size: 13.5px;
  font-weight: 650;
  margin-bottom: 2px;
}
.check-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}
.check-row .checkbox {
  align-items: flex-start;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface);
}
.check-row .checkbox > span {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}
.check-row small,
.opt-check small {
  font-size: 11.5px;
  color: var(--muted);
  font-weight: 400;
}
.opt-box {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px 12px;
  max-height: 152px;
  overflow-y: auto;
  padding: 9px 11px;
  border: 1px solid var(--border-strong);
  border-radius: 11px;
  background: var(--surface);
}
.opt-check {
  align-items: flex-start;
  font-size: 12.5px;
  gap: 7px;
  padding: 2px 0;
  min-width: 0;
}
.opt-check > span {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.45;
}
.opt-check .mono {
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.opt-empty {
  padding: 11px 12px;
  border: 1px dashed var(--border-strong);
  border-radius: 10px;
  font-size: 12.5px;
  color: var(--muted);
}
.preset-row {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
  margin-top: 1px;
}
.preset {
  border: 1px solid var(--border);
  background: var(--surface-muted);
  color: var(--ink-2);
  font-size: 11.5px;
  font-weight: 600;
  border-radius: 999px;
  padding: 2px 9px;
  line-height: 1.55;
}
.preset:hover {
  border-color: var(--border-strong);
  color: var(--ink);
  background: var(--surface);
}
.preset.active {
  background: var(--brand-soft);
  border-color: var(--brand-line);
  color: oklch(0.34 0.09 130);
}
.advanced {
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0 12px;
  background: var(--surface-muted);
}
.advanced summary {
  cursor: pointer;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--ink-2);
  padding: 9px 0;
  list-style-position: inside;
}

@media (max-width: 1100px) {
  .cache-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    row-gap: 18px;
  }
  .sum-item:nth-child(3) {
    border-left: none;
  }
}

@media (max-width: 680px) {
  .cache-summary {
    grid-template-columns: minmax(0, 1fr);
    padding: 4px 0;
  }
  .sum-item {
    padding: 14px 18px;
  }
  .sum-item + .sum-item {
    border-left: none;
    border-top: 1px solid var(--border);
  }
  .detail-meta,
  .check-row,
  .opt-box {
    grid-template-columns: minmax(0, 1fr);
  }
  .filter-select {
    flex: 1;
    width: auto;
    min-width: 120px;
  }
  .filter-second .btn-secondary {
    margin-left: 0;
  }
}
</style>
