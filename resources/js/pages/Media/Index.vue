<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3'
import { Copy, Eye, FileIcon, Search, Trash2 } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/admin/ConfirmDialog.vue'
import FileUploader from '@/components/admin/FileUploader.vue'
import ImageLightbox, { type LightboxImage } from '@/components/admin/ImageLightbox.vue'
import PaginationBar from '@/components/admin/PaginationBar.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import { useAuth } from '@/composables/useAuth'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { MediaResource, PageResult } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  media: PageResult<MediaResource>
  filters: { search: string }
}>()

const { can } = useAuth()
const { t } = useI18n()
const search = ref(props.filters.search ?? '')
const deletingItem = ref<MediaResource | null>(null)
const deleting = ref(false)

const lightboxOpen = ref(false)
const lightboxIndex = ref(0)

const galleryImages = computed<LightboxImage[]>(() =>
  props.media.data
    .filter((m) => m.is_image)
    .map((m) => ({ url: m.url, name: m.original_name })),
)

function openLightbox(item: MediaResource) {
  const idx = galleryImages.value.findIndex((g) => g.url === item.url)
  if (idx >= 0) {
    lightboxIndex.value = idx
    lightboxOpen.value = true
  }
}

function applyFilters(page = 1) {
  router.get(
    '/admin/media',
    { search: search.value || undefined, page },
    { preserveState: true, replace: true },
  )
}

function onUploaded() {
  router.reload({ only: ['media'] })
}

async function copyUrl(url: string) {
  try {
    await navigator.clipboard.writeText(window.location.origin + url)
    toast.success(t('common.copied'))
  } catch {
    toast.error(t('common.copyFailed'))
  }
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`
}

function confirmDelete() {
  if (!deletingItem.value) return
  deleting.value = true
  router.delete(`/admin/media/${deletingItem.value.id}`, {
    onFinish: () => {
      deleting.value = false
      deletingItem.value = null
    },
  })
}
</script>

<template>
  <Head :title="t('media.title')" />

  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-bold tracking-tight">{{ t('media.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('media.subtitle') }}</p>
    </div>

    <Card class="p-4 sm:p-6 space-y-5">
      <FileUploader :label="t('media.uploadLabel')" :preview-image="false" @uploaded="onUploaded" />

      <div class="flex gap-3">
        <div class="relative flex-1 max-w-sm">
          <Search class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            v-model="search"
            :placeholder="t('media.searchPlaceholder')"
            class="pl-9"
            @keyup.enter="applyFilters(1)"
          />
        </div>
        <Button variant="secondary" @click="applyFilters(1)">{{ t('common.search') }}</Button>
      </div>

      <div v-if="media.data.length" class="grid gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        <Card v-for="item in media.data" :key="item.id" class="overflow-hidden flex flex-col">
          <div
            :class="[
              'h-36 bg-muted/40 flex items-center justify-center overflow-hidden border-b relative group',
              item.is_image ? 'cursor-zoom-in' : '',
            ]"
            @click="item.is_image && openLightbox(item)"
          >
            <img
              v-if="item.is_image"
              :src="item.url"
              :alt="item.original_name"
              class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-105"
            />
            <div
              v-if="item.is_image"
              class="absolute inset-0 bg-black/0 group-hover:bg-black/35 transition-colors flex items-center justify-center"
            >
              <Eye class="h-6 w-6 text-white opacity-0 group-hover:opacity-100 transition-opacity" />
            </div>
            <FileIcon v-else class="h-10 w-10 text-muted-foreground" />
          </div>
          <div class="p-3 space-y-2 flex-1 flex flex-col justify-between">
            <div>
              <p class="text-xs font-medium truncate" :title="item.original_name">
                {{ item.original_name }}
              </p>
              <p class="text-[11px] text-muted-foreground">
                {{ formatSize(item.size) }} · {{ item.user_name || t('common.system') }}
              </p>
            </div>
            <div class="flex items-center justify-end gap-1 pt-1">
              <Button variant="ghost" size="icon" class="h-7 w-7" :title="t('media.copyUrl')" @click="copyUrl(item.url)">
                <Copy class="h-3.5 w-3.5" />
              </Button>
              <Button
                v-if="can('media.delete')"
                variant="ghost"
                size="icon"
                class="h-7 w-7 text-destructive"
                :title="t('common.delete')"
                @click="deletingItem = item"
              >
                <Trash2 class="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        </Card>
      </div>
      <div v-else class="py-12 text-center text-sm text-muted-foreground border rounded-md">
        {{ t('media.empty') }}
      </div>

      <PaginationBar :meta="media.meta" @change="applyFilters" />
    </Card>
  </div>

  <ConfirmDialog
    :open="!!deletingItem"
    :message="t('media.deleteConfirm', { name: deletingItem?.original_name ?? '' })"
    :loading="deleting"
    @close="deletingItem = null"
    @confirm="confirmDelete"
  />

  <ImageLightbox
    :open="lightboxOpen"
    :images="galleryImages"
    :initial-index="lightboxIndex"
    @close="lightboxOpen = false"
  />
</template>
