<template>
  <div class="page">
    <PageHeader
      :title="t('route.realAccounts')"
      :description="t('ra.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :disabled="loading" :title="t('common.refreshList')" @click="load()">
          <RefreshCw :size="15" :class="{ spin: loading }" />
          {{ t('common.refresh') }}
        </button>
        <button class="btn btn-primary" type="button" @click="openCreate">
          <Plus :size="16" />
          {{ t('ra.create') }}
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
        <div class="search-box">
          <Search :size="16" />
          <input v-model="searchInput" class="input" type="search" :placeholder="t('ra.searchPlaceholder')" :aria-label="t('ra.searchAria')" />
        </div>
        <span class="muted total-text">{{ t('va.total', { n: total }) }}</span>
      </div>

      <div v-if="loading && items.length === 0" class="loading-rows">
        <div v-for="i in 4" :key="i" class="loading-row">
          <div class="skeleton" style="width: 140px; height: 14px" />
          <div class="skeleton" style="width: 260px; height: 34px" />
          <div class="skeleton" style="width: 140px; height: 22px" />
          <div class="skeleton" style="width: 60px; height: 14px" />
          <div class="skeleton" style="width: 40px; height: 20px" />
        </div>
      </div>

      <div v-else-if="items.length > 0" class="table-wrap">
        <table class="data-table ra-table">
          <thead>
            <tr>
              <th>{{ t('common.account') }}</th>
              <th>{{ t('ra.protocols') }}</th>
              <th>API Key</th>
              <th>{{ t('common.realModel') }}</th>
              <th class="col-num">{{ t('common.tokenUsage') }}</th>
              <th>{{ t('common.status') }}</th>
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
                <div class="proto-cell">
                  <div class="proto-row" :class="{ off: !a.openai_enabled }">
                    <span class="badge" :class="a.openai_enabled ? 'badge-info' : 'badge-outline'">OpenAI</span>
                    <code v-if="a.openai_enabled" class="mono proto-url truncate" :title="a.openai_base_url">{{ a.openai_base_url }}</code>
                    <span v-else class="proto-off">{{ t('ra.openaiOff') }}</span>
                    <CopyButton v-if="a.openai_enabled" :value="a.openai_base_url" :title="t('va.copyOpenAI')" small />
                  </div>
                  <div class="proto-row" :class="{ off: !a.anthropic_enabled }">
                    <span class="badge" :class="a.anthropic_enabled ? 'badge-warning' : 'badge-outline'">Anthropic</span>
                    <code v-if="a.anthropic_enabled" class="mono proto-url truncate" :title="a.anthropic_base_url">{{ a.anthropic_base_url }}</code>
                    <span v-else class="proto-off">{{ t('ra.anthropicOff') }}</span>
                    <CopyButton v-if="a.anthropic_enabled" :value="a.anthropic_base_url" :title="t('va.copyAnthropic')" small />
                  </div>
                </div>
              </td>
              <td>
                <div class="key-cell">
                  <code class="mono key-text">{{ revealed[a.id] ? a.api_key : maskKey(a.api_key) }}</code>
                  <button
                    class="btn btn-ghost btn-icon btn-sm"
                    type="button"
                    :title="revealed[a.id] ? t('va.hideKey') : t('va.showKey')"
                    :aria-label="revealed[a.id] ? t('va.hideKeyAria') : t('va.showKeyAria')"
                    @click="revealed[a.id] = !revealed[a.id]"
                  >
                    <EyeOff v-if="revealed[a.id]" :size="14" />
                    <Eye v-else :size="14" />
                  </button>
                  <CopyButton :value="a.api_key" :title="t('common.copyApiKey')" small />
                </div>
              </td>
              <td>
                <RouterLink class="model-link" :to="{ path: '/real-models', query: { account_id: String(a.id) } }">
                  <Cpu :size="14" />
                  {{ t('va.modelCount', { n: a.model_count }) }}
                </RouterLink>
              </td>
              <td class="col-num" :title="formatNumber(a.total_tokens) + ' ' + t('common.tokens')">{{ compactNumber(a.total_tokens) }}</td>
              <td>
                <div class="status-cell">
                  <ToggleSwitch
                    :model-value="a.enabled"
                    :disabled="busyIds.has(a.id)"
                    :label="a.enabled ? t('ra.disableLabel', { name: a.name }) : t('ra.enableLabel', { name: a.name })"
                    @update:model-value="(v) => toggleEnabled(a, v)"
                  />
                  <span class="status-text" :class="{ off: !a.enabled }">{{ a.enabled ? t('common.enabled') : t('common.disabled') }}</span>
                </div>
              </td>
              <td class="col-right">
                <div class="row-actions">
                  <button class="btn btn-ghost btn-icon btn-sm" type="button" :title="t('common.edit')" :aria-label="t('va.editAria')" @click="openEdit(a)">
                    <Pencil :size="15" />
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

      <EmptyState v-else-if="searchInput" :title="t('ra.emptySearchTitle')" :description="t('ra.emptySearchDesc', { q: searchInput })">
        <template #icon><Search :size="20" /></template>
        <template #actions>
          <button class="btn btn-secondary btn-sm" type="button" @click="searchInput = ''">{{ t('common.clearSearch') }}</button>
        </template>
      </EmptyState>

      <EmptyState
        v-else
        :title="t('ra.emptyTitle')"
        :description="t('ra.emptyDesc')"
      >
        <template #icon><Server :size="21" /></template>
        <template #actions>
          <button class="btn btn-primary" type="button" @click="openCreate"><Plus :size="16" />{{ t('ra.create') }}</button>
        </template>
      </EmptyState>

      <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => (page = p)" />
    </section>

    <AppModal
      :open="drawerOpen"
      variant="drawer"
      size="lg"
      :title="editing ? t('ra.editTitle') : t('ra.createTitle')"
      :subtitle="editing ? t('ra.editSubtitle') : t('ra.createSubtitle')"
      :busy="saving"
      @close="closeDrawer"
    >
      <form id="ra-form" class="stack" novalidate @submit.prevent="submit">
        <div v-if="formError" class="banner banner-danger" role="alert">
          <AlertCircle :size="16" />
          <span>{{ formError }}</span>
        </div>

        <div v-if="!editing" class="tpl-box">
          <div class="tpl-box-head">
            <div class="tpl-head-text">
              <div class="tpl-title">
                <LayoutTemplate :size="15" />
                {{ t('tpl.provider.title') }}
              </div>
              <div class="field-hint">{{ t('tpl.provider.hint') }}</div>
            </div>
            <select
              v-model="templateId"
              class="select tpl-select"
              :aria-label="t('tpl.provider.title')"
              @change="applyProviderTemplate"
            >
              <option value="">{{ t('tpl.provider.placeholder') }}</option>
              <option v-for="p in providerTemplates" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>
          <div v-if="selectedTemplate" class="tpl-detail">
            <p class="tpl-desc">{{ localizeTemplateText(selectedTemplate.description) }}</p>
            <div class="tpl-meta">
              <span v-if="selectedTemplate.free_models.length > 0" class="badge badge-success">
                {{ t('tpl.provider.freeModelCount', { n: selectedTemplate.free_models.length }) }}
              </span>
              <a class="tpl-link" :href="selectedTemplate.key_url" target="_blank" rel="noopener noreferrer">
                {{ t('tpl.provider.getKey') }}
                <ExternalLink :size="12" />
              </a>
              <span class="tpl-verified">{{ t('tpl.verifiedAt', { date: selectedTemplate.verified_at }) }}</span>
            </div>
          </div>
        </div>

        <div class="form-grid">
          <div class="field">
            <label class="label" for="ra-name">{{ t('common.accountName') }}</label>
            <input id="ra-name" v-model.trim="form.name" class="input" type="text" maxlength="120" :placeholder="t('ra.namePlaceholder')" autocomplete="off" />
          </div>
          <div class="field">
            <label class="label" for="ra-key">API Key</label>
            <div class="input-group">
              <input
                id="ra-key"
                v-model.trim="form.api_key"
                class="input input-mono"
                :type="showKey ? 'text' : 'password'"
                spellcheck="false"
                autocomplete="new-password"
                placeholder="sk-..."
              />
              <button class="btn btn-secondary btn-icon" type="button" :title="showKey ? t('common.hide') : t('common.show')" :aria-label="showKey ? t('ra.hideApiKey') : t('ra.showApiKey')" @click="showKey = !showKey">
                <EyeOff v-if="showKey" :size="16" />
                <Eye v-else :size="16" />
              </button>
            </div>
            <span class="field-hint">{{ t('ra.apiKeyHint') }}</span>
          </div>
          <div class="field span-2">
            <label class="label" for="ra-desc">{{ t('common.description') }} <span class="optional">{{ t('common.optional') }}</span></label>
            <input id="ra-desc" v-model="form.description" class="input" type="text" maxlength="500" :placeholder="t('ra.descPlaceholder')" />
          </div>
        </div>

        <!-- OpenAI -->
        <div class="proto-block" :class="{ disabled: !form.openai_enabled }">
          <div class="proto-head">
            <div class="proto-head-left">
              <ToggleSwitch v-model="form.openai_enabled" :label="t('ra.openaiToggle')" />
              <div>
                <div class="proto-title">
                  <span class="badge badge-info">OpenAI</span>
                  <span>Chat Completions</span>
                  <code class="code">/chat/completions</code>
                </div>
                <div class="field-hint">{{ t('ra.openaiHint') }}</div>
              </div>
            </div>
          </div>
          <div class="field">
            <label class="label" for="ra-openai-url">{{ t('ra.openaiUrl') }}</label>
            <input
              id="ra-openai-url"
              v-model.trim="form.openai_base_url"
              class="input input-mono"
              type="url"
              placeholder="https://api.openai.com/v1"
              :disabled="!form.openai_enabled"
              spellcheck="false"
            />
            <span class="field-hint">
              {{ t('ra.openaiUrlHintPrefix') }} <code class="code">/v1</code>{{ t('ra.openaiUrlHintMid') }} <code class="code">/chat/completions</code>{{ t('ra.openaiUrlHintSuffix') }}
            </span>
            <div v-if="form.openai_enabled && form.openai_base_url" class="url-preview">
              <span>{{ t('ra.finalUrl') }}</span>
              <code class="mono">{{ openaiPreview }}</code>
            </div>
          </div>
        </div>

        <!-- Anthropic -->
        <div class="proto-block" :class="{ disabled: !form.anthropic_enabled }">
          <div class="proto-head">
            <div class="proto-head-left">
              <ToggleSwitch v-model="form.anthropic_enabled" :label="t('ra.anthropicToggle')" />
              <div>
                <div class="proto-title">
                  <span class="badge badge-warning">Anthropic</span>
                  <span>Messages</span>
                  <code class="code">/v1/messages</code>
                </div>
                <div class="field-hint">{{ t('ra.anthropicHint') }}</div>
              </div>
            </div>
          </div>
          <div class="field">
            <label class="label" for="ra-anthropic-url">{{ t('ra.anthropicUrl') }}</label>
            <input
              id="ra-anthropic-url"
              v-model.trim="form.anthropic_base_url"
              class="input input-mono"
              type="url"
              placeholder="https://api.anthropic.com"
              :disabled="!form.anthropic_enabled"
              spellcheck="false"
            />
            <span class="field-hint">
              {{ t('ra.anthropicUrlHintPrefix') }} <code class="code">https://api.anthropic.com</code>{{ t('ra.anthropicUrlHintMid') }} <code class="code">/v1/messages</code>{{ t('ra.anthropicUrlHintMid2') }} <code class="code">/v1</code>{{ t('ra.anthropicUrlHintSuffix') }} <code class="code">/messages</code>{{ t('ra.anthropicUrlHintEnd') }}
            </span>
            <div v-if="form.anthropic_enabled && form.anthropic_base_url" class="url-preview">
              <span>{{ t('ra.finalUrl') }}</span>
              <code class="mono">{{ anthropicPreview }}</code>
            </div>
          </div>
        </div>

        <div class="switch-row">
          <div>
            <div class="switch-title">{{ t('va.enableAccount') }}</div>
            <div class="field-hint">{{ t('ra.enableHint') }}</div>
          </div>
          <ToggleSwitch v-model="form.enabled" :label="t('ra.enableLabelPlain')" />
        </div>
      </form>

      <template #footer>
        <button class="btn btn-secondary" type="button" :disabled="saving" @click="closeDrawer">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" type="submit" form="ra-form" :disabled="saving">
          <span v-if="saving" class="spinner" />
          {{ editing ? t('common.saveChanges') : t('va.createSubmit') }}
        </button>
      </template>
    </AppModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import {
  AlertCircle,
  Cpu,
  ExternalLink,
  Eye,
  EyeOff,
  LayoutTemplate,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Server,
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
import type { RealAccount } from '@/api/types'
import { confirmDialog } from '@/composables/confirm'
import { useToast } from '@/composables/toast'
import { compactNumber, formatNumber, maskKey } from '@/utils/format'
import { t } from '@/i18n'
import {
  localizeTemplateText,
  providerTemplates,
  type ProviderTemplate,
} from '@/data/providerTemplates'

const toast = useToast()

const items = ref<RealAccount[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const error = ref('')
const revealed = reactive<Record<number, boolean>>({})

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
onBeforeUnmount(() => window.clearTimeout(searchTimer))

let seq = 0
async function load() {
  const my = ++seq
  loading.value = true
  error.value = ''
  try {
    const res = await api.listRealAccounts({ page: page.value, page_size: pageSize, q: q.value })
    if (my !== seq) return
    items.value = res.items
    total.value = res.total
    if (res.items.length === 0 && page.value > 1 && res.total > 0) {
      page.value = Math.max(1, Math.ceil(res.total / pageSize))
    }
  } catch (e) {
    if (my !== seq) return
    error.value = e instanceof ApiError ? e.message : t('ra.loadFailed')
  } finally {
    if (my === seq) loading.value = false
  }
}
onMounted(load)

const drawerOpen = ref(false)
const editing = ref<RealAccount | null>(null)
const saving = ref(false)
const formError = ref('')
const showKey = ref(false)
const templateId = ref('')
const selectedTemplate = computed<ProviderTemplate | null>(
  () => providerTemplates.find((p) => p.id === templateId.value) ?? null,
)
const form = reactive({
  name: '',
  description: '',
  api_key: '',
  openai_enabled: true,
  openai_base_url: '',
  anthropic_enabled: true,
  anthropic_base_url: '',
  enabled: true,
})

function trimSlash(u: string) {
  return u.trim().replace(/\/+$/, '')
}

const openaiPreview = computed(() => {
  const base = trimSlash(form.openai_base_url)
  return base ? `${base}/chat/completions` : ''
})
const anthropicPreview = computed(() => {
  const base = trimSlash(form.anthropic_base_url)
  if (!base) return ''
  return base.endsWith('/v1') ? `${base}/messages` : `${base}/v1/messages`
})

function openCreate() {
  editing.value = null
  form.name = ''
  form.description = ''
  form.api_key = ''
  form.openai_enabled = true
  form.openai_base_url = ''
  form.anthropic_enabled = true
  form.anthropic_base_url = ''
  form.enabled = true
  formError.value = ''
  showKey.value = false
  templateId.value = ''
  drawerOpen.value = true
}

function applyProviderTemplate() {
  const tpl = selectedTemplate.value
  if (!tpl) return
  form.name = tpl.name
  form.description = localizeTemplateText(tpl.description)
  form.openai_enabled = tpl.openai_enabled
  form.openai_base_url = tpl.openai_base_url
  form.anthropic_enabled = tpl.anthropic_enabled
  form.anthropic_base_url = tpl.anthropic_base_url
  formError.value = ''
}

function openEdit(a: RealAccount) {
  editing.value = a
  form.name = a.name
  form.description = a.description
  form.api_key = a.api_key
  form.openai_enabled = a.openai_enabled
  form.openai_base_url = a.openai_base_url
  form.anthropic_enabled = a.anthropic_enabled
  form.anthropic_base_url = a.anthropic_base_url
  form.enabled = a.enabled
  formError.value = ''
  showKey.value = false
  drawerOpen.value = true
}

function closeDrawer() {
  if (saving.value) return
  drawerOpen.value = false
}

function validateURL(label: string, value: string): string | null {
  const v = value.trim()
  if (!v) return t('ra.urlRequired', { label })
  let url: URL
  try {
    url = new URL(v)
  } catch {
    return t('ra.urlInvalid', { label })
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') return t('ra.urlProtocol', { label })
  if (url.search || url.hash) return t('ra.urlQuery', { label })
  return null
}

function validate(): string | null {
  if (!form.name.trim()) return t('va.nameRequired')
  if (!form.api_key.trim()) return t('ra.apiKeyRequired')
  if (!form.openai_enabled && !form.anthropic_enabled) return t('ra.protocolRequired')
  if (form.openai_enabled) {
    const err = validateURL(t('ra.openaiUrl'), form.openai_base_url)
    if (err) return err
  }
  if (form.anthropic_enabled) {
    const err = validateURL(t('ra.anthropicUrl'), form.anthropic_base_url)
    if (err) return err
  }
  return null
}

async function submit() {
  if (saving.value) return
  const v = validate()
  if (v) {
    formError.value = v
    return
  }
  formError.value = ''
  saving.value = true
  const payload = {
    name: form.name.trim(),
    description: form.description.trim(),
    api_key: form.api_key.trim(),
    openai_enabled: form.openai_enabled,
    openai_base_url: form.openai_base_url.trim(),
    anthropic_enabled: form.anthropic_enabled,
    anthropic_base_url: form.anthropic_base_url.trim(),
    enabled: form.enabled,
  }
  const wasEditing = !!editing.value
  try {
    if (editing.value) {
      await api.updateRealAccount(editing.value.id, payload)
      toast.success(t('ra.updated'))
    } else {
      await api.createRealAccount(payload)
      toast.success(t('ra.created'))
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

const busyIds = reactive(new Set<number>())

async function toggleEnabled(a: RealAccount, enabled: boolean) {
  if (busyIds.has(a.id)) return
  busyIds.add(a.id)
  const prev = a.enabled
  a.enabled = enabled
  try {
    const updated = await api.updateRealAccount(a.id, { ...a, enabled })
    a.enabled = updated.enabled
    toast.success(enabled ? t('ra.enabledToast', { name: a.name }) : t('ra.disabledToast', { name: a.name }))
  } catch (e) {
    a.enabled = prev
    toast.error(e instanceof ApiError ? e.message : t('common.updateStatusFailed'))
  } finally {
    busyIds.delete(a.id)
  }
}

async function remove(a: RealAccount) {
  const ok = await confirmDialog({
    title: t('ra.deleteTitle'),
    message: t('ra.deleteConfirm', { name: a.name, n: a.model_count }),
    confirmText: t('va.deleteConfirmBtn'),
    danger: true,
  })
  if (!ok) return
  try {
    await api.deleteRealAccount(a.id)
    toast.success(t('ra.deleted', { name: a.name }))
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

.ra-table td,
.ra-table th {
  padding-left: 12px;
  padding-right: 12px;
}
.ra-table th:first-child,
.ra-table td:first-child {
  padding-left: 20px;
}
.ra-table th:last-child,
.ra-table td:last-child {
  padding-right: 16px;
}

.desc-cell {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.proto-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.proto-row {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}
.proto-url {
  font-size: 11.5px;
  color: var(--ink-2);
  max-width: 165px;
}
.proto-off {
  font-size: 12px;
  color: var(--muted);
}

.key-cell {
  display: inline-flex;
  align-items: center;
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

.proto-block {
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  background: var(--surface);
  transition: background-color 0.16s ease;
}
.proto-block.disabled {
  background: var(--surface-muted);
}
.proto-head-left {
  display: flex;
  align-items: flex-start;
  gap: 11px;
}
.proto-head-left > :first-child {
  margin-top: 2px;
}
.proto-title {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
  font-size: 13.5px;
  font-weight: 650;
  margin-bottom: 3px;
}
.proto-title .code {
  font-size: 11.5px;
  font-weight: 500;
}
.url-preview {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  background: var(--surface-muted);
  border: 1px dashed var(--border-strong);
  border-radius: 8px;
  font-size: 11.5px;
  color: var(--muted);
  flex-wrap: wrap;
}
.url-preview code {
  color: var(--ink);
  font-size: 12px;
  word-break: break-all;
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
</style>
