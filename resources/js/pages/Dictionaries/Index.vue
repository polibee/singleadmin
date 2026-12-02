<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3'
import { BookOpen, Loader2, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { computed, ref, watch } from 'vue'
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
import type { DictionaryItemResource, DictionaryResource } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  dictionaries: DictionaryResource[]
}>()

const { can } = useAuth()
const { t } = useI18n()

const selectedId = ref<number>(props.dictionaries[0]?.id ?? 0)
watch(
  () => props.dictionaries,
  (list) => {
    if (!list.some((d) => d.id === selectedId.value)) {
      selectedId.value = list[0]?.id ?? 0
    }
  },
)

const activeDict = computed(
  () => props.dictionaries.find((d) => d.id === selectedId.value) ?? null,
)

// Dictionary type modal
const typeModalOpen = ref(false)
const editingDict = ref<DictionaryResource | null>(null)
const typeForm = useForm({ name: '', code: '', description: '' })

function openCreateType() {
  editingDict.value = null
  typeForm.reset()
  typeForm.clearErrors()
  typeModalOpen.value = true
}

function openEditType(d: DictionaryResource) {
  editingDict.value = d
  typeForm.clearErrors()
  typeForm.name = d.name
  typeForm.code = d.code
  typeForm.description = d.description
  typeModalOpen.value = true
}

function submitType() {
  if (editingDict.value) {
    typeForm.put(`/admin/dictionaries/${editingDict.value.id}`, {
      onSuccess: () => {
        typeModalOpen.value = false
      },
    })
  } else {
    typeForm.post('/admin/dictionaries', {
      onSuccess: () => {
        typeModalOpen.value = false
      },
    })
  }
}

// Dictionary item modal
const itemModalOpen = ref(false)
const editingItem = ref<DictionaryItemResource | null>(null)
const itemForm = useForm({
  dictionary_id: 0,
  label: '',
  value: '',
  badge_color: 'secondary',
  sort: 1,
  is_active: true,
})

function openCreateItem() {
  if (!activeDict.value) return
  editingItem.value = null
  itemForm.reset()
  itemForm.clearErrors()
  itemForm.dictionary_id = activeDict.value.id
  itemForm.badge_color = 'secondary'
  itemForm.is_active = true
  itemModalOpen.value = true
}

function openEditItem(it: DictionaryItemResource) {
  editingItem.value = it
  itemForm.clearErrors()
  itemForm.dictionary_id = it.dictionary_id
  itemForm.label = it.label
  itemForm.value = it.value
  itemForm.badge_color = it.badge_color || 'secondary'
  itemForm.sort = it.sort
  itemForm.is_active = it.is_active
  itemModalOpen.value = true
}

function submitItem() {
  if (editingItem.value) {
    itemForm.put(`/admin/dictionary-items/${editingItem.value.id}`, {
      onSuccess: () => {
        itemModalOpen.value = false
      },
    })
  } else {
    itemForm.post('/admin/dictionary-items', {
      onSuccess: () => {
        itemModalOpen.value = false
      },
    })
  }
}

const deletingType = ref<DictionaryResource | null>(null)
const deletingItem = ref<DictionaryItemResource | null>(null)
const deleting = ref(false)

function confirmDeleteType() {
  if (!deletingType.value) return
  deleting.value = true
  router.delete(`/admin/dictionaries/${deletingType.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingType.value = null
    },
  })
}

function confirmDeleteItem() {
  if (!deletingItem.value) return
  deleting.value = true
  router.delete(`/admin/dictionary-items/${deletingItem.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingItem.value = null
    },
  })
}

function resolveBadgeVariant(color: string): 'default' | 'secondary' | 'destructive' | 'outline' {
  if (color === 'default' || color === 'destructive' || color === 'outline') return color
  return 'secondary'
}
</script>

<template>
  <Head :title="t('dictionaries.title')" />

  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">{{ t('dictionaries.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('dictionaries.subtitle') }}</p>
      </div>
      <Button v-if="can('dictionaries.manage')" @click="openCreateType">
        <Plus class="h-4 w-4" />
        <span>{{ t('dictionaries.createType') }}</span>
      </Button>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <!-- Left: Dictionary types -->
      <Card class="p-4 space-y-2">
        <div
          v-for="d in dictionaries"
          :key="d.id"
          :class="[
            'rounded-lg border p-3 cursor-pointer flex items-start justify-between gap-2',
            d.id === selectedId ? 'border-primary bg-primary/5' : 'hover:bg-muted/40',
          ]"
          @click="selectedId = d.id"
        >
          <div class="min-w-0">
            <div class="font-medium text-sm flex items-center gap-1.5">
              <BookOpen class="h-3.5 w-3.5 text-primary shrink-0" />
              <span class="truncate">{{ d.name }}</span>
            </div>
            <div class="text-xs font-mono text-muted-foreground">{{ d.code }}</div>
            <p v-if="d.description" class="text-xs text-muted-foreground mt-1 line-clamp-1">
              {{ d.description }}
            </p>
          </div>
          <div v-if="can('dictionaries.manage')" class="flex items-center gap-0.5 shrink-0" @click.stop>
            <Button variant="ghost" size="icon" class="h-7 w-7" @click="openEditType(d)">
              <Pencil class="h-3.5 w-3.5" />
            </Button>
            <Button variant="ghost" size="icon" class="h-7 w-7 text-destructive" @click="deletingType = d">
              <Trash2 class="h-3.5 w-3.5" />
            </Button>
          </div>
        </div>
        <p v-if="!dictionaries.length" class="py-8 text-center text-sm text-muted-foreground">
          {{ t('common.noData') }}
        </p>
      </Card>

      <!-- Right: Dictionary items -->
      <Card class="p-4 sm:p-6 lg:col-span-2 space-y-4">
        <template v-if="activeDict">
          <div class="flex items-center justify-between gap-2">
            <div>
              <h2 class="font-semibold">{{ activeDict.name }}</h2>
              <p class="text-xs font-mono text-muted-foreground">{{ activeDict.code }}</p>
            </div>
            <Button v-if="can('dictionaries.manage')" size="sm" @click="openCreateItem">
              <Plus class="h-4 w-4" />
              <span>{{ t('dictionaries.createItem') }}</span>
            </Button>
          </div>

          <div class="overflow-x-auto rounded-md border">
            <table class="w-full text-sm">
              <thead class="bg-muted/50 text-muted-foreground border-b">
                <tr>
                  <th class="h-10 px-4 text-left font-medium">{{ t('dictionaries.itemLabel') }}</th>
                  <th class="h-10 px-4 text-left font-medium">{{ t('dictionaries.itemValue') }}</th>
                  <th class="h-10 px-4 text-left font-medium">{{ t('dictionaries.sort') }}</th>
                  <th class="h-10 px-4 text-left font-medium">{{ t('common.status') }}</th>
                  <th class="h-10 px-4 text-right font-medium">{{ t('common.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y">
                <tr v-for="it in activeDict.items" :key="it.id" class="hover:bg-muted/30">
                  <td class="px-4 py-3">
                    <Badge :variant="resolveBadgeVariant(it.badge_color)">{{ it.label }}</Badge>
                  </td>
                  <td class="px-4 py-3 font-mono text-xs">{{ it.value }}</td>
                  <td class="px-4 py-3 text-muted-foreground">{{ it.sort }}</td>
                  <td class="px-4 py-3">
                    <Badge :variant="it.is_active ? 'outline' : 'destructive'">
                      {{ it.is_active ? t('common.active') : t('common.inactive') }}
                    </Badge>
                  </td>
                  <td class="px-4 py-3 text-right">
                    <div v-if="can('dictionaries.manage')" class="inline-flex items-center gap-1">
                      <Button variant="ghost" size="icon" @click="openEditItem(it)">
                        <Pencil class="h-4 w-4" />
                      </Button>
                      <Button variant="ghost" size="icon" class="text-destructive" @click="deletingItem = it">
                        <Trash2 class="h-4 w-4" />
                      </Button>
                    </div>
                  </td>
                </tr>
                <tr v-if="!activeDict.items.length">
                  <td colspan="5" class="px-4 py-8 text-center text-muted-foreground">
                    {{ t('common.noData') }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
        <p v-else class="py-12 text-center text-sm text-muted-foreground">
          {{ t('dictionaries.selectHint') }}
        </p>
      </Card>
    </div>
  </div>

  <ModalDialog
    :open="typeModalOpen"
    :title="editingDict ? t('dictionaries.editType') : t('dictionaries.createType')"
    @close="typeModalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submitType">
      <div class="space-y-1.5">
        <Label for="d-name">{{ t('dictionaries.typeName') }}</Label>
        <Input id="d-name" v-model="typeForm.name" required />
      </div>
      <div class="space-y-1.5">
        <Label for="d-code">{{ t('dictionaries.typeCode') }}</Label>
        <Input id="d-code" v-model="typeForm.code" placeholder="e.g. order_status" required />
      </div>
      <div class="space-y-1.5">
        <Label for="d-desc">{{ t('dictionaries.description') }}</Label>
        <Input id="d-desc" v-model="typeForm.description" />
      </div>
      <div class="flex justify-end gap-2">
        <Button type="button" variant="outline" @click="typeModalOpen = false">{{ t('common.cancel') }}</Button>
        <Button type="submit" :disabled="typeForm.processing">
          <Loader2 v-if="typeForm.processing" class="h-4 w-4 animate-spin" />
          <span>{{ t('common.save') }}</span>
        </Button>
      </div>
    </form>
  </ModalDialog>

  <ModalDialog
    :open="itemModalOpen"
    :title="editingItem ? t('dictionaries.editItem') : t('dictionaries.createItem')"
    @close="itemModalOpen = false"
  >
    <form class="space-y-4" @submit.prevent="submitItem">
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <Label for="di-label">{{ t('dictionaries.itemLabel') }}</Label>
          <Input id="di-label" v-model="itemForm.label" required />
        </div>
        <div class="space-y-1.5">
          <Label for="di-val">{{ t('dictionaries.itemValue') }}</Label>
          <Input id="di-val" v-model="itemForm.value" required />
        </div>
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <Label for="di-color">{{ t('dictionaries.badgeColor') }}</Label>
          <select
            id="di-color"
            v-model="itemForm.badge_color"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
          >
            <option value="default">default</option>
            <option value="secondary">secondary</option>
            <option value="outline">outline</option>
            <option value="destructive">destructive</option>
          </select>
        </div>
        <div class="space-y-1.5">
          <Label for="di-sort">{{ t('dictionaries.sort') }}</Label>
          <Input id="di-sort" :model-value="itemForm.sort" type="number" @update:model-value="itemForm.sort = Number($event)" />
        </div>
      </div>
      <label class="flex items-center gap-2 text-sm cursor-pointer">
        <input v-model="itemForm.is_active" type="checkbox" />
        <span>{{ t('common.active') }}</span>
      </label>
      <div class="flex justify-end gap-2">
        <Button type="button" variant="outline" @click="itemModalOpen = false">{{ t('common.cancel') }}</Button>
        <Button type="submit" :disabled="itemForm.processing">
          <Loader2 v-if="itemForm.processing" class="h-4 w-4 animate-spin" />
          <span>{{ t('common.save') }}</span>
        </Button>
      </div>
    </form>
  </ModalDialog>

  <ConfirmDialog
    :open="!!deletingType"
    :message="t('dictionaries.deleteTypeConfirm', { name: deletingType?.name ?? '' })"
    :loading="deleting"
    @close="deletingType = null"
    @confirm="confirmDeleteType"
  />
  <ConfirmDialog
    :open="!!deletingItem"
    :message="t('dictionaries.deleteItemConfirm', { label: deletingItem?.label ?? '' })"
    :loading="deleting"
    @close="deletingItem = null"
    @confirm="confirmDeleteItem"
  />
</template>
