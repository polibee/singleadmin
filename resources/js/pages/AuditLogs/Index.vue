<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3'
import { Eye, Search } from 'lucide-vue-next'
import { ref } from 'vue'
import ModalDialog from '@/components/admin/ModalDialog.vue'
import PaginationBar from '@/components/admin/PaginationBar.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { AuditLogResource, PageResult } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  logs: PageResult<AuditLogResource>
  filters: {
    search: string
    method: string
  }
}>()

const { t } = useI18n()
const search = ref(props.filters.search ?? '')
const method = ref(props.filters.method ?? '')
const inspectingLog = ref<AuditLogResource | null>(null)

function applyFilters(page = 1) {
  router.get(
    '/admin/audit-logs',
    {
      search: search.value || undefined,
      method: method.value || undefined,
      page,
    },
    { preserveState: true, replace: true },
  )
}

function formatPayload(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}
</script>

<template>
  <Head :title="t('auditLogs.title')" />

  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-bold tracking-tight">{{ t('auditLogs.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('auditLogs.subtitle') }}</p>
    </div>

    <Card class="p-4 sm:p-6 space-y-4">
      <div class="flex flex-col sm:flex-row gap-3">
        <div class="relative flex-1 max-w-sm">
          <Search class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            v-model="search"
            :placeholder="t('auditLogs.searchPlaceholder')"
            class="pl-9"
            @keyup.enter="applyFilters(1)"
          />
        </div>
        <select
          v-model="method"
          class="h-9 rounded-md border border-input bg-background px-3 text-sm"
          @change="applyFilters(1)"
        >
          <option value="">{{ t('auditLogs.allMethods') }}</option>
          <option value="POST">POST</option>
          <option value="PUT">PUT</option>
          <option value="DELETE">DELETE</option>
        </select>
        <Button variant="secondary" @click="applyFilters(1)">{{ t('common.search') }}</Button>
      </div>

      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-muted-foreground border-b">
            <tr>
              <th class="h-10 px-4 text-left font-medium">{{ t('auditLogs.colTime') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('auditLogs.colActor') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('auditLogs.colMethodPath') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('auditLogs.colStatusDuration') }}</th>
              <th class="h-10 px-4 text-left font-medium">IP</th>
              <th class="h-10 px-4 text-right font-medium">{{ t('auditLogs.colPayload') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="log in logs.data" :key="log.id" class="hover:bg-muted/30">
              <td class="px-4 py-3 text-xs text-muted-foreground whitespace-nowrap">
                {{ new Date(log.created_at).toLocaleString() }}
              </td>
              <td class="px-4 py-3">
                <div class="font-medium text-xs">{{ log.user_name }}</div>
                <div class="text-[11px] text-muted-foreground">{{ log.user_email }}</div>
              </td>
              <td class="px-4 py-3">
                <div class="flex items-center gap-2">
                  <Badge :variant="log.method === 'DELETE' ? 'destructive' : 'secondary'">
                    {{ log.method }}
                  </Badge>
                  <span class="font-mono text-xs">{{ log.path }}</span>
                </div>
              </td>
              <td class="px-4 py-3 text-xs">
                <Badge variant="outline">{{ log.status_code }}</Badge>
                <span class="ml-1.5 text-muted-foreground">{{ log.duration_ms }}ms</span>
              </td>
              <td class="px-4 py-3 font-mono text-xs text-muted-foreground">{{ log.ip }}</td>
              <td class="px-4 py-3 text-right">
                <Button variant="ghost" size="icon" @click="inspectingLog = log">
                  <Eye class="h-4 w-4" />
                </Button>
              </td>
            </tr>
            <tr v-if="!logs.data.length">
              <td colspan="6" class="px-4 py-8 text-center text-muted-foreground">
                {{ t('auditLogs.empty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar :meta="logs.meta" @change="applyFilters" />
    </Card>
  </div>

  <ModalDialog
    :open="!!inspectingLog"
    :title="t('auditLogs.payloadTitle')"
    :description="inspectingLog ? `${inspectingLog.method} ${inspectingLog.path}` : ''"
    @close="inspectingLog = null"
  >
    <pre class="rounded-md bg-muted p-4 text-xs font-mono overflow-x-auto">{{
      inspectingLog ? formatPayload(inspectingLog.payload) : ''
    }}</pre>
  </ModalDialog>
</template>
