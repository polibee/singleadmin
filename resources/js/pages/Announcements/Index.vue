<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { Loader2, Pencil, Plus, Search, Trash2 } from 'lucide-vue-next'
import { ref } from 'vue'
import ConfirmDialog from '@/components/admin/ConfirmDialog.vue'
import ModalDialog from '@/components/admin/ModalDialog.vue'
import PaginationBar from '@/components/admin/PaginationBar.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import { useAuth } from '@/composables/useAuth'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { AnnouncementResource, PageResult } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  announcements: PageResult<AnnouncementResource>
  filters: { search: string }
}>()

const { can } = useAuth()
const { t } = useI18n()
const search = ref(props.filters.search ?? '')

function applyFilters(page = 1) {
  router.get(
    '/admin/announcements',
    { search: search.value || undefined, page },
    { preserveState: true, replace: true },
  )
}

const modalOpen = ref(false)
const editing = ref<AnnouncementResource | null>(null)
const form = useForm({
  title: '',
  content: '',
  level: 'info' as 'info' | 'success' | 'warning',
  is_published: true,
})

function openCreate() {
  editing.value = null
  form.reset()
  form.clearErrors()
  form.level = 'info'
  form.is_published = true
  modalOpen.value = true
}

function openEdit(item: AnnouncementResource) {
  editing.value = item
  form.clearErrors()
  form.title = item.title
  form.content = item.content
  form.level = item.level
  form.is_published = item.is_published
  modalOpen.value = true
}

function submit() {
  if (editing.value) {
    form.put(`/admin/announcements/${editing.value.id}`, {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  } else {
    form.post('/admin/announcements', {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  }
}

const deletingItem = ref<AnnouncementResource | null>(null)
const deleting = ref(false)

function confirmDelete() {
  if (!deletingItem.value) return
  deleting.value = true
  router.delete(`/admin/announcements/${deletingItem.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingItem.value = null
    },
  })
}
</script>

<template>
  <Head :title="t('announcements.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('announcements.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('announcements.subtitle') }}</p>
      </div>
      <Button v-if="can('announcements.manage')" @click="openCreate">
        <Plus class="h-4 w-4" />
        <span>{{ t('announcements.create') }}</span>
      </Button>
    </div>

    <Card class="p-4 sm:p-6 space-y-4">
      <div class="flex gap-3">
        <div class="relative flex-1 max-w-sm">
          <Search class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            v-model="search"
            :placeholder="t('common.search')"
            class="pl-9"
            @keyup.enter="applyFilters(1)"
          />
        </div>
        <Button variant="secondary" @click="applyFilters(1)">{{ t('common.search') }}</Button>
      </div>

      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-muted-foreground border-b">
            <tr>
              <th class="h-10 px-4 text-left font-medium">{{ t('announcements.colTitle') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('announcements.colLevel') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('announcements.colStatus') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('announcements.colPublishedAt') }}</th>
              <th class="h-10 px-4 text-right font-medium">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="item in announcements.data" :key="item.id" class="hover:bg-muted/30">
              <td class="px-4 py-3">
                <div class="font-medium">{{ item.title }}</div>
                <p class="text-xs text-muted-foreground line-clamp-1">{{ item.content }}</p>
              </td>
              <td class="px-4 py-3">
                <Badge
                  :variant="item.level === 'warning' ? 'destructive' : item.level === 'success' ? 'default' : 'secondary'"
                >
                  {{
                    item.level === 'warning'
                      ? t('announcements.levelWarning')
                      : item.level === 'success'
                        ? t('announcements.levelSuccess')
                        : t('announcements.levelInfo')
                  }}
                </Badge>
              </td>
              <td class="px-4 py-3">
                <Badge :variant="item.is_published ? 'outline' : 'secondary'">
                  {{ item.is_published ? t('announcements.published') : t('announcements.draft') }}
                </Badge>
              </td>
              <td class="px-4 py-3 text-xs text-muted-foreground whitespace-nowrap">
                {{ item.published_at ? new Date(item.published_at).toLocaleString() : '-' }}
              </td>
              <td class="px-4 py-3 text-right">
                <div v-if="can('announcements.manage')" class="inline-flex items-center gap-1">
                  <Button variant="ghost" size="icon" @click="openEdit(item)">
                    <Pencil class="h-4 w-4" />
                  </Button>
                  <Button variant="ghost" size="icon" class="text-destructive" @click="deletingItem = item">
                    <Trash2 class="h-4 w-4" />
                  </Button>
                </div>
              </td>
            </tr>
            <tr v-if="!announcements.data.length">
              <td colspan="5" class="px-4 py-8 text-center text-muted-foreground">
                {{ t('common.noData') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar :meta="announcements.meta" @change="applyFilters" />
    </Card>
  </div>

  <ModalDialog
    :open="modalOpen"
    :title="editing ? t('announcements.edit') : t('announcements.create')"
    @close="modalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-1.5">
        <Label for="a-title">{{ t('announcements.colTitle') }}</Label>
        <Input id="a-title" v-model="form.title" required />
      </div>
      <div class="space-y-1.5">
        <Label for="a-level">{{ t('announcements.colLevel') }}</Label>
        <select
          id="a-level"
          v-model="form.level"
          class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
        >
          <option value="info">{{ t('announcements.levelInfo') }}</option>
          <option value="success">{{ t('announcements.levelSuccess') }}</option>
          <option value="warning">{{ t('announcements.levelWarning') }}</option>
        </select>
      </div>
      <div class="space-y-1.5">
        <Label for="a-content">{{ t('announcements.content') }}</Label>
        <textarea
          id="a-content"
          v-model="form.content"
          rows="4"
          required
          class="flex w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        />
      </div>
      <label class="flex items-center gap-2 text-sm cursor-pointer">
        <input v-model="form.is_published" type="checkbox" />
        <span>{{ t('announcements.publishNow') }}</span>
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
    :message="t('announcements.deleteConfirm', { title: deletingItem?.title ?? '' })"
    :loading="deleting"
    @close="deletingItem = null"
    @confirm="confirmDelete"
  />
</template>
