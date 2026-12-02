<script setup lang="ts">
import { Loader2, UploadCloud, X } from 'lucide-vue-next'
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import Button from '@/components/ui/button/Button.vue'
import { useI18n } from '@/composables/useI18n'
import type { MediaResource } from '@/types/inertia'

const props = withDefaults(
  defineProps<{
    modelValue?: string
    accept?: string
    label?: string
    previewImage?: boolean
  }>(),
  {
    modelValue: '',
    accept: 'image/*,.pdf,.txt,.csv,.zip',
    label: '',
    previewImage: true,
  },
)

const emit = defineEmits<{
  'update:modelValue': [url: string]
  uploaded: [media: MediaResource]
}>()

const { t } = useI18n()
const uploading = ref(false)
const dragging = ref(false)
const inputRef = ref<HTMLInputElement | null>(null)

function readCsrfCookie(): string {
  const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/)
  return match ? decodeURIComponent(match[1]) : ''
}

async function uploadFile(file: File) {
  uploading.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)

    const res = await fetch('/admin/media/upload', {
      method: 'POST',
      headers: {
        'X-XSRF-TOKEN': readCsrfCookie(),
      },
      body: fd,
    })

    const data = await res.json()
    if (!res.ok) {
      toast.error(data.message || t('common.uploadFailed'))
      return
    }

    const media = data as MediaResource
    emit('update:modelValue', media.url)
    emit('uploaded', media)
    toast.success(t('common.uploadSuccess', { name: media.original_name }))
  } catch {
    toast.error(t('common.networkError'))
  } finally {
    uploading.value = false
    if (inputRef.value) inputRef.value.value = ''
  }
}

function onFileChange(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (file) void uploadFile(file)
}

function onDrop(e: DragEvent) {
  dragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) void uploadFile(file)
}
</script>

<template>
  <div class="space-y-2">
    <div
      :class="[
        'relative rounded-lg border-2 border-dashed p-4 transition-colors flex items-center gap-4',
        dragging ? 'border-primary bg-primary/5' : 'border-border hover:border-primary/50',
      ]"
      @dragover.prevent="dragging = true"
      @dragleave.prevent="dragging = false"
      @drop.prevent="onDrop"
    >
      <img
        v-if="previewImage && props.modelValue"
        :src="props.modelValue"
        alt="preview"
        class="h-14 w-14 rounded-md object-cover border shrink-0"
      />
      <div
        v-else
        class="h-12 w-12 rounded-md bg-muted flex items-center justify-center text-muted-foreground shrink-0"
      >
        <Loader2 v-if="uploading" class="h-5 w-5 animate-spin" />
        <UploadCloud v-else class="h-5 w-5" />
      </div>

      <div class="flex-1 min-w-0">
        <p class="text-sm font-medium truncate">
          {{ uploading ? t('common.uploading') : props.label || t('common.uploadDefaultLabel') }}
        </p>
        <p v-if="props.modelValue" class="text-xs font-mono text-muted-foreground truncate">
          {{ props.modelValue }}
        </p>
        <p v-else class="text-xs text-muted-foreground">{{ t('common.uploadHint') }}</p>
      </div>

      <div class="flex items-center gap-1.5 shrink-0">
        <input
          ref="inputRef"
          type="file"
          :accept="props.accept"
          class="hidden"
          @change="onFileChange"
        />
        <Button type="button" variant="outline" size="sm" :disabled="uploading" @click="inputRef?.click()">
          {{ t('common.selectFile') }}
        </Button>
        <Button
          v-if="props.modelValue"
          type="button"
          variant="ghost"
          size="icon"
          class="h-8 w-8"
          @click="emit('update:modelValue', '')"
        >
          <X class="h-4 w-4" />
        </Button>
      </div>
    </div>
  </div>
</template>
