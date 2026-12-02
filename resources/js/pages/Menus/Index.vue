<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { Loader2, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { computed, ref } from 'vue'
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
import type { MenuTreeItem } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  tree: MenuTreeItem[]
  flat: MenuTreeItem[]
}>()

const { can } = useAuth()
const { t } = useI18n()

interface FlatRow {
  item: MenuTreeItem
  depth: number
}

const rows = computed<FlatRow[]>(() => {
  const out: FlatRow[] = []
  const walk = (nodes: MenuTreeItem[], depth: number) => {
    for (const n of nodes) {
      out.push({ item: n, depth })
      if (n.children?.length) {
        walk(n.children, depth + 1)
      }
    }
  }
  walk(props.tree ?? [], 0)
  return out
})

const modalOpen = ref(false)
const editingItem = ref<MenuTreeItem | null>(null)

const form = useForm({
  parent_id: 0,
  type: 'menu' as 'directory' | 'menu' | 'button',
  name: '',
  code: '',
  path: '',
  icon: '',
  sort: 10,
  is_visible: true,
})

function openCreate(parentId = 0) {
  editingItem.value = null
  form.reset()
  form.clearErrors()
  form.parent_id = parentId
  form.type = parentId > 0 ? 'button' : 'menu'
  form.is_visible = parentId === 0
  modalOpen.value = true
}

function openEdit(item: MenuTreeItem) {
  editingItem.value = item
  form.clearErrors()
  form.parent_id = item.parent_id
  form.type = item.type
  form.name = item.name
  form.code = item.code
  form.path = item.path ?? ''
  form.icon = item.icon ?? ''
  form.sort = item.sort ?? 0
  form.is_visible = item.is_visible ?? true
  modalOpen.value = true
}

function submit() {
  if (editingItem.value) {
    form.put(`/admin/menus/${editingItem.value.id}`, {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  } else {
    form.post('/admin/menus', {
      onSuccess: () => {
        modalOpen.value = false
      },
    })
  }
}

const deletingItem = ref<MenuTreeItem | null>(null)
const deleting = ref(false)

function confirmDelete() {
  if (!deletingItem.value) return
  deleting.value = true
  router.delete(`/admin/menus/${deletingItem.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingItem.value = null
    },
  })
}
</script>

<template>
  <Head :title="t('menus.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('menus.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('menus.subtitle') }}</p>
      </div>
      <Button v-if="can('menus.create')" @click="openCreate(0)">
        <Plus class="h-4 w-4" />
        <span>{{ t('menus.createNode') }}</span>
      </Button>
    </div>

    <Card class="p-4 sm:p-6">
      <div class="overflow-x-auto rounded-md border">
        <table class="w-full text-sm">
          <thead class="bg-muted/50 text-muted-foreground border-b">
            <tr>
              <th class="h-10 px-4 text-left font-medium">{{ t('menus.colName') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('menus.colType') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('menus.colCode') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('menus.colPath') }}</th>
              <th class="h-10 px-4 text-left font-medium">{{ t('menus.colSort') }}</th>
              <th class="h-10 px-4 text-right font-medium">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="row in rows" :key="row.item.id" class="hover:bg-muted/30">
              <td class="px-4 py-3 font-medium">
                <span :style="{ paddingLeft: `${row.depth * 20}px` }" class="inline-flex items-center gap-1.5">
                  <span v-if="row.depth > 0" class="text-muted-foreground">└</span>
                  <span>{{ row.item.name }}</span>
                </span>
              </td>
              <td class="px-4 py-3">
                <Badge :variant="row.item.type === 'button' ? 'outline' : 'secondary'">
                  {{
                    row.item.type === 'button'
                      ? t('menus.typeButton')
                      : row.item.type === 'directory'
                        ? t('menus.typeDirectory')
                        : t('menus.typeMenu')
                  }}
                </Badge>
              </td>
              <td class="px-4 py-3 font-mono text-xs text-muted-foreground">{{ row.item.code }}</td>
              <td class="px-4 py-3 font-mono text-xs text-muted-foreground">{{ row.item.path || '-' }}</td>
              <td class="px-4 py-3 text-muted-foreground">{{ row.item.sort ?? 0 }}</td>
              <td class="px-4 py-3 text-right">
                <div class="inline-flex items-center gap-1">
                  <Button
                    v-if="can('menus.create') && row.item.type !== 'button'"
                    variant="ghost"
                    size="icon"
                    :title="t('menus.addChild')"
                    @click="openCreate(row.item.id)"
                  >
                    <Plus class="h-4 w-4" />
                  </Button>
                  <Button v-if="can('menus.update')" variant="ghost" size="icon" @click="openEdit(row.item)">
                    <Pencil class="h-4 w-4" />
                  </Button>
                  <Button
                    v-if="can('menus.delete')"
                    variant="ghost"
                    size="icon"
                    class="text-destructive"
                    @click="deletingItem = row.item"
                  >
                    <Trash2 class="h-4 w-4" />
                  </Button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </Card>
  </div>

  <ModalDialog
    :open="modalOpen"
    :title="editingItem ? t('menus.editNode') : t('menus.createNode')"
    @close="modalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <Label for="m-parent">{{ t('menus.parentNode') }}</Label>
          <select
            id="m-parent"
            v-model.number="form.parent_id"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option :value="0">{{ t('menus.rootNode') }}</option>
            <option v-for="p in flat.filter((f) => f.type !== 'button')" :key="p.id" :value="p.id">
              {{ p.name }} ({{ p.code }})
            </option>
          </select>
        </div>
        <div class="space-y-1.5">
          <Label for="m-type">{{ t('menus.colType') }}</Label>
          <select
            id="m-type"
            v-model="form.type"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option value="directory">{{ t('menus.typeDirectory') }}</option>
            <option value="menu">{{ t('menus.typeMenu') }}</option>
            <option value="button">{{ t('menus.typeButton') }}</option>
          </select>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <Label for="m-name">{{ t('menus.colName') }}</Label>
          <Input id="m-name" v-model="form.name" required />
          <p v-if="form.errors.name" class="text-xs text-destructive">{{ form.errors.name }}</p>
        </div>
        <div class="space-y-1.5">
          <Label for="m-code">{{ t('menus.colCode') }}</Label>
          <Input id="m-code" v-model="form.code" placeholder="e.g. orders.view" required />
          <p v-if="form.errors.code" class="text-xs text-destructive">{{ form.errors.code }}</p>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-3">
        <div class="space-y-1.5 sm:col-span-2">
          <Label for="m-path">{{ t('menus.colPath') }}</Label>
          <Input id="m-path" v-model="form.path" placeholder="/admin/orders" />
        </div>
        <div class="space-y-1.5">
          <Label for="m-sort">{{ t('menus.colSort') }}</Label>
          <Input id="m-sort" :model-value="form.sort" type="number" @update:model-value="form.sort = Number($event)" />
        </div>
      </div>

      <div class="space-y-1.5">
        <Label for="m-icon">{{ t('menus.iconLabel') }}</Label>
        <Input id="m-icon" v-model="form.icon" placeholder="LayoutDashboard / Users / Shield / Settings" />
      </div>

      <label class="flex items-center gap-2 text-sm cursor-pointer">
        <input v-model="form.is_visible" type="checkbox" />
        <span>{{ t('menus.visibleInSidebar') }}</span>
      </label>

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
    :open="!!deletingItem"
    :message="t('menus.deleteConfirm', { name: deletingItem?.name ?? '' })"
    :loading="deleting"
    @close="deletingItem = null"
    @confirm="confirmDelete"
  />
</template>
