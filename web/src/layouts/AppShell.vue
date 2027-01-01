<template>
  <div class="shell">
    <Transition name="fade">
      <div v-if="mobileOpen" class="nav-backdrop" @click="mobileOpen = false" />
    </Transition>

    <aside class="sidebar" :class="{ open: mobileOpen }">
      <RouterLink to="/" class="brand" @click="mobileOpen = false">
        <span class="brand-mark" aria-hidden="true">ee</span>
        <span class="brand-text">
          <span class="brand-name">eeRouter</span>
          <span class="brand-sub">{{ t('shell.brandSub') }}</span>
        </span>
      </RouterLink>

      <nav class="nav" :aria-label="t('shell.navAria')">
        <div v-for="group in groups" :key="group.titleKey" class="nav-group">
          <div class="nav-label">{{ t(group.titleKey) }}</div>
          <RouterLink
            v-for="item in group.items"
            :key="item.to"
            :to="item.to"
            class="nav-item"
            :class="{ active: isActive(item.to) }"
            :aria-current="isActive(item.to) ? 'page' : undefined"
            @click="mobileOpen = false"
          >
            <component :is="item.icon" :size="18" :stroke-width="1.9" class="nav-icon" />
            <span class="nav-text">{{ t(item.labelKey) }}</span>
            <span v-if="isActive(item.to)" class="nav-dot" aria-hidden="true" />
          </RouterLink>
        </div>
      </nav>

      <div class="sidebar-foot">
        <div class="lang-row"><LanguageSwitcher variant="dark" /></div>
        <div class="health" :class="healthTone">
          <div class="health-top">
            <span class="health-dot" aria-hidden="true" />
            <span class="health-title">{{ healthTitle }}</span>
          </div>
          <div class="health-services">
            <template v-if="isLite">
              <span class="svc"><i :class="{ bad: health && !health.sqlite }" />SQLite</span>
            </template>
            <template v-else>
              <span class="svc"><i :class="{ bad: health && !health.mysql }" />MySQL</span>
              <span class="svc"><i :class="{ bad: health && !health.redis }" />Redis</span>
            </template>
            <span class="health-ver">v{{ health?.version || '0.1.0' }}</span>
          </div>
        </div>

        <div class="user-row">
          <span class="avatar" aria-hidden="true">{{ initial }}</span>
          <div class="user-meta">
            <span class="user-name">{{ authState.user?.username || 'admin' }}</span>
            <span class="user-role">{{ t('shell.admin') }}</span>
          </div>
          <button class="logout-btn" type="button" :title="t('shell.logout')" :aria-label="t('shell.logout')" @click="onLogout">
            <LogOut :size="17" />
          </button>
        </div>
      </div>
    </aside>

    <div class="main">
      <header class="mobile-bar">
        <button class="btn btn-ghost btn-icon" type="button" :aria-label="t('shell.openMenu')" @click="mobileOpen = true">
          <Menu :size="20" />
        </button>
        <div class="mobile-brand">
          <span class="brand-mark small" aria-hidden="true">ee</span>
          <span class="brand-name">eeRouter</span>
        </div>
        <div class="mobile-actions">
          <LanguageSwitcher variant="dark" />
          <span class="avatar small">{{ initial }}</span>
        </div>
      </header>
      <main class="content">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  BarChart3,
  Boxes,
  DatabaseZap,
  LayoutDashboard,
  LogOut,
  Menu,
  Server,
  Settings2,
  ShieldCheck,
  Cpu,
} from 'lucide-vue-next'
import { api } from '@/api'
import type { HealthInfo } from '@/api/types'
import { authState, logout } from '@/composables/auth'
import { useToast } from '@/composables/toast'
import { t } from '@/i18n'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const mobileOpen = ref(false)

const health = ref<HealthInfo | null>(null)
const isLite = computed(() => health.value?.mode === 'lite')

const groups = computed(() => [
  {
    titleKey: 'shell.groupRouting',
    items: [
      { to: '/', labelKey: 'route.dashboard', icon: LayoutDashboard },
      { to: '/virtual-accounts', labelKey: 'route.virtualAccounts', icon: ShieldCheck },
      { to: '/virtual-models', labelKey: 'route.virtualModels', icon: Boxes },
      { to: '/real-accounts', labelKey: 'route.realAccounts', icon: Server },
      { to: '/real-models', labelKey: 'route.realModels', icon: Cpu },
    ],
  },
  {
    titleKey: 'shell.groupObservability',
    items: [
      ...(isLite.value ? [] : [{ to: '/cache', labelKey: 'route.cache', icon: DatabaseZap }]),
      { to: '/usage', labelKey: 'route.usage', icon: BarChart3 },
    ],
  },
  {
    titleKey: 'shell.groupSystem',
    items: [{ to: '/system', labelKey: 'route.system', icon: Settings2 }],
  },
])

function isActive(to: string) {
  if (to === '/') return route.path === '/'
  return route.path === to || route.path.startsWith(to + '/')
}

const initial = computed(() => (authState.user?.username || 'A').slice(0, 1).toUpperCase())

let timer: number | undefined
let pollCount = 0

async function loadHealth() {
  health.value = await api.health()
}

const healthTone = computed(() => {
  if (!health.value) return 'checking'
  return health.value.status === 'ok' ? 'ok' : 'bad'
})
const healthTitle = computed(() => {
  if (!health.value) return t('shell.healthChecking')
  return health.value.status === 'ok' ? t('shell.healthOk') : t('shell.healthBad')
})

onMounted(() => {
  loadHealth()
  timer = window.setInterval(() => {
    pollCount++
    if (pollCount % 3 === 0 && document.visibilityState === 'visible') loadHealth()
  }, 15000)
})
onBeforeUnmount(() => window.clearInterval(timer))

async function onLogout() {
  await logout()
  toast.success(t('shell.loggedOut'))
  router.replace('/login')
}
</script>

<style scoped>
.shell {
  display: flex;
  min-height: 100vh;
}

.sidebar {
  position: sticky;
  top: 0;
  align-self: flex-start;
  width: var(--sidebar-w);
  height: 100vh;
  flex: none;
  display: flex;
  flex-direction: column;
  background: var(--sidebar);
  color: var(--sidebar-ink);
  padding: 20px 14px 14px;
  z-index: var(--z-sticky);
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 4px 8px 18px;
  border-radius: 10px;
}

.brand-mark {
  width: 38px;
  height: 38px;
  border-radius: 11px;
  background: var(--brand);
  color: var(--brand-ink);
  display: grid;
  place-items: center;
  font-weight: 800;
  font-size: 19px;
  letter-spacing: -0.06em;
  line-height: 1;
  padding-right: 2px;
  flex: none;
}

.brand-mark.small {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  font-size: 15px;
}

.brand-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.brand-name {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: oklch(0.97 0.008 150);
  line-height: 1.25;
}

.brand-sub {
  font-size: 11px;
  color: var(--sidebar-muted);
  letter-spacing: 0.01em;
  line-height: 1.5;
}

.nav {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 6px 0 12px;
}

.nav-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.nav-label {
  font-size: 11px;
  font-weight: 600;
  color: var(--sidebar-muted);
  padding: 4px 12px 6px;
  letter-spacing: 0.04em;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 12px;
  border-radius: 10px;
  color: var(--sidebar-muted);
  font-size: 13.5px;
  font-weight: 500;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.nav-item:hover {
  background: var(--sidebar-2);
  color: var(--sidebar-ink);
}

.nav-item.active {
  background: var(--sidebar-3);
  color: oklch(0.98 0.006 150);
  font-weight: 600;
}

.nav-item.active .nav-icon {
  color: var(--brand);
}

.nav-icon {
  flex: none;
}

.nav-text {
  flex: 1;
  min-width: 0;
}

.nav-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--brand);
  flex: none;
}

.sidebar-foot {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-top: 10px;
}

.lang-row {
  display: flex;
  justify-content: flex-start;
  padding: 0 4px;
}

.health {
  border: 1px solid var(--sidebar-border);
  background: var(--sidebar-2);
  border-radius: 12px;
  padding: 11px 12px 10px;
}

.health-top {
  display: flex;
  align-items: center;
  gap: 8px;
}

.health-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--sidebar-muted);
  flex: none;
}

.health.ok .health-dot {
  background: var(--brand);
  box-shadow: 0 0 0 3px oklch(0.86 0.185 122 / 0.18);
}

.health.bad .health-dot {
  background: oklch(0.72 0.17 27);
  box-shadow: 0 0 0 3px oklch(0.65 0.19 27 / 0.22);
}

.health-title {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--sidebar-ink);
}

.health-services {
  display: flex;
  align-items: center;
  gap: 11px;
  margin-top: 7px;
  font-size: 11px;
  color: var(--sidebar-muted);
}

.svc {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.svc i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: oklch(0.78 0.16 150);
}

.svc i.bad {
  background: oklch(0.72 0.17 27);
}

.health-ver {
  margin-left: auto;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.user-row {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 5px 6px 2px;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 10px;
  background: var(--sidebar-3);
  color: var(--brand);
  display: grid;
  place-items: center;
  font-weight: 700;
  font-size: 13px;
  flex: none;
  border: 1px solid var(--sidebar-border);
}

.avatar.small {
  width: 28px;
  height: 28px;
  border-radius: 9px;
  font-size: 12px;
}

.user-meta {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  line-height: 1.35;
}

.user-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--sidebar-ink);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-role {
  font-size: 11px;
  color: var(--sidebar-muted);
}

.logout-btn {
  width: 32px;
  height: 32px;
  flex: none;
  border: none;
  border-radius: 9px;
  background: transparent;
  color: var(--sidebar-muted);
  display: grid;
  place-items: center;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.logout-btn:hover {
  background: var(--sidebar-3);
  color: oklch(0.97 0.01 150);
}

.logout-btn:focus-visible {
  box-shadow: 0 0 0 3px oklch(0.86 0.185 122 / 0.4);
}

.main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.content {
  width: 100%;
  max-width: 1480px;
  margin: 0 auto;
  padding: 30px 34px 48px;
}

.mobile-bar {
  display: none;
}

.nav-backdrop {
  display: none;
}

@media (max-width: 1080px) {
  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    height: 100vh;
    z-index: var(--z-modal);
    transform: translateX(-102%);
    transition: transform 0.26s var(--ease-out);
    box-shadow: 12px 0 36px oklch(0.15 0.02 165 / 0.3);
  }
  .sidebar.open {
    transform: none;
  }
  .nav-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    background: oklch(0.18 0.02 165 / 0.45);
    z-index: var(--z-backdrop);
  }
  .mobile-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.mobile-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: 56px;
    padding: 0 14px;
    background: var(--sidebar);
    color: var(--sidebar-ink);
    position: sticky;
    top: 0;
    z-index: var(--z-sticky);
  }
  .mobile-bar .btn-ghost {
    color: var(--sidebar-ink);
  }
  .mobile-bar .btn-ghost:hover {
    background: var(--sidebar-2);
    color: #fff;
  }
  .mobile-brand {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .content {
    padding: 22px 18px 40px;
  }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
