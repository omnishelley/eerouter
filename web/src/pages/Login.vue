<template>
  <div class="login-page">
    <section class="login-visual" aria-hidden="true">
      <div class="visual-top">
        <div class="brand">
          <span class="brand-mark">ee</span>
          <span class="brand-name">eeRouter</span>
        </div>
        <span class="visual-tag">{{ t('login.brandTag') }}</span>
      </div>

      <div class="visual-main">
        <h1>{{ t('login.heroTitleLine1') }}<br />{{ t('login.heroTitleLine2') }}</h1>
        <p>
          {{ t('login.heroDesc') }}
        </p>

        <div class="trace" aria-hidden="true">
          <div class="trace-head">
            <span class="trace-title">{{ t('login.tracePreview') }}</span>
            <span class="trace-chip">POST /v1/chat/completions</span>
          </div>
          <div class="trace-row">
            <span class="trace-key">model</span>
            <span class="trace-val">smart-chat</span>
            <span class="trace-arrow">→</span>
            <span class="trace-val accent">{{ t('login.traceRule') }}</span>
          </div>
          <div class="trace-cand">
            <span class="idx">01</span>
            <span class="mono">good-upstream / real-ok</span>
            <span class="state ok">{{ t('login.traceSelected') }}</span>
          </div>
          <div class="trace-cand">
            <span class="idx">02</span>
            <span class="mono">backup-upstream / real-backup</span>
            <span class="state muted">{{ t('login.traceFailover') }}</span>
          </div>
          <div class="trace-cand">
            <span class="idx">03</span>
            <span class="mono">legacy-upstream / real-legacy</span>
            <span class="state off">{{ t('login.traceCooled') }}</span>
          </div>
        </div>
      </div>

      <ul class="visual-points">
        <li><CircleCheck :size="16" /> {{ t('login.point1') }}</li>
        <li><CircleCheck :size="16" /> {{ t('login.point2') }}</li>
        <li><CircleCheck :size="16" /> {{ t('login.point3') }}</li>
      </ul>
    </section>

    <section class="login-panel">
      <div class="login-lang"><LanguageSwitcher /></div>
      <div class="form-wrap">
        <div class="mobile-brand">
          <span class="brand-mark">ee</span>
          <span class="brand-name">eeRouter</span>
        </div>
        <h2>{{ t('login.title') }}</h2>
        <p class="form-desc">{{ t('login.desc') }}</p>

        <form class="login-form" novalidate @submit.prevent="submit">
          <div v-if="error" class="banner banner-danger" role="alert">
            <AlertCircle :size="16" />
            <span>{{ error }}</span>
          </div>

          <div class="field">
            <label class="label" for="login-username">{{ t('login.username') }}</label>
            <div class="icon-input">
              <UserRound :size="16" />
              <input
                id="login-username"
                v-model.trim="username"
                class="input"
                type="text"
                name="username"
                autocomplete="username"
                :placeholder="t('login.usernamePlaceholder')"
                autofocus
              />
            </div>
          </div>

          <div class="field">
            <label class="label" for="login-password">{{ t('login.password') }}</label>
            <div class="icon-input">
              <LockKeyhole :size="16" />
              <input
                id="login-password"
                v-model="password"
                class="input"
                :type="showPassword ? 'text' : 'password'"
                name="password"
                autocomplete="current-password"
                :placeholder="t('login.passwordPlaceholder')"
              />
              <button
                class="peek"
                type="button"
                :aria-label="showPassword ? t('login.hidePassword') : t('login.showPassword')"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" :size="16" />
                <Eye v-else :size="16" />
              </button>
            </div>
          </div>

          <button class="btn btn-primary btn-lg submit" type="submit" :disabled="loading || !username || !password">
            <span v-if="loading" class="spinner" />
            {{ loading ? t('login.submitting') : t('login.submit') }}
            <ArrowRight v-if="!loading" :size="17" />
          </button>
        </form>

        <p class="login-foot">
          {{ t('login.footPrefix') }} <code class="code">config.yaml</code> {{ t('login.footMid') }} <code class="code">admin</code> {{ t('login.footSuffix') }}
        </p>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  AlertCircle,
  ArrowRight,
  CircleCheck,
  Eye,
  EyeOff,
  LockKeyhole,
  UserRound,
} from 'lucide-vue-next'
import { api } from '@/api'
import { ApiError } from '@/api/http'
import { setAuthUser } from '@/composables/auth'
import { t } from '@/i18n'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'

const router = useRouter()
const route = useRoute()

const username = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const error = ref('')

async function submit() {
  if (loading.value) return
  error.value = ''
  if (!username.value || !password.value) {
    error.value = t('login.required')
    return
  }
  loading.value = true
  try {
    const res = await api.login(username.value, password.value)
    setAuthUser({ username: res.username })
    const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/') ? route.query.redirect : '/'
    await router.replace(redirect)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : t('login.failed')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) minmax(420px, 0.92fr);
  background: var(--surface);
}

.login-visual {
  background: var(--sidebar);
  color: var(--sidebar-ink);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 36px;
  padding: 36px 48px 40px;
  position: relative;
  overflow: hidden;
}

.visual-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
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

.brand-name {
  font-size: 19px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: oklch(0.97 0.008 150);
}

.visual-tag {
  font-size: 12px;
  color: var(--sidebar-muted);
  border: 1px solid var(--sidebar-border);
  border-radius: 999px;
  padding: 5px 11px;
  white-space: nowrap;
}

.visual-main {
  max-width: 560px;
  display: flex;
  flex-direction: column;
  gap: 22px;
}

.visual-main h1 {
  font-size: clamp(30px, 3.6vw, 46px);
  line-height: 1.22;
  font-weight: 700;
  letter-spacing: -0.035em;
  color: oklch(0.975 0.008 150);
}

.visual-main > p {
  font-size: 14.5px;
  line-height: 1.8;
  color: oklch(0.8 0.016 155);
  max-width: 48ch;
}

.trace {
  margin-top: 8px;
  background: oklch(0.255 0.027 165);
  border: 1px solid var(--sidebar-border);
  border-radius: 16px;
  padding: 16px 18px 14px;
  font-size: 12.5px;
  max-width: 500px;
}

.trace-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
}

.trace-title {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--sidebar-muted);
  letter-spacing: 0.03em;
}

.trace-chip {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--brand);
  background: oklch(0.86 0.185 122 / 0.1);
  border: 1px solid oklch(0.86 0.185 122 / 0.22);
  border-radius: 999px;
  padding: 3px 9px;
  white-space: nowrap;
}

.trace-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-bottom: 12px;
  margin-bottom: 10px;
  border-bottom: 1px solid var(--sidebar-border);
  flex-wrap: wrap;
}

.trace-key {
  font-family: var(--font-mono);
  color: var(--sidebar-muted);
  font-size: 11.5px;
}

.trace-val {
  font-family: var(--font-mono);
  color: oklch(0.95 0.008 150);
  font-weight: 600;
}

.trace-val.accent {
  color: var(--brand);
}

.trace-arrow {
  color: var(--sidebar-muted);
}

.trace-cand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 0;
}

.trace-cand .idx {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--sidebar-muted);
  width: 18px;
  flex: none;
}

.trace-cand .mono {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: oklch(0.88 0.012 155);
}

.trace-cand .state {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
  white-space: nowrap;
}

.state.ok {
  background: var(--brand);
  color: var(--brand-ink);
}

.state.muted {
  background: oklch(0.33 0.03 165);
  color: oklch(0.85 0.015 155);
}

.state.off {
  background: transparent;
  color: var(--sidebar-muted);
  border: 1px solid var(--sidebar-border);
}

.visual-points {
  display: flex;
  flex-direction: column;
  gap: 10px;
  font-size: 13px;
  color: oklch(0.82 0.015 155);
}

.visual-points li {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  line-height: 1.55;
}

.visual-points svg {
  flex: none;
  margin-top: 2px;
  color: var(--brand);
}

.login-panel {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 44px 40px;
  background: var(--surface);
}

.login-lang {
  position: absolute;
  top: 22px;
  inset-inline-end: 24px;
  z-index: 2;
}

.form-wrap {
  width: 100%;
  max-width: 380px;
}

.mobile-brand {
  display: none;
  align-items: center;
  gap: 10px;
  margin-bottom: 28px;
}

.mobile-brand .brand-name {
  color: var(--ink);
}

.form-wrap h2 {
  font-size: 25px;
  font-weight: 700;
  letter-spacing: -0.03em;
  line-height: 1.3;
}

.form-desc {
  margin-top: 8px;
  color: var(--muted);
  font-size: 13.5px;
  line-height: 1.7;
}

.login-form {
  margin-top: 26px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.icon-input {
  position: relative;
  display: flex;
  align-items: center;
}

.icon-input > svg {
  position: absolute;
  left: 12px;
  color: var(--muted);
  pointer-events: none;
}

.icon-input .input {
  height: 44px;
  padding-left: 37px;
  padding-right: 40px;
  border-radius: 11px;
}

.peek {
  position: absolute;
  right: 5px;
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border: none;
  background: transparent;
  color: var(--muted);
  border-radius: 8px;
}

.peek:hover {
  background: var(--surface-strong);
  color: var(--ink);
}

.submit {
  margin-top: 6px;
  width: 100%;
}

.login-foot {
  margin-top: 24px;
  font-size: 12px;
  line-height: 1.8;
  color: var(--muted);
}

.login-foot .code {
  font-size: 11px;
  padding: 1px 5px;
}

@media (max-width: 960px) {
  .login-page {
    grid-template-columns: minmax(0, 1fr);
  }
  .login-visual {
    display: none;
  }
  .login-panel {
    padding: 32px 22px;
    align-items: flex-start;
    padding-top: 12vh;
  }
  .mobile-brand {
    display: flex;
  }
}
</style>
