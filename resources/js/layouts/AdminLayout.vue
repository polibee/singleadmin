<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3'
import {
  Bell,
  BookOpen,
  ChevronRight,
  Clock,
  FileText,
  FolderCog,
  History,
  Image,
  Languages,
  LayoutDashboard,
  ListTree,
  LogOut,
  Menu,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  Search,
  Settings,
  Shield,
  ShieldCheck,
  Sun,
  UserCircle,
  Users,
  X,
} from 'lucide-vue-next'
import { type Component, computed, onMounted, onUnmounted, ref } from 'vue'
import { Toaster } from 'vue-sonner'
import CommandPalette from '@/components/admin/CommandPalette.vue'
import NotificationBell from '@/components/admin/NotificationBell.vue'
import SidebarMenuItem from '@/components/admin/SidebarMenuItem.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import { useAuth } from '@/composables/useAuth'
import { useFlash } from '@/composables/useFlash'
import { useI18n } from '@/composables/useI18n'
import { useTheme } from '@/composables/useTheme'
import type { MenuTreeItem, SharedProps } from '@/types/inertia'

useFlash()
const { isDark, toggleTheme } = useTheme()
const { locale, toggleLocale, t, menuLabel } = useI18n()
const { user } = useAuth()
const page = usePage<SharedProps>()

const appName = computed(
  () => page.props.settings?.site_name || page.props.app?.name || 'Go SingleAdmin',
)
const menus = computed(() => page.props.menus ?? [])
const currentUrl = computed(() => page.url)

const breadcrumbs = computed<Array<{ name: string; path?: string }>>(() => {
  const pathOnly = currentUrl.value.split('?')[0]
  if (pathOnly === '/admin' || pathOnly === '/admin/') {
    return [{ name: t('nav.dashboard'), path: '/admin' }]
  }
  const trail: Array<{ name: string; path?: string }> = [{ name: t('nav.dashboard'), path: '/admin' }]
  const findPath = (nodes: MenuTreeItem[], parents: MenuTreeItem[]): MenuTreeItem[] | null => {
    for (const n of nodes) {
      if (n.path && n.path !== '/admin' && pathOnly.startsWith(n.path)) {
        return [...parents, n]
      }
      if (n.children?.length) {
        const found = findPath(n.children, [...parents, n])
        if (found) return found
      }
    }
    return null
  }
  const chain = findPath(menus.value, [])
  if (chain) {
    for (const node of chain) {
      trail.push({ name: menuLabel(node.code, node.name), path: node.path || undefined })
    }
  }
  return trail
})

const sidebarCollapsed = ref(false)
const mobileMenuOpen = ref(false)
const paletteOpen = ref(false)

function handleGlobalShortcut(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    paletteOpen.value = !paletteOpen.value
  }
}

onMounted(() => window.addEventListener('keydown', handleGlobalShortcut))
onUnmounted(() => window.removeEventListener('keydown', handleGlobalShortcut))

const iconMap: Record<string, Component> = {
  LayoutDashboard,
  ListTree,
  UserCircle,
  Users,
  Shield,
  Settings,
  FileText,
  Image,
  FolderCog,
  BookOpen,
  Bell,
  History,
  Clock,
}

function resolveIcon(name?: string): Component {
  return (name && iconMap[name]) || LayoutDashboard
}

function logout() {
  router.post('/admin/logout')
}
</script>

<template>
  <div class="min-h-screen bg-muted/20 text-foreground flex">
    <Teleport to="body">
      <Toaster position="top-right" rich-colors close-button :theme="isDark ? 'dark' : 'light'" />
    </Teleport>

    <!-- Desktop Sidebar -->
    <aside
      :class="[
        'hidden md:flex flex-col border-r bg-card transition-all duration-200 shrink-0 sticky top-0 h-screen',
        sidebarCollapsed ? 'w-16' : 'w-60',
      ]"
    >
      <div class="h-14 border-b px-4 flex items-center gap-2.5">
        <div class="h-8 w-8 rounded-lg bg-primary text-primary-foreground flex items-center justify-center shrink-0">
          <ShieldCheck class="h-4 w-4" />
        </div>
        <span v-if="!sidebarCollapsed" class="font-semibold text-sm truncate">{{ appName }}</span>
      </div>

      <nav class="flex-1 p-3 space-y-1 overflow-y-auto">
        <SidebarMenuItem
          v-for="item in menus"
          :key="item.id"
          :item="item"
          :collapsed="sidebarCollapsed"
          :current-url="currentUrl"
          :resolve-icon="resolveIcon"
        />
      </nav>

      <div class="border-t p-3">
        <Button
          variant="ghost"
          class="w-full justify-start gap-3 text-muted-foreground hover:text-destructive"
          @click="logout"
        >
          <LogOut class="h-4 w-4 shrink-0" />
          <span v-if="!sidebarCollapsed">{{ t('nav.logout') }}</span>
        </Button>
      </div>
    </aside>

    <!-- Mobile Drawer -->
    <div v-if="mobileMenuOpen" class="fixed inset-0 z-50 md:hidden flex">
      <div class="fixed inset-0 bg-black/50" @click="mobileMenuOpen = false" />
      <aside class="relative w-64 max-w-[80vw] bg-card border-r flex flex-col z-10">
        <div class="h-14 border-b px-4 flex items-center justify-between">
          <div class="flex items-center gap-2 font-semibold text-sm">
            <ShieldCheck class="h-4 w-4" />
            <span>{{ appName }}</span>
          </div>
          <Button variant="ghost" size="icon" @click="mobileMenuOpen = false">
            <X class="h-4 w-4" />
          </Button>
        </div>
        <nav class="flex-1 p-3 space-y-1 overflow-y-auto">
          <SidebarMenuItem
            v-for="item in menus"
            :key="item.id"
            :item="item"
            :collapsed="false"
            :current-url="currentUrl"
            :resolve-icon="resolveIcon"
            @navigate="mobileMenuOpen = false"
          />
        </nav>
        <div class="border-t p-3">
          <Button
            variant="ghost"
            class="w-full justify-start gap-3 text-muted-foreground hover:text-destructive"
            @click="logout"
          >
            <LogOut class="h-4 w-4 shrink-0" />
            <span>{{ t('nav.logout') }}</span>
          </Button>
        </div>
      </aside>
    </div>

    <!-- Main Content Area -->
    <div class="flex-1 flex flex-col min-w-0">
      <header class="h-14 border-b bg-card/80 backdrop-blur px-4 md:px-6 flex items-center justify-between sticky top-0 z-30">
        <div class="flex items-center gap-2">
          <Button variant="ghost" size="icon" class="md:hidden" @click="mobileMenuOpen = true">
            <Menu class="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="hidden md:inline-flex"
            @click="sidebarCollapsed = !sidebarCollapsed"
            :aria-label="t('nav.collapseSidebar')"
          >
            <PanelLeftOpen v-if="sidebarCollapsed" class="h-4 w-4" />
            <PanelLeftClose v-else class="h-4 w-4" />
          </Button>
          <button
            type="button"
            class="hidden sm:flex items-center gap-2 rounded-md border bg-muted/40 px-3 py-1.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground transition-colors cursor-pointer"
            @click="paletteOpen = true"
          >
            <Search class="h-3.5 w-3.5" />
            <span>{{ t('nav.searchPlaceholder') }}</span>
            <kbd class="ml-2 rounded border bg-background px-1.5 py-0.5 text-[10px] font-mono">
              Ctrl K
            </kbd>
          </button>

          <nav aria-label="Breadcrumb" class="hidden lg:flex items-center gap-1.5 text-xs text-muted-foreground ml-2">
            <template v-for="(crumb, idx) in breadcrumbs" :key="`${crumb.name}-${idx}`">
              <ChevronRight v-if="idx > 0" class="h-3.5 w-3.5" />
              <Link
                v-if="crumb.path && idx < breadcrumbs.length - 1"
                :href="crumb.path"
                class="hover:text-foreground transition-colors"
              >
                {{ crumb.name }}
              </Link>
              <span v-else class="font-medium text-foreground">{{ crumb.name }}</span>
            </template>
          </nav>
        </div>

        <div class="flex items-center gap-1.5">
          <NotificationBell />
          <Button variant="ghost" size="sm" class="h-8 px-2 text-xs" @click="toggleLocale">
            <Languages class="h-3.5 w-3.5" />
            <span>{{ locale === 'zh-CN' ? 'EN' : '中' }}</span>
          </Button>
          <Button variant="ghost" size="icon" @click="toggleTheme" :aria-label="t('nav.toggleTheme')">
            <Sun v-if="isDark" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </Button>

          <Link
            v-if="user"
            href="/admin/profile"
            class="flex items-center gap-2 rounded-md px-2.5 py-1.5 text-sm hover:bg-accent transition-colors"
          >
            <img
              v-if="user.avatar"
              :src="user.avatar"
              :alt="user.name"
              class="h-7 w-7 rounded-full object-cover border"
            />
            <div
              v-else
              class="h-7 w-7 rounded-full bg-primary/10 text-primary flex items-center justify-center font-semibold text-xs"
            >
              {{ user.name.slice(0, 1).toUpperCase() }}
            </div>
            <div class="hidden sm:flex flex-col text-left leading-tight">
              <span class="font-medium text-xs">{{ user.name }}</span>
              <span class="text-[11px] text-muted-foreground">{{ user.email }}</span>
            </div>
            <Badge v-if="user.is_super_admin" variant="secondary" class="hidden lg:inline-flex">
              {{ t('nav.superAdmin') }}
            </Badge>
          </Link>
        </div>
      </header>

      <main class="flex-1 p-4 md:p-6 max-w-7xl w-full mx-auto">
        <slot />
      </main>
    </div>

    <CommandPalette :open="paletteOpen" @close="paletteOpen = false" />
  </div>
</template>
