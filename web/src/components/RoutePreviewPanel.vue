<template>
  <section class="card preview-card">
    <div class="card-head">
      <div>
        <h2 class="card-title">{{ t('preview.title') }}</h2>
        <p class="card-sub">{{ t('preview.subtitle') }}</p>
      </div>
      <button class="btn btn-secondary btn-sm" type="button" :disabled="loading" @click="runPreview">
        <span v-if="loading" class="spinner" />
        <Play v-else :size="13" />
        {{ t('preview.run') }}
      </button>
    </div>

    <div class="card-body preview-body">
      <div v-if="dirty" class="banner banner-accent dirty-banner">
        <Info :size="15" />
        <div class="grow">
          <div>{{ t('preview.dirty') }}</div>
        </div>
        <button class="btn btn-primary btn-sm" type="button" :disabled="saving" @click="emit('save')">
          <span v-if="saving" class="spinner" />
          {{ t('preview.saveAndPreview') }}
        </button>
      </div>

      <!-- simulation context -->
      <div class="pv-grid">
        <div class="field">
          <span class="label">{{ t('preview.protocol') }}</span>
          <div class="segmented pv-seg" role="group" :aria-label="t('preview.protocolAria')">
            <button type="button" :class="{ active: protocol === 'openai' }" @click="protocol = 'openai'">OpenAI</button>
            <button type="button" :class="{ active: protocol === 'anthropic' }" @click="protocol = 'anthropic'">Anthropic</button>
          </div>
        </div>
        <div class="field">
          <label class="label" for="pv-tokens">{{ t('preview.tokens') }}</label>
          <input id="pv-tokens" v-model="tokens" class="input input-sm num" type="number" min="0" step="100" inputmode="numeric" />
        </div>
      </div>
      <div class="pv-presets">
        <span class="muted">{{ t('preview.quickFill') }}</span>
        <button v-for="p in tokenPresets" :key="p.value" type="button" class="preset" :class="{ active: Number(tokens) === p.value }" @click="tokens = String(p.value)">{{ p.label }}</button>
      </div>

      <div class="pv-checks">
        <label class="checkbox"><input v-model="stream" type="checkbox" /><span>{{ t('preview.stream') }}</span></label>
        <label class="checkbox"><input v-model="hasTools" type="checkbox" /><span>{{ t('preview.tools') }}</span></label>
        <label class="checkbox"><input v-model="hasImages" type="checkbox" /><span>{{ t('preview.images') }}</span></label>
      </div>

      <div class="pv-headers">
        <div class="row-between">
          <span class="label">{{ t('preview.headers') }} <span class="optional">{{ t('preview.headersHint') }}</span></span>
          <button v-if="headers.length < 4" class="link add-header" type="button" @click="headers.push({ key: '', value: '' })">
            <Plus :size="13" /> {{ t('preview.addHeader') }}
          </button>
        </div>
        <div v-for="(h, i) in headers" :key="i" class="header-row">
          <input v-model="h.key" class="input input-sm input-mono" type="text" placeholder="x-route" :aria-label="t('preview.headerName')" spellcheck="false" />
          <input v-model="h.value" class="input input-sm input-mono" type="text" placeholder="fast" :aria-label="t('preview.headerValue')" spellcheck="false" />
          <button class="btn btn-ghost btn-icon btn-sm" type="button" :aria-label="t('preview.removeHeader')" :title="t('preview.removeHeader')" @click="headers.splice(i, 1)">
            <X :size="14" />
          </button>
        </div>
      </div>

      <details class="pv-more">
        <summary>{{ t('preview.moreContext') }}</summary>
        <div class="pv-more-grid">
          <div class="field">
            <label class="label" for="pv-user">{{ t('preview.user') }}</label>
            <input id="pv-user" v-model="user" class="input input-sm" type="text" :placeholder="t('preview.userPlaceholder')" />
          </div>
          <div class="field">
            <label class="label" for="pv-msgs">{{ t('preview.messageCount') }}</label>
            <input id="pv-msgs" v-model="messageCount" class="input input-sm num" type="number" min="0" step="1" inputmode="numeric" />
          </div>
          <div class="field">
            <label class="label" for="pv-maxout">{{ t('preview.maxOutput') }}</label>
            <input id="pv-maxout" v-model="maxOutputTokens" class="input input-sm num" type="number" min="0" step="1" inputmode="numeric" />
          </div>
        </div>
      </details>

      <hr class="divider" />

      <!-- result -->
      <div v-if="error" class="banner banner-danger" role="alert">
        <AlertCircle :size="15" />
        <span>{{ error }}</span>
      </div>

      <div v-if="loading && !result" class="pv-skeleton">
        <div class="skeleton" style="width: 60%; height: 14px" />
        <div class="skeleton" style="height: 56px" />
        <div class="skeleton" style="height: 56px" />
      </div>

      <div v-else-if="result" class="pv-result" :class="{ refreshing: loading }">
        <div class="pv-matched">
          <template v-if="result.routing_mode === 'rules'">
            <span v-if="result.matched_rule_id" class="badge badge-accent matched-badge">
              <Sparkles :size="12" /> {{ t('preview.matchedRule', { name: result.matched_rule_name || result.matched_rule_id }) }}
            </span>
            <span v-else class="badge badge-neutral">{{ t('preview.noRuleMatched') }}</span>
            <span class="pv-mode-text">{{ modeSummary(result) }}</span>
          </template>
          <template v-else>
            <span class="badge badge-neutral">{{ t('preview.presetMode') }}</span>
            <span class="pv-mode-text">{{ strategyLabel(result.routing_strategy) }}</span>
          </template>
        </div>

        <ol v-if="result.candidates.length" class="cand-list">
          <li v-for="(cand, idx) in result.candidates" :key="cand.id" class="cand" :class="{ first: idx === 0 }">
            <span class="cand-idx num">{{ idx + 1 }}</span>
            <div class="grow cand-main">
              <div class="row-between">
                <span class="cand-account truncate" :title="cand.real_account_name">{{ cand.real_account_name }}</span>
                <span v-if="idx === 0" class="badge badge-accent cand-first-badge">{{ t('preview.firstChoice') }}</span>
              </div>
              <div class="cand-model mono truncate" :title="cand.model_id">{{ cand.model_id }}</div>
              <div class="cand-meta">
                <span>{{ t('preview.targetNo', { id: cand.id }) }}</span>
                <span>{{ t('preview.priorityValue', { n: cand.priority }) }}</span>
                <span>{{ t('preview.weightValue', { n: cand.weight }) }}</span>
              </div>
            </div>
          </li>
        </ol>
        <div v-else class="pv-empty">
          <AlertTriangle :size="20" />
          <div class="pv-empty-title">{{ t('preview.noCandidates') }}</div>
          <p>{{ t('preview.noCandidatesHint') }}</p>
        </div>

        <details v-if="result.skipped.length" class="pv-skipped">
          <summary>{{ t('preview.skipped', { n: result.skipped.length }) }}</summary>
          <ul>
            <li v-for="s in result.skipped" :key="s.target_id">
              <span class="mono truncate">{{ s.real_account_name }} / {{ s.real_model_id }}</span>
              <span class="skip-reason">{{ translateSkipReason(s.reason) }}</span>
            </li>
          </ul>
        </details>

        <p class="pv-foot">
          <Info :size="13" />
          {{ t('preview.foot') }}
        </p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { AlertCircle, AlertTriangle, Info, Play, Plus, Sparkles, X } from 'lucide-vue-next'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { RoutePreviewResponse } from '@/api/types'
import { t } from '@/i18n'
import { strategyLabel } from '@/utils/format'

const props = withDefaults(defineProps<{ modelId: number; dirty: boolean; stamp: number; saving?: boolean }>(), {
  saving: false,
})
const emit = defineEmits<{ save: [] }>()

const protocol = ref<'openai' | 'anthropic'>('openai')
const tokens = ref('1000')
const stream = ref(false)
const hasTools = ref(false)
const hasImages = ref(false)
const user = ref('')
const messageCount = ref('')
const maxOutputTokens = ref('')
const headers = ref<Array<{ key: string; value: string }>>([])

const tokenPresets = [
  { label: '1K', value: 1000 },
  { label: '64K', value: 64000 },
  { label: '128K', value: 128000 },
  { label: '200K', value: 200000 },
]

const loading = ref(false)
const result = ref<RoutePreviewResponse | null>(null)
const error = ref('')
let runSeq = 0
let debounceTimer: number | undefined

const SKIP_REASON_KEYS: Record<string, string> = {
  '映射已停用': 'preview.skipDisabledTarget',
  '真实模型已停用': 'preview.skipDisabledRealModel',
  '真实账户已停用': 'preview.skipDisabledRealAccount',
  '真实账户未启用 OpenAI 格式或未配置 BaseURL': 'preview.skipOpenAI',
  '真实账户未启用 Anthropic 格式或未配置 BaseURL': 'preview.skipAnthropic',
}

function translateSkipReason(reason: string): string {
  const key = SKIP_REASON_KEYS[reason]
  return key ? t(key) : reason
}

function modeSummary(res: RoutePreviewResponse): string {
  const strategy = strategyLabel(res.routing_strategy)
  if (res.routing_mode !== 'rules') return strategy
  if (res.matched_rule_id) {
    return res.rule_fallback
      ? t('preview.modeMatchedFallback', { strategy })
      : t('preview.modeMatchedNoFallback', { strategy })
  }
  return t('preview.modeAll', { strategy })
}

function toInt(raw: string): number {
  const n = Number(raw)
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : 0
}

async function runPreview() {
  if (!props.modelId) return
  const my = ++runSeq
  loading.value = true
  error.value = ''
  const hdrs: Record<string, string> = {}
  for (const h of headers.value) {
    if (h.key.trim()) hdrs[h.key.trim()] = h.value.trim()
  }
  try {
    const res = await api.previewRoute(props.modelId, {
      protocol: protocol.value,
      tokens: toInt(tokens.value),
      max_output_tokens: toInt(maxOutputTokens.value),
      stream: stream.value,
      has_tools: hasTools.value,
      has_images: hasImages.value,
      message_count: toInt(messageCount.value),
      user: user.value.trim(),
      headers: hdrs,
    })
    if (my !== runSeq) return
    result.value = res
  } catch (e) {
    if (my !== runSeq) return
    error.value = e instanceof ApiError ? e.message : t('preview.failed')
  } finally {
    if (my === runSeq) loading.value = false
  }
}

function schedulePreview() {
  window.clearTimeout(debounceTimer)
  debounceTimer = window.setTimeout(runPreview, 320)
}

watch(
  [protocol, tokens, stream, hasTools, hasImages, user, messageCount, maxOutputTokens, headers],
  schedulePreview,
  { deep: true },
)
watch(
  () => props.modelId,
  () => {
    result.value = null
    runPreview()
  },
)
watch(
  () => props.stamp,
  () => runPreview(),
)

onMounted(runPreview)
onBeforeUnmount(() => window.clearTimeout(debounceTimer))
</script>

<style scoped>
.preview-card {
  min-width: 0;
}
.preview-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-top: 16px;
}
.dirty-banner {
  align-items: center;
  padding: 10px 12px;
  font-size: 12.5px;
  line-height: 1.55;
  flex-wrap: wrap;
  gap: 8px;
}
.dirty-banner > svg {
  margin-top: 0;
}
.pv-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
  gap: 10px;
}
.pv-seg {
  display: flex;
  width: 100%;
}
.pv-seg button {
  flex: 1;
}
.pv-presets {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  margin-top: -6px;
  font-size: 11.5px;
}
.preset {
  border: 1px solid var(--border);
  background: var(--surface-muted);
  color: var(--ink-2);
  font-size: 11.5px;
  font-weight: 600;
  border-radius: 999px;
  padding: 1px 8px;
  line-height: 1.5;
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
.pv-checks {
  display: flex;
  align-items: center;
  gap: 8px 18px;
  flex-wrap: wrap;
  padding-top: 2px;
}
.pv-checks .checkbox {
  font-size: 13px;
  align-items: center;
}
.pv-headers {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.add-header {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 12px;
  font-weight: 600;
}
.header-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
.pv-more {
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-muted);
  padding: 0 11px;
}
.pv-more summary {
  cursor: pointer;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--ink-2);
  padding: 9px 0;
  list-style-position: inside;
  user-select: none;
}
.pv-more-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 0.8fr) minmax(0, 1fr);
  gap: 8px;
  padding-bottom: 12px;
}
.pv-more-grid .label {
  font-size: 11.5px;
}

.pv-skeleton {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.pv-skeleton .skeleton {
  height: 54px;
  border-radius: 10px;
}
.pv-result {
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: opacity 0.15s ease;
}
.pv-result.refreshing {
  opacity: 0.6;
}
.pv-matched {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.matched-badge {
  gap: 4px;
}
.pv-mode-text {
  font-size: 12px;
  color: var(--muted);
}
.cand-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.cand {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 11px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface);
}
.cand.first {
  background: var(--brand-soft);
  border-color: var(--brand-line);
}
.cand-idx {
  width: 22px;
  height: 22px;
  border-radius: 7px;
  background: var(--surface-strong);
  color: var(--ink-2);
  display: grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 650;
  flex: none;
  margin-top: 1px;
}
.cand.first .cand-idx {
  background: var(--brand);
  color: var(--brand-ink);
}
.cand-main {
  min-width: 0;
}
.cand-account {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--ink-2);
}
.cand-model {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--ink);
  margin-top: 1px;
}
.cand-meta {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 4px;
  font-size: 11.5px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.cand-first-badge {
  padding: 1px 7px;
  font-size: 10.5px;
  flex: none;
}
.pv-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 6px;
  padding: 22px 12px;
  border: 1px dashed var(--border-strong);
  border-radius: 11px;
  color: var(--muted);
  font-size: 12.5px;
  line-height: 1.65;
}
.pv-empty-title {
  font-weight: 650;
  color: var(--ink);
  font-size: 13px;
}
.pv-skipped {
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0 11px;
  background: var(--surface-muted);
}
.pv-skipped summary {
  cursor: pointer;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-2);
  padding: 8px 0;
  list-style-position: inside;
}
.pv-skipped ul {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-bottom: 10px;
}
.pv-skipped li {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  font-size: 11.5px;
  color: var(--ink-2);
}
.pv-skipped .mono {
  min-width: 0;
  font-size: 11.5px;
}
.skip-reason {
  flex: none;
  color: var(--muted);
  text-align: right;
  max-width: 55%;
  line-height: 1.45;
}
.pv-foot {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  font-size: 11.5px;
  line-height: 1.65;
  color: var(--muted);
}
.pv-foot svg {
  flex: none;
  margin-top: 2px;
}

@media (max-width: 520px) {
  .pv-more-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
