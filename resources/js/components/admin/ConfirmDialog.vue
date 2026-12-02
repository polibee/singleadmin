<script setup lang="ts">
import ModalDialog from '@/components/admin/ModalDialog.vue'
import Button from '@/components/ui/button/Button.vue'
import { useI18n } from '@/composables/useI18n'

defineProps<{
  open: boolean
  title?: string
  message: string
  confirmText?: string
  loading?: boolean
}>()

const emit = defineEmits<{
  close: []
  confirm: []
}>()

const { t } = useI18n()
</script>

<template>
  <ModalDialog
    :open="open"
    :title="title || t('common.confirmTitle')"
    max-width-class="max-w-sm"
    @close="emit('close')"
  >
    <div class="space-y-5">
      <p class="text-sm text-muted-foreground">{{ message }}</p>
      <div class="flex justify-end gap-2">
        <Button variant="outline" :disabled="loading" @click="emit('close')">
          {{ t('common.cancel') }}
        </Button>
        <Button variant="destructive" :disabled="loading" @click="emit('confirm')">
          {{ confirmText || t('common.confirmDelete') }}
        </Button>
      </div>
    </div>
  </ModalDialog>
</template>
