<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3'
import { CornerDownLeft, Moon, Search, Sun } from 'lucide-vue-next'
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from '@/composables/useI18n'
import { useTheme } from '@/composables/useTheme'
import type { MenuTreeItem, SharedProps } from '@/types/inertia'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const page = usePage<SharedProps>()
const { isDark, toggleTheme } = useTheme()
const { t, menuLabel } = useI18n()

const query = ref('')
const activeIndex = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)

interface CommandItem {
  id: string
  label: string
  hint: string
  action: () => void
}

const items = computed<CommandItem[]>(() => {
  const list: CommandItem[] = []
  const walk = (nodes: MenuTreeItem[]) => {
    for (const n of nodes) {
      if (n.path) {
        list.push({
          id: `menu-${n.id}`,
          label: menuLabel(n.code, n.name),
          hint: n.path,
          action: () => {
            emit('close')
            router.visit(n.path!)
          },
        })
      }
      if (n.children?.length) walk(n.children)
    }
  }
  walk(page.props.menus ?? [])

  list.push({
    id: 'action-theme',
    label: isDark.value ? t('cmd.switchLight') : t('cmd.switchDark'),
    hint: t('cmd.theme'),
    action: () => {
      toggleTheme()
      emit('close')
    },
  })

  const kw = query.value.trim().toLowerCase()
  if (!kw) return list
  return list.filter(
    (item) => item.label.toLowerCase().includes(kw) || item.hint.toLowerCase().includes(kw),
  )
})

watch(
  () => props.open,
  async (val) => {
    if (val) {
      query.value = ''
      activeIndex.value = 0
      await nextTick()
      inputRef.value?.focus()
    }
  },
)

watch(query, () => {
  activeIndex.value = 0
})

function onKeyDown(e: KeyboardEvent) {
  if (!props.open) return
  if (e.key === 'Escape') {
    emit('close')
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (items.value.length) activeIndex.value = (activeIndex.value + 1) % items.value.length
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (items.value.length) {
      activeIndex.value = (activeIndex.value - 1 + items.value.length) % items.value.length
    }
  } else if (e.key === 'Enter') {
    e.preventDefault()
    items.value[activeIndex.value]?.action()
  }
}

onMounted(() => window.addEventListener('keydown', onKeyDown))
onUnmounted(() => window.removeEventListener('keydown', onKeyDown))
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50 flex items-start justify-center pt-[15vh] p-4">
      <div class="fixed inset-0 bg-black/50 backdrop-blur-[1px]" @click="emit('close')" />
      <div class="relative z-10 w-full max-w-lg rounded-xl border bg-card text-card-foreground shadow-xl overflow-hidden">
        <div class="flex items-center border-b px-4">
          <Search class="h-4 w-4 text-muted-foreground shrink-0" />
          <input
            ref="inputRef"
            v-model="query"
            :placeholder="t('cmd.placeholder')"
            class="h-12 w-full bg-transparent px-3 text-sm outline-none placeholder:text-muted-foreground"
          />
          <kbd class="rounded border bg-muted px-1.5 py-0.5 text-[10px] font-mono text-muted-foreground">
            ESC
          </kbd>
        </div>

        <div class="max-h-72 overflow-y-auto p-2">
          <button
            v-for="(item, idx) in items"
            :key="item.id"
            type="button"
            :class="[
              'w-full flex items-center justify-between rounded-md px-3 py-2.5 text-sm transition-colors cursor-pointer',
              idx === activeIndex ? 'bg-accent text-accent-foreground' : 'hover:bg-accent/50',
            ]"
            @mouseenter="activeIndex = idx"
            @click="item.action()"
          >
            <span class="flex items-center gap-2 font-medium">
              <Sun v-if="item.id === 'action-theme' && isDark" class="h-4 w-4" />
              <Moon v-else-if="item.id === 'action-theme' && !isDark" class="h-4 w-4" />
              <span>{{ item.label }}</span>
            </span>
            <span class="flex items-center gap-1.5 text-xs font-mono text-muted-foreground">
              <span>{{ item.hint }}</span>
              <CornerDownLeft v-if="idx === activeIndex" class="h-3 w-3" />
            </span>
          </button>

          <div v-if="!items.length" class="py-8 text-center text-sm text-muted-foreground">
            {{ t('cmd.empty') }}
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
