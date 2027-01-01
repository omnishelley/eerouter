<template>
  <AppModal
    :open="confirmState.open"
    :title="confirmState.options.title"
    size="sm"
    layer="confirm"
    :close-on-backdrop="true"
    @close="settleConfirm(false)"
  >
    <p class="confirm-msg">{{ confirmState.options.message }}</p>
    <template #footer>
      <button class="btn btn-secondary" type="button" @click="settleConfirm(false)">
        {{ confirmState.options.cancelText || t('common.cancel') }}
      </button>
      <button
        class="btn"
        :class="confirmState.options.danger === false ? 'btn-primary' : 'btn-danger'"
        type="button"
        @click="settleConfirm(true)"
      >
        {{ confirmState.options.confirmText || t('common.confirm') }}
      </button>
    </template>
  </AppModal>
</template>

<script setup lang="ts">
import AppModal from './AppModal.vue'
import { confirmState, settleConfirm } from '@/composables/confirm'
import { t } from '@/i18n'
</script>

<style scoped>
.confirm-msg {
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--ink-2);
  white-space: pre-line;
}
</style>
