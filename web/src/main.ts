import { createApp, watch } from 'vue'
import App from './App.vue'
import router from './router'
import { setUnauthorizedHandler } from './api/http'
import { authState, setAuthUser } from './composables/auth'
import { useToast } from './composables/toast'
import { locale, t } from './i18n'
import './styles/main.css'

setUnauthorizedHandler(() => {
  const current = router.currentRoute.value
  if (current.path === '/login') return
  if (authState.user) {
    setAuthUser(null)
    useToast().error(t('error.sessionExpired'))
  }
  router.replace({ path: '/login', query: { redirect: current.fullPath } }).catch(() => {})
})

createApp(App).use(router).mount('#app')
