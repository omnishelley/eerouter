<template>
  <button
    type="button"
    class="switch"
    role="switch"
    :aria-checked="modelValue"
    :aria-label="label"
    :disabled="disabled"
    :class="{ on: modelValue }"
    @click="emit('update:modelValue', !modelValue)"
  >
    <span class="knob" />
  </button>
</template>

<script setup lang="ts">
defineProps<{ modelValue: boolean; disabled?: boolean; label?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
</script>

<style scoped>
.switch {
  position: relative;
  width: 36px;
  height: 21px;
  flex: none;
  padding: 0;
  border-radius: 999px;
  border: 1px solid var(--border-strong);
  background: var(--surface-strong);
  transition:
    background-color 0.18s ease,
    border-color 0.18s ease;
}

.switch .knob {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 15px;
  height: 15px;
  border-radius: 50%;
  background: var(--surface);
  box-shadow: 0 1px 2px oklch(0.2 0.02 160 / 0.25);
  transition: transform 0.2s var(--ease-out);
}

.switch.on {
  background: var(--brand);
  border-color: var(--brand-strong);
}

.switch.on .knob {
  transform: translateX(15px);
  background: var(--brand-ink);
}

.switch:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.switch:focus-visible {
  box-shadow: var(--ring);
}
</style>
