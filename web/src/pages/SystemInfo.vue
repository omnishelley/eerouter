<template>
  <div class="page">
    <PageHeader
      :title="t('route.system')"
      :description="t('sys.desc')"
    >
      <template #actions>
        <button class="btn btn-secondary" type="button" :disabled="loading" @click="load">
          <RefreshCw :size="15" :class="{ spin: loading }" />
          {{ t('common.refresh') }}
        </button>
      </template>
    </PageHeader>

    <div v-if="error" class="banner banner-danger" role="alert">
      <AlertCircle :size="16" />
      <span class="grow">{{ error }}</span>
      <button class="btn btn-secondary btn-sm" type="button" @click="load">{{ t('common.retry') }}</button>
    </div>

    <!-- endpoints -->
    <section class="card">
      <div class="card-head">
        <div>
          <h2 class="card-title">{{ t('va.endpointsTitle') }}</h2>
          <p class="card-sub">{{ t('sys.endpointsDescPrefix') }} <code class="code">server.public_base_url</code>{{ t('sys.endpointsDescMid') }} <code class="code">auto</code>{{ t('sys.endpointsDescSuffix') }}</p>
        </div>
      </div>
      <div class="card-body">
        <div v-if="info" class="endpoint-grid">
          <div class="endpoint">
            <div class="endpoint-top">
              <span class="badge badge-info">OpenAI · Chat Completions</span>
              <span class="endpoint-path mono">POST {{ info.openai_endpoint }}</span>
            </div>
            <div class="endpoint-label">{{ t('ra.openaiUrl') }}</div>
            <div class="endpoint-url">
              <code class="mono truncate" :title="info.openai_base_url">{{ info.openai_base_url }}</code>
              <CopyButton :value="info.openai_base_url" :title="t('va.copyOpenAI')" small />
            </div>
            <div class="endpoint-full">
              <span>{{ t('sys.fullUrl') }}</span>
              <code class="mono">{{ info.openai_base_url }}{{ info.openai_endpoint }}</code>
              <CopyButton :value="info.openai_base_url + info.openai_endpoint" :title="t('sys.copyFullUrl')" small />
            </div>
          </div>
          <div class="endpoint">
            <div class="endpoint-top">
              <span class="badge badge-warning">Anthropic · Messages</span>
              <span class="endpoint-path mono">POST {{ info.anthropic_endpoint }}</span>
            </div>
            <div class="endpoint-label">{{ t('ra.anthropicUrl') }}</div>
            <div class="endpoint-url">
              <code class="mono truncate" :title="info.anthropic_base_url">{{ info.anthropic_base_url }}</code>
              <CopyButton :value="info.anthropic_base_url" :title="t('va.copyAnthropic')" small />
            </div>
            <div class="endpoint-full">
              <span>{{ t('sys.fullUrl') }}</span>
              <code class="mono">{{ info.anthropic_base_url }}{{ info.anthropic_endpoint }}</code>
              <CopyButton :value="info.anthropic_base_url + info.anthropic_endpoint" :title="t('sys.copyFullUrl')" small />
            </div>
          </div>
        </div>
        <div v-else class="skeleton" style="height: 150px; border-radius: 12px" />
      </div>
    </section>

    <div class="sys-grid">
      <!-- runtime status -->
      <section class="card">
        <div class="card-head">
          <div>
            <h2 class="card-title">{{ t('sys.statusTitle') }}</h2>
            <p class="card-sub">{{ t('sys.statusDesc') }}</p>
          </div>
          <span v-if="health" class="badge" :class="health.status === 'ok' ? 'badge-success' : 'badge-danger'">
            <i class="dot" />{{ health.status === 'ok' ? t('sys.healthy') : t('sys.degraded') }}
          </span>
        </div>
        <div class="card-body status-body">
          <template v-if="info?.mode === 'lite'">
            <div class="status-row">
              <span class="status-icon" :class="{ bad: health && !health.sqlite }"><Database :size="17" /></span>
              <div class="grow">
                <div class="status-name">SQLite <span class="status-sub">lite</span></div>
                <div class="status-detail mono">{{ info?.sqlite_path || info?.database || '—' }}</div>
              </div>
              <span v-if="health" class="badge" :class="health.sqlite ? 'badge-success' : 'badge-danger'"><i class="dot" />{{ health.sqlite ? t('sys.connected') : t('sys.connectFailed') }}</span>
              <span v-else class="skeleton" style="width: 70px; height: 22px; border-radius: 999px" />
            </div>
          </template>
          <template v-else>
            <div class="status-row">
              <span class="status-icon" :class="{ bad: health && !health.mysql }"><Database :size="17" /></span>
              <div class="grow">
                <div class="status-name">MySQL <span class="status-sub">{{ t('sys.mysqlSub') }}</span></div>
                <div class="status-detail mono">{{ info?.mysql_addr || '—' }} / {{ info?.database || '—' }}</div>
              </div>
              <span v-if="health" class="badge" :class="health.mysql ? 'badge-success' : 'badge-danger'"><i class="dot" />{{ health.mysql ? t('sys.connected') : t('sys.connectFailed') }}</span>
              <span v-else class="skeleton" style="width: 70px; height: 22px; border-radius: 999px" />
            </div>
            <div class="status-row">
              <span class="status-icon" :class="{ bad: health && !health.redis }"><Zap :size="17" /></span>
              <div class="grow">
                <div class="status-name">Redis <span class="status-sub">{{ t('sys.redisSub') }}</span></div>
                <div class="status-detail mono">{{ info?.redis_addr || '—' }} / DB {{ info?.redis_db ?? '—' }}</div>
              </div>
              <span v-if="health" class="badge" :class="health.redis ? 'badge-success' : 'badge-danger'"><i class="dot" />{{ health.redis ? t('sys.connected') : t('sys.connectFailed') }}</span>
              <span v-else class="skeleton" style="width: 70px; height: 22px; border-radius: 999px" />
            </div>
          </template>
          <div class="status-row">
            <span class="status-icon"><KeyRound :size="17" /></span>
            <div class="grow">
              <div class="status-name">{{ t('sys.keyRuleTitle') }}</div>
              <div class="status-detail">{{ t('sys.keyRulePrefix') }} <span class="mono">{{ info?.key_prefix || 'ee-' }}</span> {{ t('sys.keyRuleSuffix') }}</div>
            </div>
          </div>
          <div class="status-row">
            <span class="status-icon"><FileCog :size="17" /></span>
            <div class="grow">
              <div class="status-name">{{ t('sys.configFile') }}</div>
              <div class="status-detail mono break">{{ info?.config_file || 'config.yaml' }}</div>
            </div>
          </div>
          <div class="status-row">
            <span class="status-icon"><Info :size="17" /></span>
            <div class="grow">
              <div class="status-name">{{ t('sys.versionTitle') }}</div>
              <div class="status-detail">eeRouter <span class="mono">v{{ info?.version || health?.version || '0.1.0' }}</span></div>
            </div>
          </div>
        </div>
      </section>

      <!-- quick guide -->
      <section class="card">
        <div class="card-head">
          <div>
            <h2 class="card-title">{{ t('sys.guideTitle') }}</h2>
            <p class="card-sub">{{ t('sys.guideDesc') }}</p>
          </div>
        </div>
        <div class="card-body guide-body">
          <ul class="guide-list">
            <li>
              <span class="guide-no">1</span>
              <div><strong>{{ t('sys.guide1Title') }}</strong>: {{ t('sys.guide1Prefix') }} <code class="code">model</code> {{ t('sys.guide1Suffix') }}</div>
            </li>
            <li>
              <span class="guide-no">2</span>
              <div><strong>{{ t('sys.guide2Title') }}</strong>: {{ t('sys.guide2Prefix') }} <code class="code">/chat/completions</code>{{ t('sys.guide2Mid') }} <code class="code">/v1/messages</code>{{ t('sys.guide2Suffix') }}</div>
            </li>
            <li>
              <span class="guide-no">3</span>
              <div><strong>{{ t('sys.guide3Title') }}</strong>: {{ t('sys.guide3Prefix') }} <code class="code">model</code> {{ t('sys.guide3Suffix') }}</div>
            </li>
            <li>
              <span class="guide-no">4</span>
              <div><strong>{{ t('sys.guide4Title') }}</strong>: {{ t('sys.guide4') }}</div>
            </li>
            <li>
              <span class="guide-no">5</span>
              <div><strong>{{ t('sys.guide5Title') }}</strong>: {{ t('sys.guide5Prefix') }} <code class="code">stream_options.include_usage</code> {{ t('sys.guide5Suffix') }}</div>
            </li>
          </ul>
        </div>
      </section>
    </div>

    <!-- integration examples -->
    <section class="card">
      <div class="card-head">
        <div>
          <h2 class="card-title">{{ t('sys.examplesTitle') }}</h2>
          <p class="card-sub">{{ t('sys.examplesDescPrefix') }} <code class="code">&lt;{{ t('sys.modelIdPlaceholder') }}&gt;</code>{{ t('sys.examplesDescMid') }} <code class="code">$EE_API_KEY</code> {{ t('sys.examplesDescSuffix') }}</p>
        </div>
      </div>
      <div class="card-body examples">
        <div class="example">
          <div class="example-head">
            <span class="badge badge-info">{{ t('sys.openaiFormat') }}</span>
            <CopyButton :value="curlOpenAI" :title="t('sys.copyCurl')" small />
          </div>
          <pre class="code-block">{{ curlOpenAI }}</pre>
          <p class="example-note">{{ t('sys.openaiSdkPrefix') }} <code class="code">base_url</code> {{ t('sys.openaiSdkMid') }} <code class="code">{{ info?.openai_base_url || '…/v1' }}</code>{{ t('sys.sdkMid2') }} <code class="code">api_key</code> {{ t('sys.sdkSuffix') }}</p>
        </div>
        <div class="example">
          <div class="example-head">
            <span class="badge badge-warning">{{ t('sys.anthropicFormat') }}</span>
            <CopyButton :value="curlAnthropic" :title="t('sys.copyCurl')" small />
          </div>
          <pre class="code-block">{{ curlAnthropic }}</pre>
          <p class="example-note">{{ t('sys.anthropicSdkPrefix') }} <code class="code">base_url</code> {{ t('sys.openaiSdkMid') }} <code class="code">{{ info?.anthropic_base_url || '…' }}</code>{{ t('sys.sdkMid2') }} <code class="code">api_key</code> {{ t('sys.sdkSuffix') }}</p>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  AlertCircle,
  Database,
  FileCog,
  Info,
  KeyRound,
  RefreshCw,
  Zap,
} from 'lucide-vue-next'
import PageHeader from '@/components/PageHeader.vue'
import CopyButton from '@/components/CopyButton.vue'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import type { HealthInfo, SystemInfo } from '@/api/types'
import { t } from '@/i18n'

const info = ref<SystemInfo | null>(null)
const health = ref<HealthInfo | null>(null)
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [i, h] = await Promise.all([api.systemInfo(), api.health()])
    info.value = i
    health.value = h
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : t('sys.loadFailed')
  } finally {
    loading.value = false
  }
}

onMounted(load)

const curlOpenAI = computed(() => {
  const url = info.value ? `${info.value.openai_base_url}${info.value.openai_endpoint}` : 'http://localhost:8011/v1/chat/completions'
  return `curl ${url} \\
  -H "Authorization: Bearer $EE_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "${t('sys.modelIdPlaceholder')}",
    "messages": [{"role": "user", "content": "${t('sys.curlPrompt')}"}]
  }'`
})

const curlAnthropic = computed(() => {
  const url = info.value ? `${info.value.anthropic_base_url}${info.value.anthropic_endpoint}` : 'http://localhost:8011/v1/messages'
  return `curl ${url} \\
  -H "x-api-key: $EE_API_KEY" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "${t('sys.modelIdPlaceholder')}",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "${t('sys.curlPrompt')}"}]
  }'`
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

.endpoint-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.endpoint {
  border: 1px solid var(--border);
  border-radius: 13px;
  background: var(--surface-muted);
  padding: 14px;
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
  font-size: 11.5px;
  color: var(--muted);
}
.endpoint-label {
  margin-top: 12px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--muted);
}
.endpoint-url {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 5px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 9px;
  padding: 0 4px 0 11px;
  min-height: 38px;
}
.endpoint-url code {
  flex: 1;
  font-size: 13px;
  font-weight: 600;
}
.endpoint-full {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
  font-size: 11.5px;
  color: var(--muted);
  flex-wrap: wrap;
}
.endpoint-full code {
  color: var(--ink-2);
  font-size: 11.5px;
  word-break: break-all;
}

.sys-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
  align-items: start;
}

.status-body {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding-top: 8px;
  padding-bottom: 12px;
}
.status-row {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 0;
}
.status-row + .status-row {
  border-top: 1px solid var(--border);
}
.status-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--surface-muted);
  border: 1px solid var(--border);
  display: grid;
  place-items: center;
  color: var(--ink-2);
  flex: none;
}
.status-icon.bad {
  background: var(--red-soft);
  border-color: oklch(0.9 0.04 25);
  color: var(--red-ink);
}
.status-name {
  font-size: 13.5px;
  font-weight: 650;
  color: var(--ink);
  line-height: 1.4;
}
.status-sub {
  font-weight: 400;
  font-size: 12px;
  color: var(--muted);
  margin-left: 4px;
}
.status-detail {
  margin-top: 2px;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.55;
}
.status-detail.break {
  word-break: break-all;
}

.guide-body {
  padding-top: 12px;
}
.guide-list {
  display: flex;
  flex-direction: column;
  gap: 11px;
}
.guide-list li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--ink-2);
}
.guide-list strong {
  color: var(--ink);
  font-weight: 650;
}
.guide-list .code {
  font-size: 11.5px;
  padding: 1px 5px;
}
.guide-no {
  width: 21px;
  height: 21px;
  border-radius: 7px;
  background: var(--surface-strong);
  color: var(--ink-2);
  display: grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 650;
  flex: none;
  margin-top: 2px;
}

.examples {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
  padding-top: 14px;
}
.example {
  min-width: 0;
}
.example-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 7px;
}
.example .code-block {
  font-size: 12px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 260px;
}
.example-note {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.65;
  color: var(--muted);
}
.example-note .code {
  font-size: 11.5px;
  padding: 1px 5px;
  white-space: normal;
  overflow-wrap: anywhere;
}

@media (max-width: 1080px) {
  .sys-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 860px) {
  .endpoint-grid,
  .examples {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
