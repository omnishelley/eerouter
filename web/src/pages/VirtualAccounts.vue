<template>
  <div class="page">
    <PageHeader
      :title="t('route.virtualAccounts')"
      :description="t('va.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :disabled="loading" :title="t('common.refreshList')" @click="load()">
          <RefreshCw :size="15" :class="{ spin: loading }" />
          {{ t('common.refresh') }}
        </button>
        <button class="btn btn-primary" type="button" @click="openCreate">
          <Plus :size="16" />
          {{ t('va.create') }}
        </button>
      </template>
    </PageHeader>

    <!-- Fixed base URLs for every virtual account -->
    <section class="card endpoints" :aria-label="t('va.endpointsAria')">
      <div class="endpoints-intro">
        <div class="endpoints-icon"><Route :size="20" /></div>
        <div>
          <h2 class="card-title">{{ t('va.endpointsTitle') }}</h2>
          <p class="card-sub">{{ t('va.endpointsDesc') }}</p>
        </div>
      </div>
      <div class="endpoint-grid">
        <div class="endpoint">
          <div class="endpoint-top">
            <span class="badge badge-info">OpenAI · Chat Completions</span>
            <span class="endpoint-path mono">POST /chat/completions</span>
          </div>
          <div class="endpoint-url">
            <code class="mono truncate" :title="info?.openai_base_url">{{ info?.openai_base_url || t('common.loading') }}</code>
            <CopyButton v-if="info" :value="info.openai_base_url" :title="t('va.copyOpenAI')" small />
          </div>
        </div>
        <div class="endpoint">
          <div class="endpoint-top">
            <span class="badge badge-warning">Anthropic · Messages</span>
            <span class="endpoint-path mono">POST /v1/messages</span>
          </div>
          <div class="endpoint-url">
            <code class="mono truncate" :title="info?.anthropic_base_url">{{ info?.anthropic_base_url || t('common.loading') }}</code>
            <CopyButton v-if="info" :value="info.anthropic_base_url" :title="t('va.copyAnthropic')" small />
          </div>
        </div>
      </div>
    </section>

    <div v-if="error" class="banner banner-danger" role="alert">
      <AlertCircle :size="16" />
      <span class="grow">{{ error }}</span>
      <button class="btn btn-secondary btn-sm" type="button" @click="load()">{{ t('common.retry') }}</button>
    </div>

    <section class="card">
      <div class="card-head with-border toolbar">
        <div class="search-box">
          <Search :size="16" />
          <input v-model="searchInput" class="input" type="search" :placeholder="t('va.searchPlaceholder')" :aria-label="t('va.searchAria')" />
        </div>
        <div class="toolbar-right">
          <span class="muted total-text">{{ t('va.total', { n: total }) }}</span>
        </div>
      </div>

      <div v-if="loading && items.length === 0" class="table-wrap">
        <div class="loading-rows">
          <div v-for="i in 4" :key="i" class="loading-row">
            <div class="skeleton" style="width: 150px; height: 14px" />
            <div class="skeleton" style="width: 170px; height: 24px" />
            <div class="skeleton" style="width: 60px; height: 14px" />
            <div class="skeleton" style="width: 80px; height: 14px" />
            <div class="skeleton" style="width: 40px; height: 20px" />
            <div class="skeleton" style="width: 90px; height: 14px" />
          </div>
        </div>
      </div>

      <div v-else-if="items.length > 0" class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t('common.account') }}</th>
              <th>API Key</th>
              <th>{{ t('common.virtualModel') }}</th>
              <th class="col-num">{{ t('common.tokenUsage') }}</th>
              <th>{{ t('common.status') }}</th>
              <th>{{ t('common.createdAt') }}</th>
              <th class="col-right">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in items" :key="a.id" :class="{ 'row-disabled': !a.enabled }">
              <td>
                <div class="cell-main">{{ a.name }}</div>
                <div v-if="a.description" class="cell-sub desc-cell" :title="a.description">{{ a.description }}</div>
              </td>
              <td>
                <div class="key-cell">
                  <code class="mono key-text">{{ revealed[a.id] ? a.api_key : maskKey(a.api_key) }}</code>
                  <button
                    class="btn btn-ghost btn-icon btn-sm"
                    type="button"
                    :title="revealed[a.id] ? t('va.hideKey') : t('va.showKey')"
                    :aria-label="revealed[a.id] ? t('va.hideKeyAria') : t('va.showKeyAria')"
                    @click="toggleReveal(a.id)"
                  >
                    <EyeOff v-if="revealed[a.id]" :size="14" />
                    <Eye v-else :size="14" />
                  </button>
                  <CopyButton :value="a.api_key" :title="t('common.copyApiKey')" small />
                </div>
              </td>
              <td>
                <RouterLink class="model-link" :to="{ path: '/virtual-models', query: { account_id: String(a.id) } }">
                  <Boxes :size="14" />
                  {{ t('va.modelCount', { n: a.model_count }) }}
                </RouterLink>
              </td>
              <td class="col-num" :title="formatNumber(a.total_tokens) + ' ' + t('common.tokens')">{{ compactNumber(a.total_tokens) }}</td>
              <td>
                <div class="status-cell">
                  <ToggleSwitch
                    :model-value="a.enabled"
                    :disabled="busyIds.has(a.id)"
                    :label="a.enabled ? t('va.disableLabel', { name: a.name }) : t('va.enableLabel', { name: a.name })"
                    @update:model-value="(v) => toggleEnabled(a, v)"
                  />
                  <span class="status-text" :class="{ off: !a.enabled }">{{ a.enabled ? t('common.enabled') : t('common.disabled') }}</span>
                </div>
              </td>
              <td class="nowrap muted">{{ formatDate(a.created_at) }}</td>
              <td class="col-right">
                <div class="row-actions">
                  <button class="btn btn-ghost btn-icon btn-sm" type="button" :title="t('common.edit')" :aria-label="t('va.editAria')" @click="openEdit(a)">
                    <Pencil :size="15" />
                  </button>
                  <button class="btn btn-ghost btn-icon btn-sm" type="button" :title="t('va.rotateKey')" :aria-label="t('va.rotateKey')" @click="rotateKey(a)">
                    <KeyRound :size="15" />
                  </button>
                  <button class="btn btn-ghost btn-icon btn-sm danger" type="button" :title="t('common.delete')" :aria-label="t('va.deleteAria')" @click="remove(a)">
                    <Trash2 :size="15" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <EmptyState
        v-else-if="searchInput"
        :title="t('va.emptySearchTitle')"
        :description="t('va.emptySearchDesc', { q: searchInput })"
      >
        <template #icon><Search :size="20" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="searchInput = ''">{{ t('common.clearSearch') }}</button>
        </template>
      </EmptyState>

      <EmptyState
        v-else
        :title="t('va.emptyTitle')"
        :description="t('va.emptyDesc')"
      >
        <template #icon><ShieldCheck :size="21" /></template>
        <template #actions>
          <button class="btn btn-primary" type="button" @click="openCreate"><Plus :size="16" />{{ t('va.create') }}</button>
        </template>
      </EmptyState>

      <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => (page = p)" />
    </section>

    <!-- Create / edit drawer -->
    <AppModal
      :open="drawerOpen"
      variant="drawer"
      size="md"
      :title="editing ? t('va.editTitle') : t('va.createTitle')"
      :subtitle="editing ? t('va.editSubtitle') : t('va.createSubtitle')"
      :busy="saving"
      @close="closeDrawer"
    >
      <form id="va-form" class="stack" novalidate @submit.prevent="submit">
        <div v-if="formError" class="banner banner-danger" role="alert">
          <AlertCircle :size="16" />
          <span>{{ formError }}</span>
        </div>

        <div class="field">
          <label class="label" for="va-name">{{ t('common.accountName') }}</label>
          <input id="va-name" v-model.trim="form.name" class="input" type="text" maxlength="120" :placeholder="t('va.namePlaceholder')" autocomplete="off" />
          <span class="field-hint">{{ t('va.nameHint') }}</span>
        </div>

        <div class="field">
          <label class="label" for="va-desc">{{ t('common.description') }} <span class="optional">{{ t('common.optional') }}</span></label>
          <textarea id="va-desc" v-model="form.description" class="textarea" maxlength="500" :placeholder="t('va.descPlaceholder')"></textarea>
        </div>

        <div class="field">
          <label class="label" for="va-key">API Key</label>
          <template v-if="!editing">
            <div class="input-group">
              <input
                id="va-key"
                v-model.trim="form.api_key"
                class="input input-mono"
                type="text"
                spellcheck="false"
                autocomplete="off"
                placeholder="ee-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
                :class="{ invalid: keyInvalid }"
                @input="keyTouched = true"
              />
              <button class="btn btn-secondary" type="button" :disabled="generating" :title="t('va.regenerate')" @click="generateKey">
                <RefreshCw :size="15" :class="{ spin: generating }" />
                {{ t('va.regenerate') }}
              </button>
            </div>
            <span v-if="keyInvalid" class="field-error">{{ t('va.keyInvalid') }}</span>
            <span v-else class="field-hint">{{ t('va.keyHintPrefix') }} <code class="code">ee-</code> {{ t('va.keyHintSuffix') }}</span>
          </template>
          <template v-else>
            <div class="input-group">
              <input class="input input-mono" type="text" readonly :value="form.api_key" :aria-label="t('va.currentKey')" />
              <CopyButton :value="form.api_key" :title="t('common.copyApiKey')" />
            </div>
            <span class="field-hint">{{ t('va.editKeyHint') }}</span>
          </template>
        </div>

        <div class="switch-row">
          <div>
            <div class="switch-title">{{ t('va.enableAccount') }}</div>
            <div class="field-hint">{{ t('va.enableHint') }}</div>
          </div>
          <ToggleSwitch v-model="form.enabled" :label="t('va.enableAccount')" />
        </div>
      </form>

      <template #footer>
        <button class="btn btn-secondary" type="button" :disabled="saving" @click="closeDrawer">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" type="submit" form="va-form" :disabled="saving || (!editing && keyInvalid)">
          <span v-if="saving" class="spinner" />
          {{ editing ? t('common.saveChanges') : t('va.createSubmit') }}
        </button>
      </template>
    </AppModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import {
  AlertCircle,
  Boxes,
  Eye,
  EyeOff,
  KeyRound,
  Pencil,
  Plus,
  RefreshCw,
  Route,
  Search,
  ShieldCheck,
  Trash2,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import AppModal from '@/components/AppModal.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import CopyButton from '@/components/CopyButton.vue'
import EmptyState from '@/components/EmptyState.vue'
import Pagination from '@/components/Pagination.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { SystemInfo, VirtualAccount } from '@/api/types'
import { confirmDialog } from '@/composables/confirm'
import { useToast } from '@/composables/toast'
import { t } from '@/i18n'
import {
  compactNumber,
  formatDate,
  formatNumber,
  maskKey,
} from '@/utils/format'

const toast = useToast()

const items = ref<VirtualAccount[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const error = ref('')
const info = ref<SystemInfo | null>(null)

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

watch([page, q], () => load())

const revealed = reactive<Record<number, boolean>>({})
function toggleReveal(id: number) {
  revealed[id] = !revealed[id]
}

async function loadInfo() {
  try {
    info.value = await api.systemInfo()
  } catch {
    info.value = null
  }
}

let loadSeq = 0
async function load() {
  const seq = ++loadSeq
  loading.value = true
  error.value = ''
  try {
    const res = await api.listVirtualAccounts({ page: page.value, page_size: pageSize, q: q.value })
    if (seq !== loadSeq) return
    items.value = res.items
    total.value = res.total
    if (res.items.length === 0 && page.value > 1 && res.total > 0) {
      page.value = Math.max(1, Math.ceil(res.total / pageSize))
    }
  } catch (e) {
    if (seq !== loadSeq) return
    error.value = e instanceof ApiError ? e.message : t('va.loadFailed')
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

onMounted(() => {
  loadInfo()
  load()
})
onBeforeUnmount(() => window.clearTimeout(searchTimer))

// --- drawer ---
const drawerOpen = ref(false)
const editing = ref<VirtualAccount | null>(null)
const saving = ref(false)
const generating = ref(false)
const formError = ref('')
const keyTouched = ref(false)
const form = reactive({
  name: '',
  description: '',
  api_key: '',
  enabled: true,
})

const keyInvalid = computed(() => !editing.value && !/^ee-[A-Za-z0-9]{32}$/.test(form.api_key))

async function generateKey() {
  if (generating.value) return
  generating.value = true
  formError.value = ''
  try {
    const res = await api.generateVirtualKey()
    form.api_key = res.api_key
    keyTouched.value = false
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : t('va.generateFailed')
  } finally {
    generating.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.description = ''
  form.api_key = ''
  form.enabled = true
  formError.value = ''
  keyTouched.value = false
  drawerOpen.value = true
  generateKey()
}

function openEdit(a: VirtualAccount) {
  editing.value = a
  form.name = a.name
  form.description = a.description
  form.api_key = a.api_key
  form.enabled = a.enabled
  formError.value = ''
  drawerOpen.value = true
}

function closeDrawer() {
  if (saving.value) return
  drawerOpen.value = false
}

async function submit() {
  if (saving.value) return
  formError.value = ''
  if (!form.name.trim()) {
    formError.value = t('va.nameRequired')
    return
  }
  if (!editing.value && keyInvalid.value) {
    formError.value = t('va.keyFormatError')
    return
  }
  saving.value = true
  const wasEditing = !!editing.value
  try {
    if (editing.value) {
      const updated = await api.updateVirtualAccount(editing.value.id, {
        name: form.name,
        description: form.description,
        enabled: form.enabled,
      })
      const idx = items.value.findIndex((x) => x.id === updated.id)
      if (idx >= 0) items.value[idx] = { ...items.value[idx], ...updated }
      toast.success(t('va.updated'))
    } else {
      await api.createVirtualAccount({
        name: form.name,
        description: form.description,
        api_key: form.api_key,
        enabled: form.enabled,
      })
      toast.success(t('va.created'))
    }
    drawerOpen.value = false
    if (wasEditing) await load()
    else if (page.value !== 1) page.value = 1
    else await load()
  } catch (e) {
    formError.value = e instanceof ApiError ? e.message : t('common.saveFailed')
  } finally {
    saving.value = false
  }
}

// --- row actions ---
const busyIds = reactive(new Set<number>())

async function toggleEnabled(a: VirtualAccount, enabled: boolean) {
  if (busyIds.has(a.id)) return
  busyIds.add(a.id)
  const prev = a.enabled
  a.enabled = enabled
  try {
    const updated = await api.updateVirtualAccount(a.id, { name: a.name, description: a.description, enabled })
    a.enabled = updated.enabled
    toast.success(enabled ? t('va.enabledToast', { name: a.name }) : t('va.disabledToast', { name: a.name }))
  } catch (e) {
    a.enabled = prev
    toast.error(e instanceof ApiError ? e.message : t('common.updateStatusFailed'))
  } finally {
    busyIds.delete(a.id)
  }
}

async function rotateKey(a: VirtualAccount) {
  const ok = await confirmDialog({
    title: t('va.rotateKey'),
    message: t('va.rotateConfirm', { name: a.name }),
    confirmText: t('va.rotateConfirmBtn'),
    danger: true,
  })
  if (!ok) return
  try {
    const res = await api.rotateVirtualKey(a.id)
    a.api_key = res.api_key
    revealed[a.id] = true
    toast.success(t('va.rotated'))
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('va.rotateFailed'))
  }
}

async function remove(a: VirtualAccount) {
  const ok = await confirmDialog({
    title: t('va.deleteTitle'),
    message: t('va.deleteConfirm', { name: a.name, n: a.model_count }),
    confirmText: t('va.deleteConfirmBtn'),
    danger: true,
  })
  if (!ok) return
  try {
    await api.deleteVirtualAccount(a.id)
    toast.success(t('va.deleted', { name: a.name }))
    await load()
  } catch (e) {
    toast.error(e instanceof ApiError ? e.message : t('common.deleteFailed'))
  }
}

onBeforeRouteLeave(() => {
  drawerOpen.value = false
  return true
})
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

.endpoints {
  display: grid;
  grid-template-columns: minmax(240px, 0.8fr) minmax(0, 1.6fr);
  gap: 20px 28px;
  padding: 20px 22px;
  align-items: center;
}

.endpoints-intro {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.endpoints-icon {
  width: 38px;
  height: 38px;
  border-radius: 11px;
  background: var(--brand);
  color: var(--brand-ink);
  display: grid;
  place-items: center;
  flex: none;
}

.endpoint-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.endpoint {
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-muted);
  padding: 11px 12px 11px 14px;
  min-width: 0;
}

.endpoint-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.endpoint-path {
  font-size: 11px;
  color: var(--muted);
}

.endpoint-url {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 7px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 0 4px 0 10px;
  min-height: 34px;
}

.endpoint-url code {
  flex: 1;
  font-size: 12.5px;
  color: var(--ink);
  line-height: 1.4;
}

.toolbar {
  align-items: center;
  flex-wrap: wrap;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  width: min(340px, 100%);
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

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.total-text {
  font-size: 12.5px;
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

.desc-cell {
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.key-cell {
  display: inline-flex;
  align-items: center;
  gap: 0;
  margin-left: -4px;
}

.key-text {
  font-size: 12px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  border-radius: 7px;
  padding: 3px 8px;
  white-space: nowrap;
  margin-right: 2px;
}

.model-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--green-ink);
  font-weight: 600;
  font-size: 13px;
  border-radius: 6px;
  padding: 2px 4px;
  margin-left: -4px;
  white-space: nowrap;
}

.model-link:hover {
  background: var(--green-soft);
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

@media (max-width: 1120px) {
  .endpoints {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 700px) {
  .endpoint-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .search-box {
    width: 100%;
  }
}
</style>
