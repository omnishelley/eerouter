<template>
  <div class="viewer">
    <div class="viewer-bar">
      <span class="viewer-label">{{ label }}</span>
      <CopyButton v-if="content" :value="content" :title="t('common.copyContent')" small />
    </div>
    <pre v-if="content" class="code-light">{{ display }}</pre>
    <div v-else class="viewer-empty">{{ emptyText || t('common.noContent') }}</div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CopyButton from './CopyButton.vue'
import { t } from '@/i18n'

const props = withDefaults(
  defineProps<{
    label: string
    content: string
    lang?: 'json' | 'sse' | 'raw'
    emptyText?: string
    truncated?: boolean
  }>(),
  { lang: 'json', truncated: false },
)

const display = computed(() => {
  const raw = props.content
  if (raw === '') return ''
  if (props.lang === 'sse') return raw
  if (props.lang === 'json') {
    try {
      return JSON.stringify(JSON.parse(raw), null, 2)
    } catch {
      return raw
    }
  }
  return raw
})
</script>

<style scoped>
.viewer {
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
  background: var(--surface);
}

.viewer-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 8px 6px 14px;
  background: var(--surface-muted);
  border-bottom: 1px solid var(--border);
}

.viewer-label {
  font-size: 12px;
  font-weight: 650;
  color: var(--ink-2);
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.viewer .code-light {
  border: none;
  border-radius: 0;
  background: var(--surface);
  max-height: 380px;
}

.viewer-empty {
  padding: 26px 16px;
  text-align: center;
  font-size: 12.5px;
  color: var(--muted);
}
</style>
