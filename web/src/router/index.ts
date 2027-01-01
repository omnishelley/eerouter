import { createRouter, createWebHistory } from 'vue-router'
import { watch } from 'vue'
import { isRtlLocale, locale, t } from '@/i18n'
import AppShell from '@/layouts/AppShell.vue'
import { checkAuth } from '@/composables/auth'
import { appMode } from '@/api'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/pages/Login.vue'),
      meta: { public: true, titleKey: 'route.login' },
    },
    {
      path: '/',
      component: AppShell,
      children: [
        {
          path: '',
          name: 'dashboard',
          component: () => import('@/pages/Dashboard.vue'),
          meta: { titleKey: 'route.dashboard' },
        },
        {
          path: 'virtual-accounts',
          name: 'virtual-accounts',
          component: () => import('@/pages/VirtualAccounts.vue'),
          meta: { titleKey: 'route.virtualAccounts' },
        },
        {
          path: 'virtual-models',
          name: 'virtual-models',
          component: () => import('@/pages/VirtualModels.vue'),
          meta: { titleKey: 'route.virtualModels' },
        },
        {
          path: 'virtual-models/:id(\\d+)',
          name: 'virtual-model-detail',
          component: () => import('@/pages/VirtualModelDetail.vue'),
          meta: { titleKey: 'route.virtualModelDetail' },
        },
        {
          path: 'real-accounts',
          name: 'real-accounts',
          component: () => import('@/pages/RealAccounts.vue'),
          meta: { titleKey: 'route.realAccounts' },
        },
        {
          path: 'real-models',
          name: 'real-models',
          component: () => import('@/pages/RealModels.vue'),
          meta: { titleKey: 'route.realModels' },
        },
        {
          path: 'cache',
          name: 'cache',
          component: () => import('@/pages/CacheRecords.vue'),
          meta: { titleKey: 'route.cache' },
        },
        {
          path: 'usage',
          name: 'usage',
          component: () => import('@/pages/UsageStats.vue'),
          meta: { titleKey: 'route.usage' },
        },
        {
          path: 'system',
          name: 'system',
          component: () => import('@/pages/SystemInfo.vue'),
          meta: { titleKey: 'route.system' },
        },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
  scrollBehavior(_to, _from, savedPosition) {
    return savedPosition || { top: 0 }
  },
})

router.beforeEach(async (to) => {
  const authed = await checkAuth()
  if (to.meta.public) {
    if (to.path === '/login' && authed) return { path: '/' }
    return true
  }
  if (!authed) {
    return {
      path: '/login',
      query: to.fullPath && to.fullPath !== '/' ? { redirect: to.fullPath } : undefined,
    }
  }
  if (to.name === 'cache' && (await appMode()) === 'lite') {
    return { path: '/' }
  }
  return true
})

function updateDocumentTitle(titleKey?: unknown) {
  const title = typeof titleKey === 'string' ? t(titleKey) : ''
  if (!title) {
    document.title = 'eeRouter · AI Router Console'
    return
  }
  // The browser tab picks the title's base direction from its first strong
  // character; without an LRM prefix an Arabic title renders right-to-left and
  // puts "eeRouter" on the left.
  document.title = `${isRtlLocale() ? '\u200e' : ''}${title} · eeRouter`
}

router.afterEach((to) => {
  updateDocumentTitle(to.meta.titleKey)
})

watch(locale, () => {
  updateDocumentTitle(router.currentRoute.value.meta.titleKey)
})

export default router
