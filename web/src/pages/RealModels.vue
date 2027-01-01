<template>
  <div class="page">
    <PageHeader
      :title="t('route.realModels')"
      :description="t('rm.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :disabled="loading" :title="t('common.refreshList')" @click="load()">
          <RefreshCw :size="15" :class="{ spin: loading }" />
          {{ t('common.refresh') }}
        </button>
        <button class="btn btn-primary" type="button" @click="openCreate">
          <Plus :size="16" />
          {{ t('rm.create') }}
        </button>
      </template>
    </PageHeader>

    <div v-if="error" class="banner banner-danger" role="alert">
      <AlertCircle :size="16" />
      <span class="grow">{{ error }}</span>
      <button class="btn btn-secondary btn-sm" type="button" @click="load()">{{ t('common.retry') }}</button>
    </div>

    <section class="card">
      <div class="card-head with-border toolbar">
        <div class="filters">
          <div class="search-box">
            <Search :size="16" />
            <input v-model="searchInput" class="input" type="search" :placeholder="t('rm.searchPlaceholder')" :aria-label="t('rm.searchAria')" />
          </div>
          <select v-model="accountFilter" class="select account-select" :aria-label="t('rm.filterAria')">
            <option value="">{{ t('rm.allAccounts') }}</option>
            <option v-for="a in accounts" :key="a.id" :value="String(a.id)">{{ a.name }}</option>
          </select>
          <button v-if="q || accountFilter" class="btn btn-ghost btn-sm" type="button" @click="clearFilters">
            <X :size="14" /> {{ t('common.clearFilters') }}
          </button>
        </div>
        <span class="muted total-text">{{ t('rm.total', { n: total }) }}</span>
      </div>

      <div v-if="loading && items.length === 0" class="loading-rows">
        <div v-for="i in 5" :key="i" class="loading-row">
          <div class="skeleton" style="width: 170px; height: 14px" />
          <div class="skeleton" style="width: 110px; height: 14px" />
          <div class="skeleton" style="width: 80px; height: 14px" />
          <div class="skeleton" style="width: 70px; height: 14px" />
          <div class="skeleton" style="width: 40px; height: 20px" />
          <div class="skeleton" style="width: 60px; height: 14px" />
        </div>
      </div>

      <div v-else-if="items.length > 0" class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t('rm.modelId') }}</th>
              <th>{{ t('rm.account') }}</th>
              <th class="col-num">{{ t('vm.contextWindow') }}</th>
              <th class="col-num">{{ t('vm.maxOutput') }}</th>
              <th class="col-num">{{ t('rm.mapped') }}</th>
              <th>{{ t('common.status') }}</th>
              <th class="col-right">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in items" :key="m.id" :class="{ 'row-disabled': !m.enabled }">
              <td>
                <div class="cell-main mono model-id">{{ m.model_id }}</div>
                <div v-if="m.description" class="cell-sub desc-cell" :title="m.description">{{ m.description }}</div>
              </td>
              <td>
                <RouterLink class="account-link" :to="{ path: '/real-accounts' }">
                  <Server :size="14" />
                  {{ m.account_name }}
                </RouterLink>
              </td>
              <td class="col-num" :title="formatNumber(m.context_window) + ' ' + t('common.tokens')">{{ compactNumber(m.context_window) }}</td>
              <td class="col-num" :title="formatNumber(m.max_output_tokens) + ' ' + t('common.tokens')">{{ compactNumber(m.max_output_tokens) }}</td>
              <td class="col-num">
                <span v-if="m.mapping_count > 0" class="mapped-count"><Link2 :size="13" />{{ m.mapping_count }}</span>
                <span v-else class="muted">0</span>
              </td>
              <td>
                <div class="status-cell">
                  <ToggleSwitch
                    :model-value="m.enabled"
                    :disabled="busyIds.has(m.id)"
                    :label="m.enabled ? t('rm.disableLabel', { name: m.model_id }) : t('rm.enableLabel', { name: m.model_id })"
                    @update:model-value="(v) => toggleEnabled(m, v)"
                  />
                  <span class="status-text" :class="{ off: !m.enabled }">{{ m.enabled ? t('common.enabled') : t('common.disabled') }}</span>
                </div>
              </td>
              <td class="col-right">
                <div class="row-actions">
                  <button class="btn btn-ghost btn-icon btn-sm" type="button" :title="t('common.edit')" :aria-label="t('rm.editAria')" @click="openEdit(m)">
                    <Pencil :size="15" />
                  </button>
                  <button class="btn btn-ghost btn-icon btn-sm danger" type="button" :title="t('common.delete')" :aria-label="t('rm.deleteAria')" @click="remove(m)">
                    <Trash2 :size="15" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <EmptyState v-else-if="q || accountFilter" :title="t('rm.emptyFilterTitle')" :description="t('rm.emptyFilterDesc')">
        <template #icon><Search :size="20" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="clearFilters">{{ t('common.clearFilters') }}</button>
        </template>
      </EmptyState>

      <EmptyState
        v-else
        :title="t('rm.emptyTitle')"
        :description="t('rm.emptyDesc')"
      >
        <template #icon><Cpu :size="21" /></template>
        <template #actions>
          <button class="btn btn-primary" type="button" @click="openCreate"><Plus :size="16" />{{ t('rm.create') }}</button>
        </template>
      </EmptyState>

      <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => (page = p)" />
    </section>

    <AppModal
      :open="modalOpen"
      size="md"
      :title="editing ? t('rm.editTitle') : t('rm.createTitle')"
      :subtitle="editing ? t('rm.editSubtitle') : t('rm.createSubtitle')"
      :busy="saving"
      @close="closeModal"
    >
      <form id="rm-form" class="stack" novalidate @submit.prevent="submit">
        <div v-if="formError" class="banner banner-danger" role="alert">
          <AlertCircle :size="16" />
          <span>{{ formError }}</span>
        </div>

        <div class="field">
          <label class="label" for="rm-account">{{ t('rm.account') }}</label>
          <select id="rm-account" v-model="form.real_account_id" class="select" :disabled="!!editing">
            <option :value="0" disabled>{{ t('rm.selectAccount') }}</option>
            <option v-for="a in accounts" :key="a.id" :value="a.id">
              {{ a.name }}{{ a.enabled ? '' : t('common.disabledSuffix') }}
            </option>
          </select>
          <span v-if="editing" class="field-hint">{{ t('rm.accountImmutableHint') }}</span>
          <span v-else class="field-hint">{{ t('rm.accountHint') }}</span>
        </div>

        <div v-if="!editing" class="tpl-box">
          <div class="tpl-box-head">
            <div class="tpl-head-text">
              <div class="tpl-title">
                <LayoutTemplate :size="15" />
                {{ t('tpl.model.title') }}
              </div>
              <div class="field-hint">{{ t('tpl.model.hint') }}</div>
            </div>
            <select v-model="templateProviderId" class="select tpl-select" :aria-label="t('tpl.model.providerAria')">
              <option value="">
                {{ detectedTemplate ? t('tpl.model.autoProvider', { name: detectedTemplate.name }) : t('tpl.model.chooseProvider') }}
              </option>
              <option v-for="p in providerTemplates" :key="p.id" :value="p.id">
                {{ p.name }}{{ p.free_models.length > 0 ? ` (${p.free_models.length})` : '' }}
              </option>
            </select>
          </div>
          <template v-if="templateProvider">
            <div class="tpl-detail">
              <p class="tpl-desc">{{ localizeTemplateText(templateProvider.description) }}</p>
              <div class="tpl-meta">
                <a
                  v-if="templateProvider.models_url"
                  class="tpl-link"
                  :href="templateProvider.models_url"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  {{ t('tpl.model.officialModels') }}
                  <ExternalLink :size="12" />
                </a>
                <span class="tpl-verified">{{ t('tpl.verifiedAt', { date: templateProvider.verified_at }) }}</span>
              </div>
            </div>
            <div v-if="templateModels.length > 0" class="tpl-models">
              <button
                v-for="m in templateModels"
                :key="m.model_id"
                type="button"
                class="tpl-model"
                :class="{ active: form.model_id === m.model_id }"
                @click="applyModelTemplate(m)"
              >
                <div class="tpl-model-top">
                  <code class="mono tpl-model-id">{{ m.model_id }}</code>
                  <span class="badge badge-success">{{ t('tpl.model.freeBadge') }}</span>
                </div>
                <div class="tpl-model-meta">
                  {{ t('tpl.model.limits', { ctx: compactNumber(m.context_window), out: compactNumber(m.max_output_tokens) }) }}
                </div>
                <div v-if="localizeTemplateText(m.description)" class="tpl-model-desc">
                  {{ localizeTemplateText(m.description) }}
                </div>
              </button>
            </div>
            <p v-else class="field-hint tpl-empty">{{ t('tpl.model.noModels') }}</p>
            <p class="field-hint tpl-foot">{{ t('tpl.model.filledHint') }}</p>
          </template>
          <p v-else class="field-hint tpl-empty">{{ t('tpl.model.needProvider') }}</p>
        </div>

        <div class="field">
          <label class="label" for="rm-model-id">{{ t('rm.modelId') }}</label>
          <input
            id="rm-model-id"
            v-model.trim="form.model_id"
            class="input input-mono"
            type="text"
            spellcheck="false"
            autocomplete="off"
            :placeholder="t('rm.modelIdPlaceholder')"
          />
          <span class="field-hint">{{ t('rm.modelIdHintPrefix') }} <code class="code">. _ : / -</code>{{ t('vm.modelIdHintSuffix') }}</span>
        </div>

        <div class="form-grid">
          <div class="field">
            <label class="label" for="rm-ctx">{{ t('vm.contextWindow') }}</label>
            <input id="rm-ctx" v-model="form.context_window" class="input num" type="number" min="1" step="1" inputmode="numeric" />
            <div class="preset-row">
              <button v-for="p in ctxPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(form.context_window) === p.value }" @click="form.context_window = String(p.value)">{{ p.label }}</button>
            </div>
            <span class="field-hint">{{ t('vm.contextHint') }}</span>
          </div>
          <div class="field">
            <label class="label" for="rm-max">{{ t('vm.maxOutput') }}</label>
            <input id="rm-max" v-model="form.max_output_tokens" class="input num" type="number" min="1" step="1" inputmode="numeric" />
            <div class="preset-row">
              <button v-for="p in outPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(form.max_output_tokens) === p.value }" @click="form.max_output_tokens = String(p.value)">{{ p.label }}</button>
            </div>
            <span class="field-hint">{{ t('vm.maxOutputHint') }}</span>
          </div>
        </div>

        <div class="field">
          <label class="label" for="rm-desc">{{ t('common.description') }} <span class="optional">{{ t('common.optional') }}</span></label>
          <textarea id="rm-desc" v-model="form.description" class="textarea" maxlength="500" :placeholder="t('rm.descPlaceholder')"></textarea>
        </div>

        <div class="switch-row">
          <div>
            <div class="switch-title">{{ t('vm.enableModel') }}</div>
            <div class="field-hint">{{ t('rm.enableHint') }}</div>
          </div>
          <ToggleSwitch v-model="form.enabled" :label="t('rm.enableLabelPlain')" />
        </div>
      </form>

      <template #footer>
        <button class="btn btn-secondary" type="button" :disabled="saving" @click="closeModal">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" type="submit" form="rm-form" :disabled="saving">
          <span v-if="saving" class="spinner" />
          {{ editing ? t('common.saveChanges') : t('rm.createSubmit') }}
        </button>
      </template>
    </AppModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  AlertCircle,
  Cpu,
  ExternalLink,
  LayoutTemplate,
  Link2,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Server,
  Trash2,
  X,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import AppModal from '@/components/AppModal.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import EmptyState from '@/components/EmptyState.vue'
import Pagination from '@/components/Pagination.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { RealAccount, RealModel } from '@/api/types'
import { confirmDialog } from '@/composables/confirm'
import { useToast } from '@/composables/toast'
import { compactNumber, formatNumber } from '@/utils/format'
import { t } from '@/i18n'
import {
  localizeTemplateText,
  matchProviderTemplate,
  providerTemplates,
  type FreeModelTemplate,
} from '@/data/providerTemplates'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const items = ref<RealModel[]>([])
const accounts = ref<RealAccount[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const error = ref('')

const accountFilter = ref(typeof route.query.account_id === 'string' ? route.query.account_id : '')
const searchInput = ref('')
const q = ref('')
let searchTimer: number | undefined
watch(searchInput, (v) => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => {
    const next = v.trim()
    if (next !== q.value) {
      q.value = next
      page.value = 1
    }
  }, 280)
})
watch(accountFilter, (v) => {
  page.value = 1
  const query = { ...route.query }
  if (v) query.account_id = v
  else delete query.account_id
  router.replace({ query }).catch(() => {})
})
watch([page, q], () => load())
onBeforeUnmount(() => window.clearTimeout(searchTimer))

function clearFilters() {
  searchInput.value = ''
  q.value = ''
  accountFilter.value = ''
  page.value = 1
}

async function loadAccounts() {
  try {
    const res = await api.listRealAccounts({ page: 1, page_size: 100 })
    accounts.value = res.items
  } catch {
    // the main table error surface handles connectivity issues
  }
}

let seq = 0
async function load() {
  const my = ++seq
  loading.value = true
  error.value = ''
  try {
    const res = await api.listRealModels({
      page: page.value,
      page_size: pageSize,
      q: q.value,
      account_id: accountFilter.value || undefined,
    })
    if (my !== seq) return
    items.value = res.items
    total.value = res.total
    if (res.items.length === 0 && page.value > 1 && res.total > 0) {
      page.value = Math.max(1, Math.ceil(res.total / pageSize))
    }
  } catch (e) {
    if (my !== seq) return
    error.value = e instanceof ApiError ? e.message : t('rm.loadFailed')
  } finally {
    if (my === seq) loading.value = false
  }
}

onMounted(() => {
  loadAccounts()
  load()
})

// --- modal ---
const modalOpen = ref(false)
const editing = ref<RealModel | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive({
  real_account_id: 0,
  model_id: '',
  context_window: '1000000',
  max_output_tokens: '128000',
  description: '',
  enabled: true,
})

const ctxPresets = [
  { label: '128K', value: 128000 },
  { label: '200K', value: 200000 },
  { label: '256K', value: 256000 },
  { label: '1M', value: 1000000 },
]
const outPresets = [
  { label: '8K', value: 8192 },
  { label: '32K', value: 32768 },
  { label: '64K', value: 65536 },
  { label: '128K', value: 128000 },
]

const templateProviderId = ref('')
const detectedTemplate = computed(() => {
  const account = accounts.value.find((a) => a.id === form.real_account_id)
  return account ? matchProviderTemplate(account) : null
})
const templateProvider = computed(() => {
  if (templateProviderId.value) {
    return providerTemplates.find((p) => p.id === templateProviderId.value) ?? null
  }
  return detectedTemplate.value
})
const templateModels = computed(() => templateProvider.value?.free_models ?? [])

function applyModelTemplate(m: FreeModelTemplate) {
  form.model_id = m.model_id
  form.context_window = String(m.context_window)
  form.max_output_tokens = String(m.max_output_tokens)
  form.description = localizeTemplateText(m.description).slice(0, 500)
  formError.value = ''
}

function openCreate() {
  if (accounts.value.length === 0) {
    toast.info(t('rm.needAccount'))
    router.push('/real-accounts')
    return
  }
  editing.value = null
  form.real_account_id = accountFilter.value ? Number(accountFilter.value) : accounts.value.length === 1 ? accounts.value[0].id : 0
  form.model_id = ''
  form.context_window = '1000000'
  form.max_output_tokens = '128000'
  form.description = ''
  form.enabled = true
  formError.value = ''
  templateProviderId.value = ''
  modalOpen.value = true
}

function openEdit(m: RealModel) {
  editing.value = m
  form.real_account_id = m.real_account_id
  form.model_id = m.model_id
  form.context_window = String(m.context_window)
  form.max_output_tokens = String(m.max_output_tokens)
  form.description = m.description
  form.enabled = m.enabled
  formError.value = ''
  modalOpen.value = true
}

function closeModal() {
  if (saving.value) return
  modalOpen.value = false
}

function parseIntStrict(raw: string): number | null {
  const s = String(raw).trim()
  if (!/^\d+$/.test(s)) return null
  const n = Number(s)
  return Number.isSafeInteger(n) ? n : null
}

async function submit() {
  if (saving.value) return
  formError.value = ''
  if (!form.real_account_id) {
    formError.value = t('rm.accountRequired')
    return
  }
  const modelId = form.model_id.trim()
  if (!modelId) {
    formError.value = t('rm.modelIdRequired')
    return
  }
  if (!/^[A-Za-z0-9][A-Za-z0-9._:/-]{0,190}$/.test(modelId)) {
    formError.value = t('rm.modelIdInvalid')
    return
  }
  const ctx = parseIntStrict(form.context_window)
  if (ctx === null || ctx <= 0) {
    formError.value = t('vm.contextInvalid')
    return
  }
  const maxOut = parseIntStrict(form.max_output_tokens)
  if (maxOut === null || maxOut <= 0) {
    formError.value = t('vm.maxOutputInvalid')
    return
  }
  if (maxOut > ctx) {
    formError.value = t('vm.maxOutputTooLarge')
    return
  }
  saving.value = true
  try {
    if (editing.value) {
      await api.updateRealModel(editing.value.id, {
        model_id: modelId,
        context_window: ctx,
        max_output_tokens: maxOut,
        description: form.description.trim(),
        enabled: form.enabled,
      })
      toast.success(t('rm.updated'))
      modalOpen.value = false
      await load()
    } else {
      await api.createRealModel({
        real_account_id: form.real_account_id,
        model_id: modelId,
        context_window: ctx,
        max_output_tokens: maxOut,
        description: form.description.trim(),
        enabled: form.enabled,
      })
      toast.success(t('rm.created'))
      modalOpen.value = false
      // Make sure the new row is visible: clear search and switch the account filter if needed.
      if (searchInput.value) {
        searchInput.value = ''
        q.value = ''
      }
      if (accountFilter.value && accountFilter.value !== String(form.real_account_id)) {
        accountFilter.value = String(form.real_account_id)
      }
      if (page.value !== 1) page.value = 1
      await load()
    }
    loadAccounts()
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : t('common.saveFailed')
  } finally {
    saving.value = false
  }
}

// --- row actions ---
const busyIds = reactive(new Set<number>())

async function toggleEnabled(m: RealModel, enabled: boolean) {
  if (busyIds.has(m.id)) return
  busyIds.add(m.id)
  const prev = m.enabled
  m.enabled = enabled
  try {
    const updated = await api.updateRealModel(m.id, { enabled })
    m.enabled = updated.enabled
    toast.success(enabled ? t('rm.enabledToast', { name: m.model_id }) : t('rm.disabledToast', { name: m.model_id }))
  } catch (e) {
    m.enabled = prev
    toast.error(e instanceof ApiError ? e.message : t('common.updateStatusFailed'))
  } finally {
    busyIds.delete(m.id)
  }
}

async function remove(m: RealModel) {
  const extra = m.mapping_count > 0 ? t('rm.deleteExtra', { n: m.mapping_count }) : ''
  const ok = await confirmDialog({
    title: t('rm.deleteTitle'),
    message: t('rm.deleteConfirm', { name: m.model_id, extra }),
    confirmText: t('vm.deleteConfirmBtn'),
    danger: true,
  })
  if (!ok) return
  try {
    await api.deleteRealModel(m.id)
    toast.success(t('rm.deleted', { name: m.model_id }))
    await load()
    loadAccounts()
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('common.deleteFailed'))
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

.toolbar {
  align-items: center;
  flex-wrap: wrap;
}
.filters {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  flex: 1;
  min-width: 0;
}
.search-box {
  position: relative;
  display: flex;
  align-items: center;
  width: min(320px, 100%);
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
.account-select {
  width: 200px;
  background-color: var(--surface-muted);
  border-color: var(--border);
}
.account-select:focus {
  background-color: var(--surface);
}
.total-text {
  font-size: 12.5px;
  white-space: nowrap;
}
.total-text strong {
  color: var(--ink);
  font-weight: 650;
}

.loading-rows {
  padding: 6px 16px 12px;
}
.loading-row {
  display: flex;
  align-items: center;
  gap: 28px;
  padding: 16px 0;
  border-bottom: 1px solid var(--border);
}
.loading-row:last-child {
  border-bottom: none;
}

.model-id {
  font-size: 13px;
}
.desc-cell {
  max-width: 300px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--ink-2);
  font-weight: 550;
  font-size: 13px;
  padding: 2px 4px;
  margin-left: -4px;
  border-radius: 6px;
  white-space: nowrap;
}
.account-link svg {
  color: var(--muted);
}
.account-link:hover {
  background: var(--surface-muted);
  color: var(--ink);
}

.mapped-count {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 650;
  color: var(--ink);
}
.mapped-count svg {
  color: var(--muted);
}

.status-cell {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.status-text {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--green-ink);
}
.status-text.off {
  color: var(--muted);
}

.preset-row {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}
.preset {
  border: 1px solid var(--border);
  background: var(--surface-muted);
  color: var(--ink-2);
  font-size: 11.5px;
  font-weight: 600;
  border-radius: 999px;
  padding: 2px 9px;
  line-height: 1.5;
  transition:
    background-color 0.14s ease,
    border-color 0.14s ease,
    color 0.14s ease;
}
.preset:hover {
  border-color: var(--border-strong);
  color: var(--ink);
}
.preset.active {
  background: var(--brand-soft);
  border-color: var(--brand-line);
  color: oklch(0.34 0.09 130);
}

.switch-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 16px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
}
.switch-title {
  font-size: 13.5px;
  font-weight: 650;
  margin-bottom: 3px;
}

@media (max-width: 720px) {
  .account-select {
    width: 100%;
  }
}
</style>
