<template>
  <button
    type="button"
    class="btn btn-ghost btn-icon"
    :class="{ 'btn-sm': small }"
    :title="copied ? t('common.copied') : (title || t('common.copy'))"
    :aria-label="title || t('common.copy')"
    @click.stop="copy"
  >
    <Check v-if="copied" :size="small ? 14 : 16" class="ok" />
    <Copy v-else :size="small ? 14 : 16" />
  </button>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'
import { t } from '@/i18n'

const props = withDefaults(defineProps<{ value: string; title?: string; small?: boolean }>(), {
  title: '',
  small: false,
})
const copied = ref(false)
let timer: number | undefined

async function copy() {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(props.value)
    } else {
      const ta = document.createElement('textarea')
      ta.value = props.value
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    copied.value = true
    window.clearTimeout(timer)
    timer = window.setTimeout(() => (copied.value = false), 1600)
  } catch {
    copied.value = false
  }
}

onBeforeUnmount(() => window.clearTimeout(timer))
</script>

<style scoped>
.ok {
  color: var(--green-ink);
}
</style>
