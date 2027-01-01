<template>
  <Teleport to="body">
    <div class="toast-host" aria-live="polite">
      <TransitionGroup name="toast">
        <div v-for="item in toast.items" :key="item.id" class="toast" :class="item.kind">
          <CheckCircle2 v-if="item.kind === 'success'" :size="17" />
          <AlertCircle v-else-if="item.kind === 'error'" :size="17" />
          <Info v-else :size="17" />
          <span class="toast-msg">{{ item.message }}</span>
          <button class="toast-x" type="button" :aria-label="t('common.closeToast')" @click="toast.dismiss(item.id)">
            <X :size="14" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { AlertCircle, CheckCircle2, Info, X } from 'lucide-vue-next'
import { useToast } from '@/composables/toast'
import { t } from '@/i18n'

const toast = useToast()
</script>

<style scoped>
.toast-host {
  position: fixed;
  right: 20px;
  bottom: 20px;
  z-index: var(--z-toast);
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: flex-end;
  pointer-events: none;
  max-width: min(420px, calc(100vw - 32px));
}

.toast {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 11px 12px 11px 14px;
  border-radius: 12px;
  background: oklch(0.225 0.024 165);
  color: oklch(0.95 0.01 150);
  box-shadow: var(--shadow-pop);
  font-size: 13px;
  line-height: 1.5;
  max-width: 100%;
}

.toast svg {
  flex: none;
  margin-top: 1px;
}

.toast.success > svg:first-child {
  color: var(--brand);
}

.toast.error > svg:first-child {
  color: oklch(0.78 0.15 27);
}

.toast.info > svg:first-child {
  color: oklch(0.8 0.1 240);
}

.toast-msg {
  min-width: 0;
  word-break: break-word;
}

.toast-x {
  flex: none;
  border: none;
  background: transparent;
  color: oklch(0.75 0.015 155);
  padding: 2px;
  border-radius: 5px;
  display: grid;
  place-items: center;
  margin-top: 2px;
}

.toast-x:hover {
  background: oklch(0.32 0.025 165);
  color: #fff;
}

.toast-enter-active,
.toast-leave-active {
  transition:
    opacity 0.2s ease,
    transform 0.24s var(--ease-out);
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
.toast-move {
  transition: transform 0.2s var(--ease-out);
}
</style>
