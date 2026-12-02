import { computed } from 'vue'
import { useI18n as useVueI18n } from 'vue-i18n'
import { type Locale, persistLocale } from '@/i18n'

export type { Locale }

export function useI18n() {
  const { t, te, locale: vueLocale } = useVueI18n()

  const locale = computed<Locale>(() => (vueLocale.value === 'en-US' ? 'en-US' : 'zh-CN'))

  function setLocale(next: Locale) {
    persistLocale(next)
  }

  function toggleLocale() {
    setLocale(locale.value === 'zh-CN' ? 'en-US' : 'zh-CN')
  }

  function menuLabel(code: string, fallback: string): string {
    const key = `menu.${code.replace(/\./g, '_')}`
    return te(key) ? t(key) : fallback
  }

  return {
    locale,
    setLocale,
    toggleLocale,
    t,
    te,
    menuLabel,
  }
}
