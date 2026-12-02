<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3'
import { AlertTriangle, ArrowLeft } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import { useI18n } from '@/composables/useI18n'

defineProps<{
  status: number
  message?: string
}>()

const { t } = useI18n()
</script>

<template>
  <Head :title="t('errors.pageTitle', { status })" />
  <div class="min-h-screen bg-background text-foreground flex items-center justify-center p-6">
    <Card class="w-full max-w-md p-8 text-center space-y-5">
      <div class="mx-auto h-12 w-12 rounded-full bg-destructive/10 text-destructive flex items-center justify-center">
        <AlertTriangle class="h-6 w-6" />
      </div>
      <div class="space-y-1.5">
        <h1 class="text-4xl font-bold tracking-tight">{{ status }}</h1>
        <p class="text-sm text-muted-foreground">
          {{ message || t('errors.defaultMessage') }}
        </p>
      </div>
      <div class="flex justify-center gap-3">
        <Link href="/admin">
          <Button>
            <ArrowLeft class="h-4 w-4" />
            <span>{{ t('errors.backToDashboard') }}</span>
          </Button>
        </Link>
      </div>
    </Card>
  </div>
</template>
