<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3'
import { Loader2, Lock, Mail } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import { useI18n } from '@/composables/useI18n'
import AuthLayout from '@/layouts/AuthLayout.vue'

defineOptions({ layout: AuthLayout })

const { t } = useI18n()

const props = defineProps<{
  canShowDemoHint?: boolean
  demoEmail?: string
}>()

const form = useForm({
  email: props.demoEmail ?? '',
  password: '',
})

function submit() {
  form.post('/admin/login', {
    onFinish: () => form.reset('password'),
  })
}
</script>

<template>
  <Head :title="t('auth.pageTitle')" />

  <Card class="p-6 sm:p-8 space-y-6">
    <div class="space-y-1.5 text-center">
      <h1 class="text-2xl font-bold tracking-tight">{{ t('auth.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('auth.subtitle') }}</p>
    </div>

    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-2">
        <Label for="email">{{ t('auth.email') }}</Label>
        <div class="relative">
          <Mail class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            id="email"
            v-model="form.email"
            type="email"
            autocomplete="email"
            placeholder="admin@example.com"
            class="pl-9"
            required
          />
        </div>
        <p v-if="form.errors.email" class="text-xs text-destructive">{{ form.errors.email }}</p>
      </div>

      <div class="space-y-2">
        <Label for="password">{{ t('auth.password') }}</Label>
        <div class="relative">
          <Lock class="h-4 w-4 text-muted-foreground absolute left-3 top-2.5" />
          <Input
            id="password"
            v-model="form.password"
            type="password"
            autocomplete="current-password"
            placeholder="••••••••"
            class="pl-9"
            required
          />
        </div>
        <p v-if="form.errors.password" class="text-xs text-destructive">
          {{ form.errors.password }}
        </p>
      </div>

      <Button type="submit" class="w-full" :disabled="form.processing">
        <Loader2 v-if="form.processing" class="h-4 w-4 animate-spin" />
        <span>{{ form.processing ? t('auth.loggingIn') : t('auth.login') }}</span>
      </Button>
    </form>

    <div
      v-if="canShowDemoHint"
      class="rounded-md bg-muted/60 px-3.5 py-2.5 text-xs text-muted-foreground space-y-1"
    >
      <p class="font-medium text-foreground">{{ t('auth.demoHintTitle') }}</p>
      <p>{{ t('auth.demoHintBody', { email: demoEmail || 'admin@example.com' }) }}</p>
    </div>
  </Card>
</template>
