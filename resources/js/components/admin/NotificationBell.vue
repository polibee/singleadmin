<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3'
import { Bell, CheckCheck } from 'lucide-vue-next'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import { useI18n } from '@/composables/useI18n'
import type { SharedProps } from '@/types/inertia'

const page = usePage<SharedProps>()
const { t } = useI18n()
const open = ref(false)
const wrapperRef = ref<HTMLElement | null>(null)

const unreadCount = computed(() => page.props.notifications?.unreadCount ?? 0)
const items = computed(() => page.props.notifications?.items ?? [])

function markRead(id: number) {
  router.post(`/admin/notifications/${id}/read`, {}, { preserveScroll: true })
}

function markAllRead() {
  router.post('/admin/notifications/read-all', {}, { preserveScroll: true })
}

function onClickOutside(e: MouseEvent) {
  if (open.value && wrapperRef.value && !wrapperRef.value.contains(e.target as Node)) {
    open.value = false
  }
}

onMounted(() => document.addEventListener('click', onClickOutside))
onUnmounted(() => document.removeEventListener('click', onClickOutside))
</script>

<template>
  <div ref="wrapperRef" class="relative">
    <Button
      variant="ghost"
      size="icon"
      class="relative"
      :aria-label="t('announcements.bellTitle')"
      @click="open = !open"
    >
      <Bell class="h-4 w-4" />
      <span
        v-if="unreadCount > 0"
        class="absolute -top-0.5 -right-0.5 min-w-4 h-4 px-1 rounded-full bg-destructive text-destructive-foreground text-[10px] font-bold flex items-center justify-center"
      >
        {{ unreadCount > 9 ? '9+' : unreadCount }}
      </span>
    </Button>

    <div
      v-if="open"
      class="absolute right-0 mt-2 w-80 sm:w-96 rounded-xl border bg-card text-card-foreground shadow-lg z-50 overflow-hidden"
    >
      <div class="flex items-center justify-between border-b px-4 py-3">
        <span class="font-semibold text-sm">{{ t('announcements.bellTitle') }}</span>
        <Button
          v-if="unreadCount > 0"
          variant="ghost"
          size="sm"
          class="h-7 text-xs gap-1"
          @click="markAllRead"
        >
          <CheckCheck class="h-3.5 w-3.5" />
          <span>{{ t('announcements.markAllRead') }}</span>
        </Button>
      </div>

      <div class="max-h-80 overflow-y-auto divide-y">
        <div
          v-for="item in items"
          :key="item.id"
          :class="['p-3.5 space-y-1.5', !item.is_read ? 'bg-primary/5' : '']"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-center gap-1.5 min-w-0">
              <span v-if="!item.is_read" class="h-2 w-2 rounded-full bg-primary shrink-0" />
              <span class="font-medium text-xs truncate">{{ item.title }}</span>
            </div>
            <Badge
              :variant="item.level === 'warning' ? 'destructive' : item.level === 'success' ? 'default' : 'secondary'"
              class="shrink-0 text-[10px]"
            >
              {{ item.level }}
            </Badge>
          </div>
          <p class="text-xs text-muted-foreground line-clamp-2">{{ item.content }}</p>
          <div class="flex items-center justify-between pt-1">
            <span class="text-[10px] text-muted-foreground">
              {{ new Date(item.created_at).toLocaleDateString() }}
            </span>
            <button
              v-if="!item.is_read"
              type="button"
              class="text-[11px] text-primary hover:underline cursor-pointer"
              @click="markRead(item.id)"
            >
              {{ t('announcements.markRead') }}
            </button>
          </div>
        </div>

        <div v-if="!items.length" class="py-8 text-center text-xs text-muted-foreground">
          {{ t('announcements.noNotifications') }}
        </div>
      </div>

      <div class="border-t px-4 py-2 text-center bg-muted/20">
        <Link
          href="/admin/announcements"
          class="text-xs text-primary hover:underline"
          @click="open = false"
        >
          {{ t('dashboard.viewAll') }}
        </Link>
      </div>
    </div>
  </div>
</template>
