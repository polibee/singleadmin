<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3'
import { Loader2, Save } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import Separator from '@/components/ui/separator/Separator.vue'
import { useAuth } from '@/composables/useAuth'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'
import type { SettingResource } from '@/types/inertia'

defineOptions({ layout: AdminLayout })

const props = defineProps<{
  items: SettingResource[]
}>()

const { can } = useAuth()
const { t, te } = useI18n()

const initialValues: Record<string, string> = {}
for (const item of props.items) {
  initialValues[item.key] = item.value
}

const form = useForm({
  values: initialValues,
})

function settingLabel(item: SettingResource): string {
  const key = `settings.labels.${item.key}`
  return te(key) ? t(key) : item.label
}

function submit() {
  form.put('/admin/settings', { preserveScroll: true })
}
</script>

<template>
  <Head :title="t('settings.title')" />

  <div class="space-y-6 max-w-2xl">
    <div>
      <h1 class="text-2xl font-bold tracking-tight">{{ t('settings.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('settings.subtitle') }}</p>
    </div>

    <Card class="p-6">
      <form class="space-y-5" @submit.prevent="submit">
        <div v-for="item in items" :key="item.key" class="space-y-1.5">
          <Label :for="item.key">{{ settingLabel(item) }}</Label>
          <textarea
            v-if="item.type === 'text'"
            :id="item.key"
            v-model="form.values[item.key]"
            rows="3"
            class="flex w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          />
          <Input v-else :id="item.key" v-model="form.values[item.key]" />
          <p class="text-[11px] font-mono text-muted-foreground">Key: {{ item.key }}</p>
        </div>

        <Separator />

        <div class="flex justify-end">
          <Button v-if="can('settings.update')" type="submit" :disabled="form.processing">
            <Loader2 v-if="form.processing" class="h-4 w-4 animate-spin" />
            <Save v-else class="h-4 w-4" />
            <span>{{ t('settings.saveSettings') }}</span>
          </Button>
        </div>
      </form>
    </Card>
  </div>
</template>
