import { reactive } from 'vue'

export type ToastKind = 'success' | 'error' | 'info'

export interface ToastItem {
  id: number
  kind: ToastKind
  message: string
}

const state = reactive<{ items: ToastItem[] }>({ items: [] })
let seq = 0

function push(kind: ToastKind, message: string) {
  const id = ++seq
  state.items.push({ id, kind, message })
  if (state.items.length > 4) state.items.shift()
  window.setTimeout(() => dismiss(id), kind === 'error' ? 5600 : 3600)
}

function dismiss(id: number) {
  const idx = state.items.findIndex((t) => t.id === id)
  if (idx >= 0) state.items.splice(idx, 1)
}

export function useToast() {
  return {
    items: state.items,
    dismiss,
    success: (msg: string) => push('success', msg),
    error: (msg: string) => push('error', msg),
    info: (msg: string) => push('info', msg),
  }
}
