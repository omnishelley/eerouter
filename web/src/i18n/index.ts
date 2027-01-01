import { computed, ref } from 'vue'
import en from './locales/en'
import zh from './locales/zh'
import fr from './locales/fr'
import ru from './locales/ru'
import es from './locales/es'
import ar from './locales/ar'
import ja from './locales/ja'
import ko from './locales/ko'

export type Locale = 'en' | 'zh' | 'fr' | 'ru' | 'es' | 'ar' | 'ja' | 'ko'
export type MessageDict = Record<string, string>

export interface LocaleOption {
  code: Locale
  label: string
  tag: string
}

export const localeOptions: LocaleOption[] = [
  { code: 'en', label: 'English', tag: 'en-US' },
  { code: 'zh', label: '中文', tag: 'zh-CN' },
  { code: 'fr', label: 'Français', tag: 'fr-FR' },
  { code: 'ru', label: 'Русский', tag: 'ru-RU' },
  { code: 'es', label: 'Español', tag: 'es-ES' },
  { code: 'ar', label: 'العربية', tag: 'ar-SA' },
  { code: 'ja', label: '日本語', tag: 'ja-JP' },
  { code: 'ko', label: '한국어', tag: 'ko-KR' },
]

const dictionaries: Record<Locale, MessageDict> = { en, zh, fr, ru, es, ar, ja, ko }
const STORAGE_KEY = 'eerouter.locale'
const SUPPORTED: Locale[] = ['en', 'zh', 'fr', 'ru', 'es', 'ar', 'ja', 'ko']

function readStoredLocale(): Locale {
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY) as Locale | null
    if (saved && SUPPORTED.includes(saved)) return saved
  } catch {
    // storage may be unavailable in private mode
  }
  return 'en'
}

export const locale = ref<Locale>(readStoredLocale())

function applyDocumentLocale() {
  if (typeof document === 'undefined') return
  const tag = localeOptions.find((o) => o.code === locale.value)?.tag || 'en-US'
  document.documentElement.lang = tag
  // Keep the console layout left-to-right for every language, including Arabic.
  // Arabic text still shapes and orders correctly via the browser's bidi algorithm.
  document.documentElement.dir = 'ltr'
}

applyDocumentLocale()

export function setLocale(next: Locale) {
  if (!SUPPORTED.includes(next)) return
  locale.value = next
  try {
    window.localStorage.setItem(STORAGE_KEY, next)
  } catch {
    // ignore storage errors
  }
  applyDocumentLocale()
}

export const localeTag = computed(
  () => localeOptions.find((o) => o.code === locale.value)?.tag || 'en-US',
)

// Arabic is shown inside the left-to-right console layout. Unicode bidi still
// reorders mixed Arabic/number/Latin runs as one right-to-left block unless each
// run is isolated, which makes dates and labels appear reversed. Wrapping every
// translated fragment in FSI/PDI isolates it: Arabic words keep their natural
// right-to-left shaping while fragments remain in template (left-to-right) order.
const RTL_LOCALES: Locale[] = ['ar']
const FSI = '\u2068'
const PDI = '\u2069'
const PLACEHOLDER_RE = /(\{[A-Za-z0-9_]+\})/

export function isRtlLocale(): boolean {
  return RTL_LOCALES.includes(locale.value)
}

function isolateRtl(text: string): string {
  const match = /^(\s*)([\s\S]*?)(\s*)$/.exec(text)
  if (!match || !match[2]) return text
  return `${match[1]}${FSI}${match[2]}${PDI}${match[3]}`
}

function translateRtl(message: string, params?: Record<string, string | number>): string {
  return message
    .split(PLACEHOLDER_RE)
    .map((part) => {
      const placeholder = /^\{([A-Za-z0-9_]+)\}$/.exec(part)
      if (placeholder) {
        const name = placeholder[1]
        if (params && Object.prototype.hasOwnProperty.call(params, name)) {
          return isolateRtl(String(params[name]))
        }
        return part
      }
      return isolateRtl(part)
    })
    .join('')
}

export function t(key: string, params?: Record<string, string | number>): string {
  const dict = dictionaries[locale.value] || en
  const message = dict[key] ?? en[key] ?? key
  if (RTL_LOCALES.includes(locale.value)) {
    return translateRtl(message, params)
  }
  if (!params) return message
  let result = message
  for (const [name, value] of Object.entries(params)) {
    result = result.replaceAll(`{${name}}`, String(value))
  }
  return result
}

export function hasKey(key: string): boolean {
  return Object.prototype.hasOwnProperty.call(en, key)
}

export { default as enMessages } from './locales/en'
export { dictionaries }
