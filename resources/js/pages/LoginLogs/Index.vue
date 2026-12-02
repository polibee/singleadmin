<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3'
import { Search } from 'lucide-vue-next'
import { ref } from 'vue'
import PaginationBar from '@/components/admin/PaginationBar.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { LoginLogResource, PageResult } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  logs: PageResult<LoginLogResource>
  filters: {
    search: string
    result: string
  }
}>()

const { t } = useI18n()
const search = ref(props.filters.search ?? '')
const result = ref(props.filters.result ?? '')

function applyFilters(page = 1) {
  router.get(
    '/admin/login-logs',
    {
      search: search.value || undefined,
      result: result.value || undefined,
      page,
    },
    { preserveState: true, replace: true },
  )
}
</script>

<template>
  <Head :title="t('loginLogs.title')" />

  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-bold tracking-tight">{{ t('loginLogs.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('loginLogs.subtitle') }}</p>
    </div>

    <Card class="p-4 sm:p-6 space-y-4">
      <div class="flex flex-col sm:flex-row gap-3">
        <div class="relative flex-1 max-w-sm">
          <Search class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            v-model="search"
            :placeholder="t('loginLogs.searchPlaceholder')"
            class="pl-9"
            @keyup.enter="applyFilters(1)"
          />
        </div>
        <select
          v-model="result"
          class="h-9 rounded-md border border-input bg-background px-3 text-sm"
          @change="applyFilters(1)"
        >
          <option value="">{{ t('loginLogs.allResults') }}</option>
          <option value="success">{{ t('loginLogs.successOnly') }}</option>
          <option value="failed">{{ t('loginLogs.failedOnly') }}</option>
        </select>
        <Button variant="secondary" @click="applyFilters(1)">{{ t('common.search') }}</Button>
      </div>

      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-muted-foreground border-b">
            <tr>
              <th class="h-10 px-4 text-left font-medium">{{ t('loginLogs.colTime') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('loginLogs.colEmail') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('loginLogs.colResult') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('loginLogs.colReason') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('loginLogs.colIp') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('loginLogs.colUa') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="log in logs.data" :key="log.id" class="hover:bg-muted/30">
              <td class="px-4 py-3 text-xs text-muted-foreground whitespace-nowrap">
                {{ new Date(log.created_at).toLocaleString() }}
              </td>
              <td class="px-4 py-3 font-medium text-xs">{{ log.email }}</td>
              <td class="px-4 py-3">
                <Badge :variant="log.success ? 'default' : 'destructive'">
                  {{ log.success ? t('loginLogs.successOnly') : t('loginLogs.failedOnly') }}
                </Badge>
              </td>
              <td class="px-4 py-3 text-xs text-muted-foreground">{{ log.reason || '-' }}</td>
              <td class="px-4 py-3 font-mono text-xs text-muted-foreground">{{ log.ip }}</td>
              <td class="px-4 py-3 text-xs text-muted-foreground max-w-xs truncate" :title="log.user_agent">
                {{ log.user_agent || '-' }}
              </td>
            </tr>
            <tr v-if="!logs.data.length">
              <td colspan="6" class="px-4 py-8 text-center text-muted-foreground">
                {{ t('loginLogs.empty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar :meta="logs.meta" @change="applyFilters" />
    </Card>
  </div>
</template>
