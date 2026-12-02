import { usePage } from '@inertiajs/vue3'
import { watch } from 'vue'
import { toast } from 'vue-sonner'
import type { SharedProps } from '@/types/inertia'

export function useFlash() {
  const page = usePage<SharedProps>()

  watch(
    () => page.props.flash,
    (flash) => {
      if (!flash) return
      if (flash.success) toast.success(flash.success)
      if (flash.error) toast.error(flash.error)
      if (flash.warning) toast.warning(flash.warning)
    },
    { immediate: true, deep: true },
  )
}
