<template>
  <label class="lang-switcher" :class="variant">
    <Globe :size="15" aria-hidden="true" />
    <span class="sr-only">{{ t('common.language') }}</span>
    <select
      class="lang-select"
      :value="locale"
      :aria-label="t('common.language')"
      @change="onChange"
    >
      <option v-for="item in localeOptions" :key="item.code" :value="item.code">
        {{ item.label }}
      </option>
    </select>
    <ChevronDown :size="13" class="lang-caret" aria-hidden="true" />
  </label>
</template>

<script setup lang="ts">
import { ChevronDown, Globe } from 'lucide-vue-next'
import { locale, localeOptions, setLocale, t, type Locale } from '@/i18n'

withDefaults(defineProps<{ variant?: 'light' | 'dark' }>(), { variant: 'light' })

function onChange(event: Event) {
  setLocale((event.target as HTMLSelectElement).value as Locale)
}
</script>

<style scoped>
.lang-switcher {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 8px 0 10px;
  border: 1px solid var(--border-strong);
  border-radius: 9px;
  background: var(--surface);
  color: var(--ink-2);
  font-size: 12.5px;
  font-weight: 600;
  flex: none;
}
.lang-switcher:focus-within {
  box-shadow: var(--ring);
}
.lang-select {
  appearance: none;
  border: none;
  outline: none;
  background: transparent;
  height: 32px;
  padding: 0 18px 0 2px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--ink);
  cursor: pointer;
}
.lang-caret {
  position: absolute;
  right: 9px;
  pointer-events: none;
  color: var(--muted);
}
.lang-switcher.dark {
  background: var(--sidebar-2);
  border-color: var(--sidebar-border);
  color: var(--sidebar-muted);
}
.lang-switcher.dark .lang-select {
  color: var(--sidebar-ink);
}
.lang-switcher.dark .lang-select option {
  color: #111;
  background: #fff;
}
.lang-switcher.dark .lang-caret {
  color: var(--sidebar-muted);
}
[dir='rtl'] .lang-caret {
  right: auto;
  left: 9px;
}
[dir='rtl'] .lang-select {
  padding: 0 2px 0 18px;
}
</style>
