<script setup lang="ts">
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import { useI18n } from '@/composables/useI18n'
import type { PageMeta } from '@/types/inertia'

defineProps<{
  meta: PageMeta
}>()

const emit = defineEmits<{
  change: [page: number]
}>()

const { t } = useI18n()
</script>

<template>
  <div class="flex items-center justify-between text-sm text-muted-foreground pt-4">
    <div>
      {{ t('common.pagination', { total: meta.total, page: meta.page, lastPage: meta.last_page }) }}
    </div>
    <div class="flex items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        :disabled="meta.page <= 1"
        @click="emit('change', meta.page - 1)"
      >
        <ChevronLeft class="h-4 w-4" />
        {{ t('common.prevPage') }}
      </Button>
      <Button
        variant="outline"
        size="sm"
        :disabled="meta.page >= meta.last_page"
        @click="emit('change', meta.page + 1)"
      >
        {{ t('common.nextPage') }}
        <ChevronRight class="h-4 w-4" />
      </Button>
    </div>
  </div>
</template>
