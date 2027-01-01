import { reactive } from 'vue'
import { api, resetAppMode } from '@/api'

interface AuthState {
  user: { username: string } | null
  checked: boolean
}

export const authState = reactive<AuthState>({ user: null, checked: false })

export async function checkAuth(force = false): Promise<boolean> {
  if (authState.checked && !force) return !!authState.user
  try {
    authState.user = await api.me()
  } catch {
    authState.user = null
  }
  authState.checked = true
  return !!authState.user
}

export function setAuthUser(user: { username: string } | null) {
  authState.user = user
  authState.checked = true
}

export async function logout() {
  try {
    await api.logout()
  } catch {
    // ignore network errors on logout; clear local state regardless
  }
  setAuthUser(null)
  resetAppMode()
}
