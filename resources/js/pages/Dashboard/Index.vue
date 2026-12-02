<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3'
import { Activity, BarChart3, Clock, Cpu, Database, FileText, Image, Shield, Users } from 'lucide-vue-next'
import { computed } from 'vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import { useAuth } from '@/composables/useAuth'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { AuditLogResource } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

interface DailyActivity {
  date: string
  label: string
  count: number
}

const props = defineProps<{
  stats: {
    totalUsers: number
    activeUsers: number
    totalRoles: number
    totalMedia: number
    totalAuditLogs: number
  }
  recentLogs: AuditLogResource[]
  activityTrend: DailyActivity[]
  system: {
    goVersion: string
    goroutines: number
    memAllocMB: string
    uptime: string
    dbDriver: string
  }
}>()

const { user } = useAuth()
const { t } = useI18n()
const maxTrendCount = computed(() =>
  Math.max(1, ...(props.activityTrend ?? []).map((d) => d.count)),
)
</script>

<template>
  <Head :title="t('dashboard.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('dashboard.title') }}</h1>
        <p class="text-sm text-muted-foreground">
          {{ t('dashboard.subtitle', { name: user?.name ?? '' }) }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <Button as="a" href="/healthz" target="_blank" variant="outline" size="sm">
          {{ t('dashboard.healthCheck') }}
        </Button>
        <Link href="/admin/profile">
          <Button size="sm">{{ t('dashboard.profileSettings') }}</Button>
        </Link>
      </div>
    </div>

    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <Card class="p-5 space-y-2">
        <div class="flex items-center justify-between text-sm text-muted-foreground">
          <span>{{ t('dashboard.totalUsers') }}</span>
          <Users class="h-4 w-4" />
        </div>
        <div class="text-2xl font-bold">{{ stats.totalUsers }}</div>
        <p class="text-xs text-muted-foreground">
          {{ t('dashboard.activeUsers', { count: stats.activeUsers }) }}
        </p>
      </Card>

      <Card class="p-5 space-y-2">
        <div class="flex items-center justify-between text-sm text-muted-foreground">
          <span>{{ t('dashboard.totalRoles') }}</span>
          <Shield class="h-4 w-4" />
        </div>
        <div class="text-2xl font-bold">{{ stats.totalRoles }}</div>
        <p class="text-xs text-muted-foreground">{{ t('dashboard.rolesDesc') }}</p>
      </Card>

      <Card class="p-5 space-y-2">
        <div class="flex items-center justify-between text-sm text-muted-foreground">
          <span>{{ t('dashboard.totalMedia') }}</span>
          <Image class="h-4 w-4" />
        </div>
        <div class="text-2xl font-bold">{{ stats.totalMedia }}</div>
        <p class="text-xs text-muted-foreground">{{ t('dashboard.mediaDesc') }}</p>
      </Card>

      <Card class="p-5 space-y-2">
        <div class="flex items-center justify-between text-sm text-muted-foreground">
          <span>{{ t('dashboard.totalAuditLogs') }}</span>
          <FileText class="h-4 w-4" />
        </div>
        <div class="text-2xl font-bold">{{ stats.totalAuditLogs }}</div>
        <p class="text-xs text-muted-foreground">{{ t('dashboard.auditLogsDesc') }}</p>
      </Card>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <Card class="p-6 space-y-5 lg:col-span-2">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <BarChart3 class="h-4 w-4 text-primary" />
            <h2 class="font-semibold">{{ t('dashboard.activityTrend') }}</h2>
          </div>
          <span class="text-xs text-muted-foreground">{{ t('dashboard.activityTrendSub') }}</span>
        </div>

        <div class="grid grid-cols-7 gap-2 sm:gap-4 items-end h-36 pt-4">
          <div
            v-for="day in activityTrend"
            :key="day.date"
            class="flex flex-col items-center gap-1.5 h-full justify-end"
          >
            <span class="text-[11px] font-mono text-muted-foreground">{{ day.count }}</span>
            <div class="w-full max-w-10 rounded-t-md bg-muted/60 flex items-end h-24 overflow-hidden">
              <div
                class="w-full rounded-t-md bg-primary transition-all"
                :style="{ height: `${Math.max(day.count > 0 ? 14 : 4, Math.round((day.count / maxTrendCount) * 100))}%` }"
                :title="`${day.date}: ${day.count}`"
              />
            </div>
            <span class="text-[11px] text-muted-foreground">{{ day.label }}</span>
          </div>
        </div>

        <div class="border-t pt-4 space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Activity class="h-4 w-4 text-primary" />
              <h3 class="font-semibold text-sm">{{ t('dashboard.recentActivity') }}</h3>
            </div>
            <Link href="/admin/audit-logs" class="text-xs text-primary hover:underline">
              {{ t('dashboard.viewAll') }}
            </Link>
          </div>

          <div v-if="recentLogs.length" class="divide-y text-sm">
            <div
              v-for="log in recentLogs"
              :key="log.id"
              class="py-2 flex items-center justify-between gap-3"
            >
              <div class="flex items-center gap-2 min-w-0">
                <Badge :variant="log.method === 'DELETE' ? 'destructive' : 'secondary'">
                  {{ log.method }}
                </Badge>
                <span class="font-mono text-xs truncate">{{ log.path }}</span>
              </div>
              <div class="text-xs text-muted-foreground shrink-0">
                {{ log.user_name }} · {{ log.duration_ms }}ms
              </div>
            </div>
          </div>
          <p v-else class="text-sm text-muted-foreground py-4 text-center">
            {{ t('dashboard.noActivity') }}
          </p>
        </div>
      </Card>

      <Card class="p-6 space-y-4">
        <div class="flex items-center gap-2 font-semibold">
          <Cpu class="h-4 w-4 text-primary" />
          <span>{{ t('dashboard.runtimeStatus') }}</span>
        </div>
        <div class="space-y-3 text-sm">
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground flex items-center gap-1.5">
              <Database class="h-3.5 w-3.5" /> {{ t('dashboard.dbDriver') }}
            </span>
            <Badge variant="outline" class="uppercase">{{ system.dbDriver }}</Badge>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{{ t('dashboard.goVersion') }}</span>
            <span class="font-mono text-xs">{{ system.goVersion }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{{ t('dashboard.memAlloc') }}</span>
            <span class="font-mono text-xs">{{ system.memAllocMB }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{{ t('dashboard.goroutines') }}</span>
            <span class="font-mono text-xs">{{ system.goroutines }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground flex items-center gap-1.5">
              <Clock class="h-3.5 w-3.5" /> {{ t('dashboard.uptime') }}
            </span>
            <span class="font-mono text-xs">{{ system.uptime }}</span>
          </div>
        </div>
      </Card>
    </div>
  </div>
</template>
