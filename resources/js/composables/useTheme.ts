import { onMounted, ref } from 'vue'

const isDark = ref(false)
let initialized = false

function applyTheme(dark: boolean) {
  isDark.value = dark
  if (typeof document !== 'undefined') {
    document.documentElement.classList.toggle('dark', dark)
  }
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('singleadmin-theme', dark ? 'dark' : 'light')
  }
}

export function useTheme() {
  onMounted(() => {
    if (initialized) return
    initialized = true
    const saved = localStorage.getItem('singleadmin-theme')
    if (saved === 'dark') {
      applyTheme(true)
    } else if (saved === 'light') {
      applyTheme(false)
    } else {
      const prefersDark = window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false
      applyTheme(prefersDark)
    }
  })

  function toggleTheme() {
    applyTheme(!isDark.value)
  }

  return {
    isDark,
    toggleTheme,
  }
}
