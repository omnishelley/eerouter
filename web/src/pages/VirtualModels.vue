<template>
  <div class="page">
    <PageHeader
      :title="t('route.virtualModels')"
      :description="t('vm.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :disabled="loading" :title="t('common.refreshList')" @click="load()">
          <RefreshCw :size="15" :class="{ spin: loading }" />
          {{ t('common.refresh') }}
        </button>
        <button class="btn btn-primary" type="button" @click="openCreate">
          <Plus :size="16" />
          {{ t('vm.create') }}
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
            <input v-model="searchInput" class="input" type="search" :placeholder="t('vm.searchPlaceholder')" :aria-label="t('vm.searchAria')" />
          </div>
          <select v-model="accountFilter" class="select account-select" :aria-label="t('vm.filterAria')">
            <option value="">{{ t('vm.allAccounts') }}</option>
            <option v-for="a in accounts" :key="a.id" :value="String(a.id)">{{ a.name }}</option>
          </select>
          <button v-if="q || accountFilter" class="btn btn-ghost btn-sm" type="button" @click="clearFilters">
            <X :size="14" /> {{ t('common.clearFilters') }}
          </button>
        </div>
        <span class="muted total-text">{{ t('vm.total', { n: total }) }}</span>
      </div>

      <div v-if="loading && items.length === 0" class="loading-rows">
        <div v-for="i in 4" :key="i" class="loading-row">
          <div class="skeleton" style="width: 160px; height: 14px" />
          <div class="skeleton" style="width: 110px; height: 14px" />
          <div class="skeleton" style="width: 120px; height: 22px" />
          <div class="skeleton" style="width: 90px; height: 14px" />
          <div class="skeleton" style="width: 50px; height: 14px" />
          <div class="skeleton" style="width: 40px; height: 20px" />
        </div>
      </div>

      <div v-else-if="items.length > 0" class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t('vm.modelId') }}</th>
              <th>{{ t('vm.account') }}</th>
              <th>{{ t('vm.routing') }}</th>
              <th class="col-num">{{ t('vm.contextMax') }}</th>
              <th class="col-num">{{ t('vm.mappings') }}</th>
              <th>{{ t('common.status') }}</th>
              <th class="col-right">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in items" :key="m.id" :class="{ 'row-disabled': !m.enabled }">
              <td>
                <RouterLink class="model-link-main mono" :to="`/virtual-models/${m.id}`">{{ m.model_id }}</RouterLink>
                <div v-if="m.description" class="cell-sub desc-cell" :title="m.description">{{ m.description }}</div>
              </td>
              <td>
                <span class="account-chip">
                  <ShieldCheck :size="14" />
                  {{ m.virtual_account_name }}
                </span>
              </td>
              <td>
                <div class="route-cell">
                  <span class="badge badge-accent">{{ strategyLabel(m.routing_strategy) }}</span>
                  <span v-if="m.routing_mode === 'rules'" class="badge badge-outline">
                    <ListFilter :size="12" /> {{ t('vm.rulesCount', { n: m.routing_rules?.length || 0 }) }}
                  </span>
                  <span v-else class="route-mode">{{ t('preview.presetMode') }}</span>
                </div>
              </td>
              <td class="col-num">
                <span class="num">{{ compactNumber(m.context_window) }}</span>
                <span class="sep">/</span>
                <span class="num">{{ compactNumber(m.max_output_tokens) }}</span>
              </td>
              <td class="col-num">
                <RouterLink class="target-link" :to="`/virtual-models/${m.id}`">
                  <Waypoints :size="14" />
                  {{ t('vm.targetCount', { n: m.target_count }) }}
                </RouterLink>
              </td>
              <td>
                <div class="status-cell">
                  <ToggleSwitch
                    :model-value="m.enabled"
                    :disabled="busyIds.has(m.id)"
                    :label="m.enabled ? t('vm.disableLabel', { name: m.model_id }) : t('vm.enableLabel', { name: m.model_id })"
                    @update:model-value="(v) => toggleEnabled(m, v)"
                  />
                  <span class="status-text" :class="{ off: !m.enabled }">{{ m.enabled ? t('common.enabled') : t('common.disabled') }}</span>
                </div>
              </td>
              <td class="col-right">
                <div class="row-actions">
                  <RouterLink class="btn btn-secondary btn-sm" :to="`/virtual-models/${m.id}`" :title="t('vm.configTitle')">
                    <Waypoints :size="14" /> {{ t('vm.routingConfig') }}
                  </RouterLink>
                  <button class="btn btn-ghost btn-icon btn-sm" type="button" :title="t('vm.editBasicTitle')" :aria-label="t('vm.editAria')" @click="openEdit(m)">
                    <Pencil :size="15" />
                  </button>
                  <button class="btn btn-ghost btn-icon btn-sm danger" type="button" :title="t('common.delete')" :aria-label="t('vm.deleteAria')" @click="remove(m)">
                    <Trash2 :size="15" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <EmptyState v-else-if="q || accountFilter" :title="t('vm.emptyFilterTitle')" :description="t('vm.emptyFilterDesc')">
        <template #icon><Search :size="20" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="clearFilters">{{ t('common.clearFilters') }}</button>
        </template>
      </EmptyState>

      <EmptyState
        v-else
        :title="t('vm.emptyTitle')"
        :description="t('vm.emptyDesc')"
      >
        <template #icon><Boxes :size="21" /></template>
        <template #actions>
          <button class="btn btn-primary" type="button" @click="openCreate"><Plus :size="16" />{{ t('vm.create') }}</button>
        </template>
      </EmptyState>

      <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => (page = p)" />
    </section>

    <AppModal
      :open="modalOpen"
      size="md"
      :title="editing ? t('vm.editTitle') : t('vm.createTitle')"
      :subtitle="editing ? t('vm.editSubtitle') : t('vm.createSubtitle')"
      :busy="saving"
      @close="closeModal"
    >
      <form id="vm-form" class="stack" novalidate @submit.prevent="submit">
        <div v-if="formError" class="banner banner-danger" role="alert">
          <AlertCircle :size="16" />
          <span>{{ formError }}</span>
        </div>

        <div class="field">
          <label class="label" for="vm-account">{{ t('vm.account') }}</label>
          <select id="vm-account" v-model="form.virtual_account_id" class="select" :disabled="!!editing">
            <option :value="0" disabled>{{ t('vm.selectAccount') }}</option>
            <option v-for="a in accounts" :key="a.id" :value="a.id">
              {{ a.name }}{{ a.enabled ? '' : t('common.disabledSuffix') }}
            </option>
          </select>
          <span v-if="editing" class="field-hint">{{ t('vm.accountImmutableHint') }}</span>
          <span v-else class="field-hint">{{ t('vm.uniqueHint') }}</span>
        </div>

        <div class="field">
          <label class="label" for="vm-model-id">{{ t('vm.modelId') }}</label>
          <input
            id="vm-model-id"
            v-model.trim="form.model_id"
            class="input input-mono"
            type="text"
            spellcheck="false"
            autocomplete="off"
            :placeholder="t('vm.modelIdPlaceholder')"
          />
          <span class="field-hint">{{ t('vm.modelIdHintPrefix') }} <code class="code">. _ : / -</code>{{ t('vm.modelIdHintSuffix') }}</span>
        </div>

        <div class="form-grid">
          <div class="field">
            <label class="label" for="vm-ctx">{{ t('vm.contextWindow') }}</label>
            <input id="vm-ctx" v-model="form.context_window" class="input num" type="number" min="1" step="1" inputmode="numeric" />
            <div class="preset-row">
              <button v-for="p in ctxPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(form.context_window) === p.value }" @click="form.context_window = String(p.value)">{{ p.label }}</button>
            </div>
            <span class="field-hint">{{ t('vm.contextHint') }}</span>
          </div>
          <div class="field">
            <label class="label" for="vm-max">{{ t('vm.maxOutput') }}</label>
            <input id="vm-max" v-model="form.max_output_tokens" class="input num" type="number" min="1" step="1" inputmode="numeric" />
            <div class="preset-row">
              <button v-for="p in outPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(form.max_output_tokens) === p.value }" @click="form.max_output_tokens = String(p.value)">{{ p.label }}</button>
            </div>
            <span class="field-hint">{{ t('vm.maxOutputHint') }}</span>
          </div>
        </div>

        <div class="field">
          <label class="label" for="vm-desc">{{ t('common.description') }} <span class="optional">{{ t('common.optional') }}</span></label>
          <textarea id="vm-desc" v-model="form.description" class="textarea" maxlength="500" :placeholder="t('vm.descPlaceholder')"></textarea>
        </div>

        <div class="switch-row">
          <div>
            <div class="switch-title">{{ t('vm.enableModel') }}</div>
            <div class="field-hint">{{ t('vm.enableHint') }}</div>
          </div>
          <ToggleSwitch v-model="form.enabled" :label="t('vm.enableLabelPlain')" />
        </div>
      </form>

      <template #footer>
        <button class="btn btn-secondary" type="button" :disabled="saving" @click="closeModal">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" type="submit" form="vm-form" :disabled="saving">
          <span v-if="saving" class="spinner" />
          {{ editing ? t('common.saveChanges') : t('vm.createAndRoute') }}
        </button>
      </template>
    </AppModal>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  AlertCircle,
  Boxes,
  ListFilter,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  ShieldCheck,
  Trash2,
  Waypoints,
  X,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import AppModal from '@/components/AppModal.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import EmptyState from '@/components/EmptyState.vue'
import Pagination from '@/components/Pagination.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { VirtualAccount, VirtualModel } from '@/api/types'
import { confirmDialog } from '@/composables/confirm'
import { useToast } from '@/composables/toast'
import { compactNumber, strategyLabel } from '@/utils/format'
import { t } from '@/i18n'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const items = ref<VirtualModel[]>([])
const accounts = ref<VirtualAccount[]>([])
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
    const res = await api.listVirtualAccounts({ page: 1, page_size: 100 })
    accounts.value = res.items
  } catch {
    // main error banner reports connectivity problems
  }
}

let seq = 0
async function load() {
  const my = ++seq
  loading.value = true
  error.value = ''
  try {
    const res = await api.listVirtualModels({
      page: page.value,
      page_size: pageSize,
      q: q.value,
      virtual_account_id: accountFilter.value || undefined,
    })
    if (my !== seq) return
    items.value = res.items
    total.value = res.total
    if (res.items.length === 0 && page.value > 1 && res.total > 0) {
      page.value = Math.max(1, Math.ceil(res.total / pageSize))
    }
  } catch (e) {
    if (my !== seq) return
    error.value = e instanceof ApiError ? e.message : t('vm.loadFailed')
  } finally {
    if (my === seq) loading.value = false
  }
}

onMounted(() => {
  loadAccounts()
  load()
})

const modalOpen = ref(false)
const editing = ref<VirtualModel | null>(null)
const saving = ref(false)
const formError = ref('')
const form = reactive({
  virtual_account_id: 0,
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

function openCreate() {
  if (accounts.value.length === 0) {
    toast.info(t('vm.needAccount'))
    router.push('/virtual-accounts')
    return
  }
  editing.value = null
  form.virtual_account_id = accountFilter.value ? Number(accountFilter.value) : accounts.value.length === 1 ? accounts.value[0].id : 0
  form.model_id = ''
  form.context_window = '1000000'
  form.max_output_tokens = '128000'
  form.description = ''
  form.enabled = true
  formError.value = ''
  modalOpen.value = true
}

function openEdit(m: VirtualModel) {
  editing.value = m
  form.virtual_account_id = m.virtual_account_id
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
  if (!form.virtual_account_id) {
    formError.value = t('vm.accountRequired')
    return
  }
  const modelId = form.model_id.trim()
  if (!modelId) {
    formError.value = t('vm.modelIdRequired')
    return
  }
  if (!/^[A-Za-z0-9][A-Za-z0-9._:/-]{0,190}$/.test(modelId)) {
    formError.value = t('vm.modelIdInvalid')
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
      await api.updateVirtualModel(editing.value.id, {
        virtual_account_id: form.virtual_account_id,
        model_id: modelId,
        context_window: ctx,
        max_output_tokens: maxOut,
        description: form.description.trim(),
        enabled: form.enabled,
      })
      toast.success(t('vm.updated'))
      modalOpen.value = false
      await load()
    } else {
      const created = await api.createVirtualModel({
        virtual_account_id: form.virtual_account_id,
        model_id: modelId,
        context_window: ctx,
        max_output_tokens: maxOut,
        description: form.description.trim(),
        enabled: form.enabled,
      })
      toast.success(t('vm.created'))
      modalOpen.value = false
      await router.push(`/virtual-models/${created.id}`)
    }
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : t('common.saveFailed')
  } finally {
    saving.value = false
  }
}

const busyIds = reactive(new Set<number>())

async function toggleEnabled(m: VirtualModel, enabled: boolean) {
  if (busyIds.has(m.id)) return
  busyIds.add(m.id)
  const prev = m.enabled
  m.enabled = enabled
  try {
    const updated = await api.updateVirtualModel(m.id, { enabled })
    m.enabled = updated.enabled
    toast.success(enabled ? t('vm.enabledToast', { name: m.model_id }) : t('vm.disabledToast', { name: m.model_id }))
  } catch (e) {
    m.enabled = prev
    toast.error(e instanceof ApiError ? e.message : t('common.updateStatusFailed'))
  } finally {
    busyIds.delete(m.id)
  }
}

async function remove(m: VirtualModel) {
  const ok = await confirmDialog({
    title: t('vm.deleteTitle'),
    message: t('vm.deleteConfirm', { name: m.model_id, n: m.target_count }),
    confirmText: t('vm.deleteConfirmBtn'),
    danger: true,
  })
  if (!ok) return
  try {
    await api.deleteVirtualModel(m.id)
    toast.success(t('vm.deleted', { name: m.model_id }))
    await load()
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

.model-link-main {
  display: inline-block;
  font-weight: 650;
  font-size: 13.5px;
  color: var(--ink);
  border-radius: 6px;
  padding: 1px 4px;
  margin-left: -4px;
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}
.model-link-main:hover {
  background: var(--brand-soft);
  color: oklch(0.3 0.06 145);
}
.desc-cell {
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.account-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 550;
  color: var(--ink-2);
  white-space: nowrap;
}
.account-chip svg {
  color: var(--muted);
}

.route-cell {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.route-mode {
  font-size: 12px;
  color: var(--muted);
}
.sep {
  color: var(--ink-3);
  margin: 0 3px;
}
.target-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 650;
  color: var(--ink);
  padding: 2px 5px;
  margin-right: -5px;
  border-radius: 6px;
  white-space: nowrap;
}
.target-link svg {
  color: var(--muted);
}
.target-link:hover {
  background: var(--surface-muted);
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
.row-actions .btn-secondary {
  margin-right: 2px;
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
