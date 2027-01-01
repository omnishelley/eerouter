<template>
  <Teleport to="body">
    <Transition :name="variant === 'drawer' ? 'drawer' : 'modal'">
      <div v-if="open" class="overlay" :class="[variant, layer]" @mousedown.self="onBackdrop">
        <div
          ref="panel"
          class="panel"
          :class="[variant, 'size-' + size]"
          role="dialog"
          aria-modal="true"
          :aria-label="title"
          tabindex="-1"
        >
          <header class="panel-head">
            <div class="panel-heading">
              <h2 class="panel-title">{{ title }}</h2>
              <p v-if="subtitle" class="panel-sub">{{ subtitle }}</p>
            </div>
            <div class="panel-head-actions">
              <slot name="header-extra" />
              <button class="btn btn-ghost btn-icon" type="button" :aria-label="t('common.close')" :disabled="busy" @click="emit('close')">
                <X :size="18" />
              </button>
            </div>
          </header>
          <div class="panel-body">
            <slot />
          </div>
          <footer v-if="$slots.footer" class="panel-foot">
            <slot name="footer" />
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { t } from '@/i18n'
import { isTopModal, pushModal, removeModal } from '@/composables/modalStack'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    subtitle?: string
    variant?: 'modal' | 'drawer'
    size?: 'sm' | 'md' | 'lg' | 'xl'
    busy?: boolean
    closeOnBackdrop?: boolean
    /** 'confirm' renders above regular modals so nested confirmations are never occluded. */
    layer?: 'modal' | 'confirm'
  }>(),
  { variant: 'modal', size: 'md', busy: false, closeOnBackdrop: true, layer: 'modal' },
)
const emit = defineEmits<{ close: [] }>()

const panel = ref<HTMLElement | null>(null)
const modalId = Symbol('modal')
let lastFocused: HTMLElement | null = null

function onBackdrop() {
  if (props.closeOnBackdrop && !props.busy) emit('close')
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open && !props.busy && isTopModal(modalId)) {
    e.preventDefault()
    emit('close')
  }
}

let prevOverflow = ''
watch(
  () => props.open,
  async (open) => {
    if (open) {
      pushModal(modalId)
      lastFocused = document.activeElement as HTMLElement | null
      prevOverflow = document.body.style.overflow
      document.body.style.overflow = 'hidden'
      window.addEventListener('keydown', onKeydown)
      await nextTick()
      panel.value?.focus({ preventScroll: true })
    } else {
      removeModal(modalId)
      document.body.style.overflow = prevOverflow
      window.removeEventListener('keydown', onKeydown)
      lastFocused?.focus?.({ preventScroll: true })
    }
  },
)

onBeforeUnmount(() => {
  removeModal(modalId)
  window.removeEventListener('keydown', onKeydown)
  if (props.open) document.body.style.overflow = prevOverflow
})
</script>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  background: oklch(0.18 0.02 165 / 0.42);
  display: flex;
  padding: 24px;
}

.overlay.confirm {
  z-index: var(--z-confirm);
}

.overlay.modal {
  align-items: flex-start;
  justify-content: center;
  overflow-y: auto;
  padding-top: 8vh;
}

.overlay.drawer {
  justify-content: flex-end;
  padding: 0;
}

.panel {
  background: var(--surface);
  display: flex;
  flex-direction: column;
  outline: none;
  max-height: 100%;
  min-height: 0;
}

.panel.modal {
  width: 100%;
  border-radius: var(--r-xl);
  box-shadow: var(--shadow-pop), 0 24px 64px oklch(0.18 0.02 165 / 0.2);
  max-height: calc(100vh - 16vh);
  animation: none;
}

.panel.drawer {
  height: 100vh;
  max-height: 100vh;
  box-shadow: -12px 0 40px oklch(0.18 0.02 165 / 0.18);
  border-radius: 0;
}

.size-sm {
  max-width: 440px;
}
.size-md {
  max-width: 580px;
}
.size-lg {
  max-width: 760px;
}
.size-xl {
  max-width: 940px;
}
.panel.drawer.size-md {
  max-width: 520px;
}
.panel.drawer.size-lg {
  max-width: 680px;
}
.panel.drawer.size-xl {
  max-width: 860px;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 20px 24px 16px;
  border-bottom: 1px solid var(--border);
  flex: none;
}

.panel-heading {
  min-width: 0;
}

.panel-title {
  font-size: 16.5px;
  font-weight: 700;
  letter-spacing: -0.015em;
  line-height: 1.35;
}

.panel-sub {
  margin-top: 4px;
  font-size: 12.5px;
  color: var(--muted);
  line-height: 1.55;
}

.panel-head-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: none;
}

.panel-body {
  padding: 20px 24px 24px;
  overflow-y: auto;
  flex: 1;
  min-height: 0;
}

.panel-foot {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 14px 24px;
  border-top: 1px solid var(--border);
  background: var(--surface-muted);
  flex: none;
  border-radius: 0 0 var(--r-xl) var(--r-xl);
}

.panel.drawer .panel-foot {
  border-radius: 0;
}

.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;
}
.modal-enter-active .panel,
.modal-leave-active .panel {
  transition:
    transform 0.24s var(--ease-out),
    opacity 0.2s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}
.modal-enter-from .panel,
.modal-leave-to .panel {
  transform: translateY(8px) scale(0.985);
  opacity: 0;
}

.drawer-enter-active,
.drawer-leave-active {
  transition: opacity 0.22s ease;
}
.drawer-enter-active .panel,
.drawer-leave-active .panel {
  transition: transform 0.28s var(--ease-out);
}
.drawer-enter-from,
.drawer-leave-to {
  opacity: 0;
}
.drawer-enter-from .panel,
.drawer-leave-to .panel {
  transform: translateX(28px);
}

@media (max-width: 640px) {
  .overlay.modal {
    padding: 12px;
    padding-top: 4vh;
  }
  .panel-head,
  .panel-body,
  .panel-foot {
    padding-left: 18px;
    padding-right: 18px;
  }
  .panel.drawer.size-md,
  .panel.drawer.size-lg,
  .panel.drawer.size-xl {
    max-width: 100vw;
  }
}
</style>
