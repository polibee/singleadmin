import { usePage } from '@inertiajs/vue3'
import { computed } from 'vue'
import type { SharedProps } from '@/types/inertia'

export function useAuth() {
  const page = usePage<SharedProps>()
  const user = computed(() => page.props.auth?.user ?? null)
  const permissions = computed(() => page.props.permissions ?? [])

  function can(code: string): boolean {
    if (user.value?.is_super_admin) return true
    return permissions.value.includes('*') || permissions.value.includes(code)
  }

  return {
    user,
    permissions,
    can,
  }
}
