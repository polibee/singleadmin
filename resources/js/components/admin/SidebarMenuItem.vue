<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { ChevronDown, ChevronRight } from 'lucide-vue-next'
import { type Component, computed, ref, watch } from 'vue'
import { useI18n } from '@/composables/useI18n'
import type { MenuTreeItem } from '@/types/inertia'

defineOptions({ name: 'SidebarMenuItem' })

const props = defineProps<{
  item: MenuTreeItem
  collapsed: boolean
  currentUrl: string
  resolveIcon: (name?: string) => Component
  depth?: number
}>()

const emit = defineEmits<{
  navigate: []
}>()

const { menuLabel } = useI18n()

const hasChildren = computed(
  () => (props.item.children?.length ?? 0) > 0 || props.item.type === 'directory',
)

function isPathActive(path?: string): boolean {
  if (!path) return false
  const cleanUrl = props.currentUrl.split('?')[0]
  if (path === '/admin') {
    return cleanUrl === '/admin' || cleanUrl === '/admin/'
  }
  return cleanUrl.startsWith(path)
}

function hasActiveDescendant(node: MenuTreeItem): boolean {
  if (isPathActive(node.path)) return true
  return (node.children ?? []).some((child) => hasActiveDescendant(child))
}

const expanded = ref(hasActiveDescendant(props.item))

watch(
  () => props.currentUrl,
  () => {
    if (hasActiveDescendant(props.item)) {
      expanded.value = true
    }
  },
)
</script>

<template>
  <div v-if="hasChildren" class="space-y-0.5">
    <button
      type="button"
      :title="collapsed ? menuLabel(item.code, item.name) : undefined"
      :class="[
        'w-full flex items-center justify-between gap-2 rounded-md px-3 py-2 text-sm font-medium outline-none cursor-pointer',
        hasActiveDescendant(item)
          ? 'text-foreground bg-accent/60'
          : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground',
      ]"
      @click="expanded = !expanded"
    >
      <span class="flex items-center gap-3 min-w-0">
        <component :is="resolveIcon(item.icon)" class="h-4 w-4 shrink-0" />
        <span v-if="!collapsed" class="truncate">{{ menuLabel(item.code, item.name) }}</span>
      </span>
      <template v-if="!collapsed">
        <ChevronDown v-if="expanded" class="h-3.5 w-3.5 shrink-0 opacity-70" />
        <ChevronRight v-else class="h-3.5 w-3.5 shrink-0 opacity-70" />
      </template>
    </button>

    <div
      v-if="expanded && !collapsed && item.children?.length"
      class="pl-4 ml-3 border-l space-y-0.5"
    >
      <SidebarMenuItem
        v-for="child in item.children"
        :key="child.id"
        :item="child"
        :collapsed="collapsed"
        :current-url="currentUrl"
        :resolve-icon="resolveIcon"
        :depth="(depth ?? 0) + 1"
        @navigate="emit('navigate')"
      />
    </div>
  </div>

  <Link
    v-else
    :href="item.path || '/admin'"
    :title="collapsed ? menuLabel(item.code, item.name) : undefined"
    :class="[
      'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium outline-none',
      isPathActive(item.path)
        ? 'bg-primary text-primary-foreground shadow-xs'
        : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground',
    ]"
    @click="emit('navigate')"
  >
    <component :is="resolveIcon(item.icon)" class="h-4 w-4 shrink-0" />
    <span v-if="!collapsed" class="truncate">{{ menuLabel(item.code, item.name) }}</span>
  </Link>
</template>
