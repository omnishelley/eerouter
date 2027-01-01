<template>
  <div v-if="total > 0" class="pager">
    <span class="num">{{ t('common.pagerRange', { start, end, total: total.toLocaleString() }) }}</span>
    <div class="pager-controls">
      <button class="btn btn-ghost btn-icon btn-sm" type="button" :aria-label="t('common.prevPage')" :disabled="page <= 1" @click="go(page - 1)">
        <ChevronLeft :size="16" />
      </button>
      <span class="pager-page num">{{ page }} / {{ pages }}</span>
      <button class="btn btn-ghost btn-icon btn-sm" type="button" :aria-label="t('common.nextPage')" :disabled="page >= pages" @click="go(page + 1)">
        <ChevronRight :size="16" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { t } from '@/i18n'

const props = defineProps<{ page: number; pageSize: number; total: number }>()
const emit = defineEmits<{ 'update:page': [page: number] }>()

const pages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const start = computed(() => (props.total === 0 ? 0 : (props.page - 1) * props.pageSize + 1))
const end = computed(() => Math.min(props.total, props.page * props.pageSize))

function go(p: number) {
  if (p < 1 || p > pages.value || p === props.page) return
  emit('update:page', p)
}
</script>
