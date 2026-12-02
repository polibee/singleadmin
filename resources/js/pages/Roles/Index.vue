<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { Loader2, Pencil, Plus, Shield, Trash2 } from 'lucide-vue-next'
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
import type { MenuTreeItem, RoleResource } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  roles: RoleResource[]
  permissionTree: MenuTreeItem[]
}>()

const { can } = useAuth()
const { t } = useI18n()
const modalOpen = ref(false)
const editingRole = ref<RoleResource | null>(null)

const form = useForm({
  name: '',
  slug: '',
  description: '',
  permission_ids: [] as number[],
})

function openCreate() {
  editingRole.value = null
  form.reset()
  form.clearErrors()
  form.permission_ids = []
  modalOpen.value = true
}

function openEdit(role: RoleResource) {
  editingRole.value = role
  form.clearErrors()
  form.name = role.name
  form.slug = role.slug
  form.description = role.description
  form.permission_ids = [...(role.permission_ids ?? [])]
  modalOpen.value = true
}

function togglePerm(id: number) {
  const idx = form.permission_ids.indexOf(id)
  if (idx >= 0) {
    form.permission_ids.splice(idx, 1)
  } else {
    form.permission_ids.push(id)
  }
}

function toggleNodeWithChildren(node: MenuTreeItem) {
  const ids = [node.id, ...(node.children?.map((c) => c.id) ?? [])]
  const isChecked = form.permission_ids.includes(node.id)
  if (isChecked) {
    form.permission_ids = form.permission_ids.filter((id) => !ids.includes(id))
  } else {
    const merged = new Set([...form.permission_ids, ...ids])
    form.permission_ids = Array.from(merged)
  }
}

function selectAllPermissions() {
  const all: number[] = []
  for (const n of props.permissionTree) {
    all.push(n.id)
    for (const c of n.children ?? []) all.push(c.id)
  }
  form.permission_ids = all
}

function clearAllPermissions() {
  form.permission_ids = []
}

function submit() {
  if (editingRole.value) {
    form.put(`/admin/roles/${editingRole.value.id}`, {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  } else {
    form.post('/admin/roles', {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  }
}

const deletingRole = ref<RoleResource | null>(null)
const deleting = ref(false)

function confirmDelete() {
  if (!deletingRole.value) return
  deleting.value = true
  router.delete(`/admin/roles/${deletingRole.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingRole.value = null
    },
  })
}
</script>

<template>
  <Head :title="t('roles.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('roles.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('roles.subtitle') }}</p>
      </div>
      <Button v-if="can('roles.create')" @click="openCreate">
        <Plus class="h-4 w-4" />
        <span>{{ t('roles.createRole') }}</span>
      </Button>
    </div>

    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      <Card v-for="r in roles" :key="r.id" class="p-5 flex flex-col justify-between gap-4">
        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 font-semibold">
              <Shield class="h-4 w-4 text-primary" />
              <span>{{ r.name }}</span>
            </div>
            <Badge v-if="r.is_system" variant="secondary">{{ t('roles.systemBuiltIn') }}</Badge>
          </div>
          <div class="text-xs font-mono text-muted-foreground">{{ r.slug }}</div>
          <p class="text-sm text-muted-foreground">{{ r.description || t('roles.noDescription') }}</p>
        </div>

        <div class="flex items-center justify-between border-t pt-3 text-xs text-muted-foreground">
          <span>
            {{ r.is_system ? t('roles.grantedAll') : t('roles.grantedCount', { count: r.permission_ids.length }) }}
          </span>
          <div class="flex items-center gap-1">
            <Button v-if="can('roles.update')" variant="ghost" size="icon" @click="openEdit(r)">
              <Pencil class="h-4 w-4" />
            </Button>
            <Button
              v-if="can('roles.delete') && !r.is_system"
              variant="ghost"
              size="icon"
              class="text-destructive"
              @click="deletingRole = r"
            >
              <Trash2 class="h-4 w-4" />
            </Button>
          </div>
        </div>
      </Card>
    </div>
  </div>

  <ModalDialog
    :open="modalOpen"
    :title="editingRole ? t('roles.editRole') : t('roles.createRole')"
    max-width-class="max-w-2xl"
    @close="modalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <Label for="r-name">{{ t('roles.name') }}</Label>
          <Input id="r-name" v-model="form.name" required />
          <p v-if="form.errors.name" class="text-xs text-destructive">{{ form.errors.name }}</p>
        </div>
        <div class="space-y-1.5">
          <Label for="r-slug">{{ t('roles.slug') }}</Label>
          <Input id="r-slug" v-model="form.slug" :disabled="editingRole?.is_system" required />
          <p v-if="form.errors.slug" class="text-xs text-destructive">{{ form.errors.slug }}</p>
        </div>
      </div>

      <div class="space-y-1.5">
        <Label for="r-desc">{{ t('roles.description') }}</Label>
        <Input id="r-desc" v-model="form.description" />
      </div>

      <div v-if="!editingRole?.is_system" class="space-y-2">
        <div class="flex items-center justify-between">
          <Label>{{ t('roles.permissionsHint') }}</Label>
          <div class="flex items-center gap-2">
            <Button type="button" variant="outline" size="sm" class="h-7 text-xs" @click="selectAllPermissions">
              {{ t('common.selectAll') }}
            </Button>
            <Button type="button" variant="ghost" size="sm" class="h-7 text-xs" @click="clearAllPermissions">
              {{ t('common.clear') }}
            </Button>
          </div>
        </div>
        <div class="rounded-md border p-3 space-y-3 max-h-72 overflow-y-auto">
          <div v-for="node in permissionTree" :key="node.id" class="space-y-1.5">
            <label class="flex items-center gap-2 font-medium text-sm cursor-pointer">
              <input
                type="checkbox"
                :checked="form.permission_ids.includes(node.id)"
                @change="toggleNodeWithChildren(node)"
              />
              <span>{{ node.name }}</span>
              <span class="text-xs font-mono text-muted-foreground">({{ node.code }})</span>
            </label>
            <div v-if="node.children?.length" class="pl-6 flex flex-wrap gap-3">
              <label
                v-for="child in node.children"
                :key="child.id"
                class="flex items-center gap-1.5 text-xs cursor-pointer"
              >
                <input
                  type="checkbox"
                  :checked="form.permission_ids.includes(child.id)"
                  @change="togglePerm(child.id)"
                />
                <span>{{ child.name }}</span>
              </label>
            </div>
          </div>
        </div>
      </div>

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
    :open="!!deletingRole"
    :message="t('roles.deleteConfirm', { name: deletingRole?.name ?? '' })"
    :loading="deleting"
    @close="deletingRole = null"
    @confirm="confirmDelete"
  />
</template>
