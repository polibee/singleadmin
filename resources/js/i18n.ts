import { createI18n } from 'vue-i18n'

export type Locale = 'zh-CN' | 'en-US'

const LOCALE_KEY = 'singleadmin_locale'

type FeatureMessages = Record<string, unknown>

// Auto-discover per-feature locale files: resources/js/locales/<locale>/<feature>.json
const modules = import.meta.glob<{ default: FeatureMessages }>('./locales/*/*.json', {
  eager: true,
})

function detectInitialLocale(): Locale {
  if (typeof document !== 'undefined') {
    const match = document.cookie.match(/(?:^|;\s*)singleadmin_locale=([^;]+)/)
    if (match) {
      const val = decodeURIComponent(match[1])
      if (val === 'en-US' || val === 'zh-CN') return val
    }
  }
  if (typeof localStorage !== 'undefined') {
    const saved = localStorage.getItem(LOCALE_KEY)
    if (saved === 'en-US' || saved === 'zh-CN') return saved
  }
  return 'zh-CN'
}

export const i18n = createI18n({
  legacy: false,
  locale: detectInitialLocale(),
  fallbackLocale: 'zh-CN',
  messages: {},
})

const grouped: Record<string, Record<string, FeatureMessages>> = {}
for (const [filePath, mod] of Object.entries(modules)) {
  const match = filePath.match(/^\.\/locales\/([^/]+)\/([^/]+)\.json$/)
  if (!match) continue
  const [, loc, feature] = match
  if (!grouped[loc]) grouped[loc] = {}
  grouped[loc][feature] = mod.default
}
for (const [loc, msgs] of Object.entries(grouped)) {
  i18n.global.setLocaleMessage(loc, msgs)
}

export function persistLocale(next: Locale) {
  i18n.global.locale.value = next
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem(LOCALE_KEY, next)
  }
  if (typeof document !== 'undefined') {
    document.cookie = `${LOCALE_KEY}=${encodeURIComponent(next)}; path=/; max-age=31536000; SameSite=Lax`
    document.documentElement.lang = next
  }
}
