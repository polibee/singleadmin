<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3'
import { KeyRound, Loader2 } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import { useI18n } from '@/composables/useI18n'
import AuthLayout from '@/layouts/AuthLayout.vue'

defineOptions({ layout: AuthLayout })

const { t } = useI18n()
const form = useForm({ code: '' })

function submit() {
  form.post('/admin/login/2fa', {
    onFinish: () => form.reset('code'),
  })
}
</script>

<template>
  <Head :title="t('auth.twofaTitle')" />

  <Card class="p-6 sm:p-8 space-y-6">
    <div class="space-y-1.5 text-center">
      <div class="mx-auto h-11 w-11 rounded-full bg-primary/10 text-primary flex items-center justify-center mb-2">
        <KeyRound class="h-5 w-5" />
      </div>
      <h1 class="text-2xl font-bold tracking-tight">{{ t('auth.twofaTitle') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('auth.twofaSubtitle') }}</p>
    </div>

    <form class="space-y-4" @submit.prevent="submit">
      <div class="space-y-2">
        <Label for="totp-code">{{ t('auth.twofaCode') }}</Label>
        <Input
          id="totp-code"
          v-model="form.code"
          inputmode="numeric"
          maxlength="6"
          placeholder="000000"
          class="text-center tracking-[0.4em] font-mono text-lg"
          required
        />
        <p v-if="form.errors.code" class="text-xs text-destructive">{{ form.errors.code }}</p>
      </div>

      <Button type="submit" class="w-full" :disabled="form.processing">
        <Loader2 v-if="form.processing" class="h-4 w-4 animate-spin" />
        <span>{{ t('auth.twofaVerify') }}</span>
      </Button>
    </form>

    <div class="text-center">
      <Link href="/admin/login" class="text-xs text-muted-foreground hover:text-foreground underline">
        {{ t('auth.twofaBack') }}
      </Link>
    </div>
  </Card>
</template>
