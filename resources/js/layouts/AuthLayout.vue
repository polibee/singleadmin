<script setup lang="ts">
import { usePage } from '@inertiajs/vue3'
import { Languages, Moon, ShieldCheck, Sun } from 'lucide-vue-next'
import { computed } from 'vue'
import { Toaster } from 'vue-sonner'
import Button from '@/components/ui/button/Button.vue'
import { useFlash } from '@/composables/useFlash'
import { useI18n } from '@/composables/useI18n'
import { useTheme } from '@/composables/useTheme'
import type { SharedProps } from '@/types/inertia'

useFlash()
const { isDark, toggleTheme } = useTheme()
const { locale, toggleLocale } = useI18n()
const page = usePage<SharedProps>()
const appName = computed(() => page.props.app?.name ?? 'Go SingleAdmin')
</script>

<template>
  <div class="min-h-screen bg-muted/30 text-foreground flex flex-col">
    <Teleport to="body">
      <Toaster position="top-right" rich-colors close-button :theme="isDark ? 'dark' : 'light'" />
    </Teleport>

    <header class="flex items-center justify-between px-6 py-4">
      <div class="flex items-center gap-2 font-semibold text-sm">
        <div class="h-8 w-8 rounded-lg bg-primary text-primary-foreground flex items-center justify-center">
          <ShieldCheck class="h-4 w-4" />
        </div>
        <span>{{ appName }}</span>
      </div>
      <div class="flex items-center gap-2">
        <Button variant="outline" size="sm" class="h-9 px-2.5 text-xs" @click="toggleLocale">
          <Languages class="h-3.5 w-3.5" />
          <span>{{ locale === 'zh-CN' ? 'EN' : '中' }}</span>
        </Button>
        <Button variant="outline" size="icon" @click="toggleTheme" aria-label="切换主题">
          <Sun v-if="isDark" class="h-4 w-4" />
          <Moon v-else class="h-4 w-4" />
        </Button>
      </div>
    </header>

    <main class="flex-1 flex items-center justify-center p-6">
      <div class="w-full max-w-md">
        <slot />
      </div>
    </main>

    <footer class="py-4 text-center text-xs text-muted-foreground">
      Powered by Goravel · Inertia.js · GORM · shadcn-vue
    </footer>
  </div>
</template>
