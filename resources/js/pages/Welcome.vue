<script setup lang="ts">
import { Head, usePage } from '@inertiajs/vue3'
import { CheckCircle2, Cpu, Database, Layers, Moon, Sun } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import type { SharedProps } from '@/types/inertia'

defineProps<{
  goVersion: string
  dbDriver: string
  goroutines: number
}>()

const page = usePage<SharedProps>()
const appName = computed(() => page.props.app?.name ?? 'Go SingleAdmin')
const appEnv = computed(() => page.props.app?.env ?? 'local')

const isDark = ref(false)
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
}
</script>

<template>
  <Head title="欢迎使用" />
  <div class="min-h-screen bg-background text-foreground flex flex-col items-center justify-center p-6">
    <div class="w-full max-w-3xl space-y-6">
      <div class="flex items-center justify-between">
        <div class="space-y-1">
          <div class="flex items-center gap-2">
            <h1 class="text-3xl font-bold tracking-tight">{{ appName }}</h1>
            <Badge variant="secondary">{{ appEnv }}</Badge>
          </div>
          <p class="text-sm text-muted-foreground">
            Goravel + petaki/inertia-go + GORM + Vue 3 + Tailwind CSS v4 + shadcn-vue
          </p>
        </div>
        <Button variant="outline" size="icon" @click="toggleTheme" aria-label="切换主题">
          <Sun v-if="isDark" class="h-4 w-4" />
          <Moon v-else class="h-4 w-4" />
        </Button>
      </div>

      <div class="grid gap-4 sm:grid-cols-3">
        <Card class="p-5 space-y-2">
          <div class="flex items-center justify-between text-sm text-muted-foreground">
            <span>Go Runtime</span>
            <Cpu class="h-4 w-4" />
          </div>
          <div class="text-xl font-semibold">{{ goVersion }}</div>
          <p class="text-xs text-muted-foreground">Goroutines: {{ goroutines }}</p>
        </Card>

        <Card class="p-5 space-y-2">
          <div class="flex items-center justify-between text-sm text-muted-foreground">
            <span>GORM Database</span>
            <Database class="h-4 w-4" />
          </div>
          <div class="text-xl font-semibold uppercase">{{ dbDriver }}</div>
          <p class="text-xs text-muted-foreground">由 .env 驱动，无 CGO 零依赖</p>
        </Card>

        <Card class="p-5 space-y-2">
          <div class="flex items-center justify-between text-sm text-muted-foreground">
            <span>Inertia SPA</span>
            <Layers class="h-4 w-4" />
          </div>
          <div class="text-xl font-semibold flex items-center gap-1.5">
            <CheckCircle2 class="h-5 w-5 text-emerald-500" />
            <span>Ready</span>
          </div>
          <p class="text-xs text-muted-foreground">Dev HMR / Prod go:embed</p>
        </Card>
      </div>

      <Card class="p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div class="space-y-1">
          <h2 class="font-semibold">Phase 1 工程骨架已就绪</h2>
          <p class="text-sm text-muted-foreground">
            接下来将在 Phase 2 接入 Session 认证、CSRF、表单校验回显与响应式后台主布局。
          </p>
        </div>
        <Button as="a" href="/healthz" target="_blank" variant="default">
          查看 /healthz 状态
        </Button>
      </Card>
    </div>
  </div>
</template>
