<script setup lang="ts">
import { X } from 'lucide-vue-next'
import { onMounted, onUnmounted } from 'vue'
import Button from '@/components/ui/button/Button.vue'

const props = defineProps<{
  open: boolean
  title: string
  description?: string
  maxWidthClass?: string
}>()

const emit = defineEmits<{
  close: []
}>()

function onKeyDown(e: KeyboardEvent) {
  if (props.open && e.key === 'Escape') {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKeyDown))
onUnmounted(() => window.removeEventListener('keydown', onKeyDown))
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div class="fixed inset-0 bg-black/50 backdrop-blur-[1px]" @click="emit('close')" />
      <div
        :class="[
          'relative z-10 w-full rounded-xl border bg-card text-card-foreground shadow-lg max-h-[90vh] flex flex-col',
          maxWidthClass || 'max-w-lg',
        ]"
      >
        <div class="flex items-start justify-between gap-4 border-b px-6 py-4">
          <div class="space-y-1">
            <h3 class="text-base font-semibold leading-none">{{ title }}</h3>
            <p v-if="description" class="text-xs text-muted-foreground">{{ description }}</p>
          </div>
          <Button variant="ghost" size="icon" class="h-7 w-7" @click="emit('close')">
            <X class="h-4 w-4" />
          </Button>
        </div>
        <div class="p-6 overflow-y-auto flex-1">
          <slot />
        </div>
      </div>
    </div>
  </Teleport>
</template>
