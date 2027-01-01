<template>
  <header class="page-header">
    <div class="grow">
      <div v-if="back" class="back-row">
        <RouterLink :to="back" class="back-link">
          <ArrowLeft :size="15" />
          {{ backLabel }}
        </RouterLink>
      </div>
      <h1 class="page-title">{{ title }}</h1>
      <p v-if="description" class="page-desc">{{ description }}</p>
    </div>
    <div v-if="$slots.actions" class="page-actions">
      <slot name="actions" />
    </div>
  </header>
</template>

<script setup lang="ts">
import { ArrowLeft } from 'lucide-vue-next'

defineProps<{ title: string; description?: string; back?: string; backLabel?: string }>()
</script>

<style scoped>
.back-row {
  margin-bottom: 10px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--muted);
  border-radius: 6px;
  padding: 2px 6px 2px 2px;
  margin-left: -2px;
  transition: color 0.15s ease;
}

.back-link:hover {
  color: var(--ink);
}
</style>
