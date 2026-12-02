<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { Loader2, Pencil, Play, Plus, Power, Trash2 } from 'lucide-vue-next'
import { ref } from 'vue'
import ConfirmDialog from '@/components/admin/ConfirmDialog.vue'
import ModalDialog from '@/components/admin/ModalDialog.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import { useAuth } from '@/composables/useAuth'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { ScheduledTaskResource } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

interface CommandOption {
  key: string
  label: string
  description: string
}

defineProps<{
  tasks: ScheduledTaskResource[]
  commands: CommandOption[]
}>()

const { can } = useAuth()
const { t } = useI18n()

const modalOpen = ref(false)
const editing = ref<ScheduledTaskResource | null>(null)
const form = useForm({
  name: '',
  command: 'health_ping',
  cron_expr: '0 3 * * *',
  description: '',
  is_active: true,
})

function openCreate() {
  editing.value = null
  form.reset()
  form.clearErrors()
  form.command = 'health_ping'
  form.cron_expr = '0 3 * * *'
  form.is_active = true
  modalOpen.value = true
}

function openEdit(item: ScheduledTaskResource) {
  editing.value = item
  form.clearErrors()
  form.name = item.name
  form.command = item.command
  form.cron_expr = item.cron_expr
  form.description = item.description
  form.is_active = item.is_active
  modalOpen.value = true
}

function submit() {
  if (editing.value) {
    form.put(`/admin/cron-jobs/${editing.value.id}`, {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  } else {
    form.post('/admin/cron-jobs', {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  }
}

function toggleTask(id: number) {
  router.post(`/admin/cron-jobs/${id}/toggle`, {}, { preserveScroll: true })
}

function runNow(id: number) {
  router.post(`/admin/cron-jobs/${id}/run`, {}, { preserveScroll: true })
}

const deletingItem = ref<ScheduledTaskResource | null>(null)
const deleting = ref(false)

function confirmDelete() {
  if (!deletingItem.value) return
  deleting.value = true
  router.delete(`/admin/cron-jobs/${deletingItem.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingItem.value = null
    },
  })
}
</script>

<template>
  <Head :title="t('cronJobs.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('cronJobs.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('cronJobs.subtitle') }}</p>
      </div>
      <Button v-if="can('cron_jobs.manage')" @click="openCreate">
        <Plus class="h-4 w-4" />
        <span>{{ t('cronJobs.create') }}</span>
      </Button>
    </div>

    <Card class="p-4 sm:p-6">
      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-muted-foreground border-b">
            <tr>
              <th class="h-10 px-4 text-left font-medium">{{ t('cronJobs.colName') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('cronJobs.colCommand') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('cronJobs.colCron') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('common.status') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('cronJobs.colLastRun') }}</th>
              <th class="h-10 px-4 text-right font-medium">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="task in tasks" :key="task.id" class="hover:bg-muted/30">
              <td class="px-4 py-3">
                <div class="font-medium">{{ task.name }}</div>
                <div class="text-xs text-muted-foreground">{{ task.description || '-' }}</div>
              </td>
              <td class="px-4 py-3 font-mono text-xs">{{ task.command }}</td>
              <td class="px-4 py-3 font-mono text-xs">
                <Badge variant="outline">{{ task.cron_expr }}</Badge>
              </td>
              <td class="px-4 py-3">
                <Badge :variant="task.is_active ? 'default' : 'secondary'">
                  {{ task.is_active ? t('common.active') : t('common.inactive') }}
                </Badge>
              </td>
              <td class="px-4 py-3 text-xs">
                <div class="flex items-center gap-1.5">
                  <Badge
                    :variant="
                      task.last_status === 'success'
                        ? 'default'
                        : task.last_status === 'failed'
                          ? 'destructive'
                          : 'outline'
                    "
                  >
                    {{
                      task.last_status === 'success'
                        ? t('cronJobs.statusSuccess')
                        : task.last_status === 'failed'
                          ? t('cronJobs.statusFailed')
                          : t('cronJobs.statusIdle')
                    }}
                  </Badge>
                  <span v-if="task.last_run_at" class="text-muted-foreground">
                    {{ new Date(task.last_run_at).toLocaleString() }} ({{ task.last_duration_ms }}ms)
                  </span>
                </div>
                <p v-if="task.last_output" class="text-[11px] text-muted-foreground mt-1 max-w-xs truncate" :title="task.last_output">
                  {{ task.last_output }}
                </p>
              </td>
              <td class="px-4 py-3 text-right">
                <div v-if="can('cron_jobs.manage')" class="inline-flex items-center gap-1">
                  <Button variant="outline" size="sm" class="h-7 text-xs gap-1" @click="runNow(task.id)">
                    <Play class="h-3 w-3" />
                    <span>{{ t('cronJobs.runNow') }}</span>
                  </Button>
                  <Button variant="ghost" size="icon" :title="t('cronJobs.toggle')" @click="toggleTask(task.id)">
                    <Power class="h-4 w-4" />
                  </Button>
                  <Button variant="ghost" size="icon" @click="openEdit(task)">
                    <Pencil class="h-4 w-4" />
                  </Button>
                  <Button variant="ghost" size="icon" class="text-destructive" @click="deletingItem = task">
                    <Trash2 class="h-4 w-4" />
                  </Button>
                </div>
              </td>
            </tr>
            <tr v-if="!tasks.length">
              <td colspan="6" class="px-4 py-8 text-center text-muted-foreground">
                {{ t('common.noData') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </Card>
  </div>

  <ModalDialog
    :open="modalOpen"
    :title="editing ? t('cronJobs.edit') : t('cronJobs.create')"
    @close="modalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-1.5">
        <Label for="c-name">{{ t('cronJobs.colName') }}</Label>
        <Input id="c-name" v-model="form.name" required />
        <p v-if="form.errors.name" class="text-xs text-destructive">{{ form.errors.name }}</p>
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <Label for="c-cmd">{{ t('cronJobs.colCommand') }}</Label>
          <select
            id="c-cmd"
            v-model="form.command"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option v-for="cmd in commands" :key="cmd.key" :value="cmd.key">
              {{ cmd.label }}
            </option>
          </select>
        </div>
        <div class="space-y-1.5">
          <Label for="c-expr">{{ t('cronJobs.colCron') }}</Label>
          <Input id="c-expr" v-model="form.cron_expr" placeholder="0 3 * * *" required />
          <p v-if="form.errors.cron_expr" class="text-xs text-destructive">{{ form.errors.cron_expr }}</p>
        </div>
      </div>
      <p class="text-[11px] text-muted-foreground">{{ t('cronJobs.cronHint') }}</p>
      <div class="space-y-1.5">
        <Label for="c-desc">{{ t('cronJobs.description') }}</Label>
        <Input id="c-desc" v-model="form.description" />
      </div>
      <label class="flex items-center gap-2 text-sm cursor-pointer">
        <input v-model="form.is_active" type="checkbox" />
        <span>{{ t('cronJobs.enableNow') }}</span>
      </label>
      <div class="flex justify-end gap-2">
        <Button type="button" variant="outline" @click="modalOpen = false">{{ t('common.cancel') }}</Button>
        <Button type="submit" :disabled="form.processing">
          <Loader2 v-if="form.processing" class="h-4 w-4 animate-spin" />
          <span>{{ t('common.save') }}</span>
        </Button>
      </div>
    </form>
  </ModalDialog>

  <ConfirmDialog
    :open="!!deletingItem"
    :message="t('cronJobs.deleteConfirm', { name: deletingItem?.name ?? '' })"
    :loading="deleting"
    @close="deletingItem = null"
    @confirm="confirmDelete"
  />
</template>
