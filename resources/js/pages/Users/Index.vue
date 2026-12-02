<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { Download, Loader2, Pencil, Plus, RotateCcw, Search, Trash2 } from 'lucide-vue-next'
import { computed, ref } from 'vue'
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
import type { PageResult, RoleSummary, UserResource } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  users: PageResult<UserResource>
  roles: RoleSummary[]
  trashedCount: number
  filters: {
    search: string
    status: string
    trashed: boolean
  }
}>()

const { can } = useAuth()
const { t } = useI18n()
const search = ref(props.filters.search ?? '')
const status = ref(props.filters.status ?? '')
const isTrash = ref(Boolean(props.filters.trashed))
const selectedIds = ref<number[]>([])

const allSelected = computed(
  () => props.users.data.length > 0 && selectedIds.value.length === props.users.data.length,
)

function toggleAll() {
  if (allSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = props.users.data.map((u) => u.id)
  }
}

function toggleOne(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0) selectedIds.value.splice(idx, 1)
  else selectedIds.value.push(id)
}

function runBatch(action: 'activate' | 'deactivate' | 'delete') {
  if (!selectedIds.value.length) return
  router.post(
    '/admin/users/batch',
    { action, ids: selectedIds.value },
    {
      preserveScroll: true,
      onSuccess: () => {
        selectedIds.value = []
      },
    },
  )
}

const exportUrl = computed(() => {
  const params = new URLSearchParams()
  if (search.value) params.set('search', search.value)
  if (status.value) params.set('status', status.value)
  const qs = params.toString()
  return qs ? `/admin/users/export?${qs}` : '/admin/users/export'
})

function applyFilters(page = 1) {
  selectedIds.value = []
  router.get(
    '/admin/users',
    {
      search: search.value || undefined,
      status: status.value || undefined,
      trashed: isTrash.value ? '1' : undefined,
      page,
    },
    { preserveState: true, replace: true },
  )
}

function switchTab(trashMode: boolean) {
  isTrash.value = trashMode
  applyFilters(1)
}

function restoreUser(u: UserResource) {
  router.post(`/admin/users/${u.id}/restore`, {}, { preserveScroll: true })
}

const modalOpen = ref(false)
const editingUser = ref<UserResource | null>(null)

const form = useForm({
  name: '',
  email: '',
  password: '',
  is_active: true,
  role_ids: [] as number[],
})

function openCreate() {
  editingUser.value = null
  form.reset()
  form.clearErrors()
  form.is_active = true
  form.role_ids = []
  modalOpen.value = true
}

function openEdit(user: UserResource) {
  editingUser.value = user
  form.clearErrors()
  form.name = user.name
  form.email = user.email
  form.password = ''
  form.is_active = user.is_active
  form.role_ids = [...(user.role_ids ?? [])]
  modalOpen.value = true
}

function toggleRole(id: number) {
  const idx = form.role_ids.indexOf(id)
  if (idx >= 0) {
    form.role_ids.splice(idx, 1)
  } else {
    form.role_ids.push(id)
  }
}

function submit() {
  if (editingUser.value) {
    form.put(`/admin/users/${editingUser.value.id}`, {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  } else {
    form.post('/admin/users', {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  }
}

const deletingUser = ref<UserResource | null>(null)
const deleting = ref(false)

function confirmDelete() {
  if (!deletingUser.value) return
  deleting.value = true
  const url = isTrash.value
    ? `/admin/users/${deletingUser.value.id}/force`
    : `/admin/users/${deletingUser.value.id}`
  router.delete(url, {
    onFinish: () => {
      deleting.value = false
      deletingUser.value = null
    },
  })
}
</script>

<template>
  <Head :title="t('users.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('users.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('users.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-2">
        <Button as="a" :href="exportUrl" variant="outline">
          <Download class="h-4 w-4" />
          <span>{{ t('users.exportCsv') }}</span>
        </Button>
        <Button v-if="can('users.create')" @click="openCreate">
          <Plus class="h-4 w-4" />
          <span>{{ t('users.createUser') }}</span>
        </Button>
      </div>
    </div>

    <Card class="p-4 sm:p-6 space-y-4">
      <div class="flex items-center gap-2 border-b pb-3">
        <Button :variant="!isTrash ? 'default' : 'ghost'" size="sm" @click="switchTab(false)">
          {{ t('users.tabActive') }}
        </Button>
        <Button :variant="isTrash ? 'default' : 'ghost'" size="sm" @click="switchTab(true)">
          {{ t('users.tabTrash', { count: trashedCount }) }}
        </Button>
      </div>

      <div
        v-if="!isTrash && selectedIds.length && can('users.update')"
        class="flex flex-wrap items-center justify-between gap-2 rounded-md border bg-muted/50 px-3 py-2 text-sm"
      >
        <span>{{ t('users.selectedCount', { count: selectedIds.length }) }}</span>
        <div class="flex items-center gap-2">
          <Button size="sm" variant="outline" @click="runBatch('activate')">
            {{ t('users.batchActivate') }}
          </Button>
          <Button size="sm" variant="outline" @click="runBatch('deactivate')">
            {{ t('users.batchDeactivate') }}
          </Button>
          <Button
            v-if="can('users.delete')"
            size="sm"
            variant="destructive"
            @click="runBatch('delete')"
          >
            {{ t('users.batchDelete') }}
          </Button>
        </div>
      </div>

      <div class="flex flex-col sm:flex-row gap-3">
        <div class="relative flex-1 max-w-sm">
          <Search class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            v-model="search"
            :placeholder="t('users.searchPlaceholder')"
            class="pl-9"
            @keyup.enter="applyFilters(1)"
          />
        </div>
        <select
          v-model="status"
          class="h-9 rounded-md border border-input bg-background px-3 text-sm"
          @change="applyFilters(1)"
        >
          <option value="">{{ t('common.allStatus') }}</option>
          <option value="active">{{ t('common.activeOnly') }}</option>
          <option value="inactive">{{ t('common.inactiveOnly') }}</option>
        </select>
        <Button variant="secondary" @click="applyFilters(1)">{{ t('common.search') }}</Button>
      </div>

      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-muted-foreground border-b">
            <tr>
              <th class="h-10 w-10 px-4 text-left">
                <input type="checkbox" :checked="allSelected" @change="toggleAll" />
              </th>
              <th class="h-10 px-4 text-left font-medium">ID</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('users.colUser') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('users.colRoles') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('common.status') }}</th>
              <th class="h-10 px-4 text-right font-medium">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="u in users.data" :key="u.id" class="hover:bg-muted/30">
              <td class="px-4 py-3">
                <input
                  type="checkbox"
                  :checked="selectedIds.includes(u.id)"
                  @change="toggleOne(u.id)"
                />
              </td>
              <td class="px-4 py-3 text-muted-foreground">#{{ u.id }}</td>
              <td class="px-4 py-3">
                <div class="font-medium flex items-center gap-2">
                  <span>{{ u.name }}</span>
                  <Badge v-if="u.is_super_admin" variant="secondary">
                    {{ t('nav.superAdmin') }}
                  </Badge>
                </div>
                <div class="text-xs text-muted-foreground">{{ u.email }}</div>
              </td>
              <td class="px-4 py-3">
                <div class="flex flex-wrap gap-1">
                  <Badge v-for="r in u.roles || []" :key="r.id" variant="outline">
                    {{ r.name }}
                  </Badge>
                  <span v-if="!u.roles?.length" class="text-xs text-muted-foreground">
                    {{ t('common.unassigned') }}
                  </span>
                </div>
              </td>
              <td class="px-4 py-3">
                <Badge :variant="u.is_active ? 'default' : 'destructive'">
                  {{ u.is_active ? t('common.active') : t('common.inactive') }}
                </Badge>
              </td>
              <td class="px-4 py-3 text-right">
                <div class="inline-flex items-center gap-1">
                  <template v-if="isTrash">
                    <Button
                      v-if="can('users.delete')"
                      variant="outline"
                      size="sm"
                      class="h-7 text-xs gap-1"
                      @click="restoreUser(u)"
                    >
                      <RotateCcw class="h-3.5 w-3.5" />
                      <span>{{ t('users.restore') }}</span>
                    </Button>
                    <Button
                      v-if="can('users.delete') && !u.is_super_admin"
                      variant="ghost"
                      size="icon"
                      class="text-destructive"
                      :title="t('users.forceDelete')"
                      @click="deletingUser = u"
                    >
                      <Trash2 class="h-4 w-4" />
                    </Button>
                  </template>
                  <template v-else>
                    <Button v-if="can('users.update')" variant="ghost" size="icon" @click="openEdit(u)">
                      <Pencil class="h-4 w-4" />
                    </Button>
                    <Button
                      v-if="can('users.delete') && !u.is_super_admin"
                      variant="ghost"
                      size="icon"
                      class="text-destructive"
                      @click="deletingUser = u"
                    >
                      <Trash2 class="h-4 w-4" />
                    </Button>
                  </template>
                </div>
              </td>
            </tr>
            <tr v-if="!users.data.length">
              <td colspan="6" class="px-4 py-8 text-center text-muted-foreground">
                {{ t('common.noData') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar :meta="users.meta" @change="applyFilters" />
    </Card>
  </div>

  <ModalDialog
    :open="modalOpen"
    :title="editingUser ? t('users.editUser') : t('users.createUser')"
    @close="modalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-1.5">
        <Label for="u-name">{{ t('users.name') }}</Label>
        <Input id="u-name" v-model="form.name" required />
        <p v-if="form.errors.name" class="text-xs text-destructive">{{ form.errors.name }}</p>
      </div>

      <div class="space-y-1.5">
        <Label for="u-email">{{ t('users.email') }}</Label>
        <Input id="u-email" v-model="form.email" type="email" required />
        <p v-if="form.errors.email" class="text-xs text-destructive">{{ form.errors.email }}</p>
      </div>

      <div class="space-y-1.5">
        <Label for="u-pass">
          {{ t('users.password') }}
          <span v-if="editingUser" class="text-xs font-normal text-muted-foreground">
            {{ t('users.passwordKeepHint') }}
          </span>
        </Label>
        <Input id="u-pass" v-model="form.password" type="password" :required="!editingUser" />
        <p v-if="form.errors.password" class="text-xs text-destructive">{{ form.errors.password }}</p>
      </div>

      <div class="space-y-2">
        <Label>{{ t('users.assignRoles') }}</Label>
        <div class="grid grid-cols-2 gap-2 rounded-md border p-3">
          <label v-for="r in roles" :key="r.id" class="flex items-center gap-2 text-sm cursor-pointer">
            <input
              type="checkbox"
              :checked="form.role_ids.includes(r.id)"
              @change="toggleRole(r.id)"
            />
            <span>{{ r.name }}</span>
          </label>
        </div>
      </div>

      <label class="flex items-center gap-2 text-sm cursor-pointer">
        <input v-model="form.is_active" type="checkbox" />
        <span>{{ t('users.enableAccount') }}</span>
      </label>
      <p v-if="form.errors.is_active" class="text-xs text-destructive">{{ form.errors.is_active }}</p>

      <div class="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" @click="modalOpen = false">
          {{ t('common.cancel') }}
        </Button>
        <Button type="submit" :disabled="form.processing">
          <Loader2 v-if="form.processing" class="h-4 w-4 animate-spin" />
          <span>{{ t('common.save') }}</span>
        </Button>
      </div>
    </form>
  </ModalDialog>

  <ConfirmDialog
    :open="!!deletingUser"
    :message="
      isTrash
        ? t('users.forceDeleteConfirm', { name: deletingUser?.name ?? '' })
        : t('users.deleteConfirm', { name: deletingUser?.name ?? '' })
    "
    :loading="deleting"
    @close="deletingUser = null"
    @confirm="confirmDelete"
  />
</template>
