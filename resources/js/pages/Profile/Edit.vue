<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3'
import { Copy, Loader2, ShieldCheck } from 'lucide-vue-next'
import QRCode from 'qrcode'
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import FileUploader from '@/components/admin/FileUploader.vue'
import Badge from '@/components/ui/badge/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import Separator from '@/components/ui/separator/Separator.vue'
import { useAuth } from '@/composables/useAuth'
import { useI18n } from '@/composables/useI18n'
import AdminLayout from '@/layouts/AdminLayout.vue'

defineOptions({ layout: AdminLayout })

defineProps<{
  passwordPolicy?: {
    minLength: number
    requireUpper: boolean
    requireNumber: boolean
    requireSymbol: boolean
  }
}>()

const { user } = useAuth()
const { t } = useI18n()

const profileForm = useForm({
  name: user.value?.name ?? '',
  email: user.value?.email ?? '',
  avatar: user.value?.avatar ?? '',
})

const passwordForm = useForm({
  current_password: '',
  password: '',
  password_confirmation: '',
})

function submitProfile() {
  profileForm.put('/admin/profile', {
    errorBag: 'updateProfile',
    preserveScroll: true,
  })
}

function submitPassword() {
  passwordForm.put('/admin/profile/password', {
    errorBag: 'updatePassword',
    preserveScroll: true,
    onSuccess: () => passwordForm.reset(),
  })
}

// 2FA TOTP Setup & Enable/Disable
const setupLoading = ref(false)
const setupSecret = ref('')
const setupUri = ref('')
const setupQrDataUrl = ref('')

const enable2FAForm = useForm({ code: '' })
const disable2FAForm = useForm({ password: '' })

function readCsrfCookie(): string {
  const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/)
  return match ? decodeURIComponent(match[1]) : ''
}

async function startTwoFactorSetup() {
  setupLoading.value = true
  try {
    const res = await fetch('/admin/profile/2fa/setup', {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        Accept: 'application/json',
        'X-XSRF-TOKEN': readCsrfCookie(),
      },
    })
    if (res.status === 401 || res.status === 419) {
      toast.error(t('profile.twofaSessionExpired'))
      window.location.reload()
      return
    }
    const raw = await res.text()
    let data: { secret?: string; otpauth_uri?: string; message?: string } = {}
    try {
      data = raw ? JSON.parse(raw) : {}
    } catch {
      // Non-JSON error body (e.g. reverse proxy or timeout page)
    }
    if (!res.ok || !data.secret || !data.otpauth_uri) {
      toast.error(data.message || t('profile.twofaSetupFailed'))
      return
    }
    setupSecret.value = data.secret
    setupUri.value = data.otpauth_uri
    try {
      setupQrDataUrl.value = await QRCode.toDataURL(data.otpauth_uri, {
        width: 184,
        margin: 1,
      })
    } catch {
      setupQrDataUrl.value = ''
    }
  } catch {
    toast.error(t('profile.twofaSetupFailed'))
  } finally {
    setupLoading.value = false
  }
}

function cancelTwoFactorSetup() {
  setupSecret.value = ''
  setupUri.value = ''
  setupQrDataUrl.value = ''
  enable2FAForm.reset()
  enable2FAForm.clearErrors()
}

function confirmEnable2FA() {
  enable2FAForm
    .transform((data) => ({
      code: data.code.replace(/[\s-]+/g, ''),
    }))
    .post('/admin/profile/2fa/enable', {
      errorBag: 'twoFactor',
      preserveScroll: true,
      onSuccess: () => {
        enable2FAForm.reset()
        setupSecret.value = ''
        setupUri.value = ''
        setupQrDataUrl.value = ''
      },
      onError: (errors) => {
        if (errors.code) {
          toast.error(errors.code)
        }
      },
    })
}

function submitDisable2FA() {
  disable2FAForm.post('/admin/profile/2fa/disable', {
    errorBag: 'disableTwoFactor',
    preserveScroll: true,
    onSuccess: () => disable2FAForm.reset(),
  })
}

async function copyText(val: string) {
  try {
    await navigator.clipboard.writeText(val)
    toast.success(t('common.copied'))
  } catch {
    toast.error(t('common.copyFailed'))
  }
}
</script>

<template>
  <Head :title="t('profile.title')" />

  <div class="space-y-6 max-w-2xl">
    <div>
      <h1 class="text-2xl font-bold tracking-tight">{{ t('profile.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('profile.subtitle') }}</p>
    </div>

    <Card class="p-6 space-y-5">
      <div>
        <h2 class="text-base font-semibold">{{ t('profile.basicInfo') }}</h2>
        <p class="text-xs text-muted-foreground">{{ t('profile.basicInfoDesc') }}</p>
      </div>
      <Separator />

      <form class="space-y-4" @submit.prevent="submitProfile">
        <div class="space-y-2">
          <Label>{{ t('profile.avatar') }}</Label>
          <FileUploader
            v-model="profileForm.avatar"
            accept="image/*"
            :label="t('profile.avatarUploadLabel')"
          />
        </div>

        <div class="space-y-2">
          <Label for="name">{{ t('users.name') }}</Label>
          <Input id="name" v-model="profileForm.name" required />
          <p v-if="profileForm.errors.name" class="text-xs text-destructive">
            {{ profileForm.errors.name }}
          </p>
        </div>

        <div class="space-y-2">
          <Label for="email">{{ t('users.email') }}</Label>
          <Input id="email" v-model="profileForm.email" type="email" required />
          <p v-if="profileForm.errors.email" class="text-xs text-destructive">
            {{ profileForm.errors.email }}
          </p>
        </div>

        <div class="flex justify-end">
          <Button type="submit" :disabled="profileForm.processing">
            <Loader2 v-if="profileForm.processing" class="h-4 w-4 animate-spin" />
            <span>{{ t('profile.saveProfile') }}</span>
          </Button>
        </div>
      </form>
    </Card>

    <Card class="p-6 space-y-5">
      <div>
        <h2 class="text-base font-semibold">{{ t('profile.changePassword') }}</h2>
        <p class="text-xs text-muted-foreground">{{ t('profile.changePasswordDesc') }}</p>
        <p v-if="passwordPolicy" class="text-[11px] text-muted-foreground mt-1">
          {{ t('profile.policyHint', { min: passwordPolicy.minLength }) }}
        </p>
      </div>
      <Separator />

      <form class="space-y-4" @submit.prevent="submitPassword">
        <div class="space-y-2">
          <Label for="current_password">{{ t('profile.currentPassword') }}</Label>
          <Input
            id="current_password"
            v-model="passwordForm.current_password"
            type="password"
            required
          />
          <p v-if="passwordForm.errors.current_password" class="text-xs text-destructive">
            {{ passwordForm.errors.current_password }}
          </p>
        </div>

        <div class="space-y-2">
          <Label for="password">{{ t('profile.newPassword') }}</Label>
          <Input id="password" v-model="passwordForm.password" type="password" required />
          <p v-if="passwordForm.errors.password" class="text-xs text-destructive">
            {{ passwordForm.errors.password }}
          </p>
        </div>

        <div class="space-y-2">
          <Label for="password_confirmation">{{ t('profile.confirmPassword') }}</Label>
          <Input
            id="password_confirmation"
            v-model="passwordForm.password_confirmation"
            type="password"
            required
          />
          <p v-if="passwordForm.errors.password_confirmation" class="text-xs text-destructive">
            {{ passwordForm.errors.password_confirmation }}
          </p>
        </div>

        <div class="flex justify-end">
          <Button type="submit" :disabled="passwordForm.processing">
            <Loader2 v-if="passwordForm.processing" class="h-4 w-4 animate-spin" />
            <span>{{ t('profile.updatePassword') }}</span>
          </Button>
        </div>
      </form>
    </Card>

    <Card class="p-6 space-y-5">
      <div class="flex items-start justify-between gap-4">
        <div>
          <h2 class="text-base font-semibold flex items-center gap-2">
            <ShieldCheck class="h-4 w-4 text-primary" />
            <span>{{ t('profile.twofaTitle') }}</span>
          </h2>
          <p class="text-xs text-muted-foreground mt-0.5">{{ t('profile.twofaDesc') }}</p>
        </div>
        <Badge :variant="user?.two_factor_enabled ? 'default' : 'secondary'">
          {{ user?.two_factor_enabled ? t('profile.twofaEnabledBadge') : t('profile.twofaDisabledBadge') }}
        </Badge>
      </div>
      <Separator />

      <template v-if="user?.two_factor_enabled">
        <form class="space-y-3" @submit.prevent="submitDisable2FA">
          <div class="space-y-1.5">
            <Label for="disable-2fa-pass">{{ t('profile.twofaDisableLabel') }}</Label>
            <Input id="disable-2fa-pass" v-model="disable2FAForm.password" type="password" required />
            <p v-if="disable2FAForm.errors.password" class="text-xs text-destructive">
              {{ disable2FAForm.errors.password }}
            </p>
          </div>
          <div class="flex justify-end">
            <Button type="submit" variant="destructive" :disabled="disable2FAForm.processing">
              {{ t('profile.twofaDisableBtn') }}
            </Button>
          </div>
        </form>
      </template>

      <template v-else>
        <div v-if="!setupSecret" class="flex justify-end">
          <Button type="button" :disabled="setupLoading" @click="startTwoFactorSetup">
            <Loader2 v-if="setupLoading" class="h-4 w-4 animate-spin" />
            <span>{{ t('profile.twofaStartSetup') }}</span>
          </Button>
        </div>

        <div v-else class="space-y-4">
          <div class="rounded-md bg-muted/50 border p-4 flex flex-col sm:flex-row gap-4 items-center sm:items-start text-xs">
            <div v-if="setupQrDataUrl" class="shrink-0 flex flex-col items-center gap-1.5">
              <div class="rounded-lg bg-white p-2 border shadow-xs">
                <img :src="setupQrDataUrl" :alt="t('profile.twofaScanQr')" class="h-44 w-44 block" />
              </div>
              <span class="text-[11px] text-muted-foreground text-center">{{ t('profile.twofaScanQr') }}</span>
            </div>

            <div class="flex-1 min-w-0 w-full space-y-3">
              <div class="space-y-1">
                <div class="font-medium">{{ t('profile.twofaSecretLabel') }}</div>
                <div class="flex items-center gap-2">
                  <code class="flex-1 min-w-0 rounded bg-background px-2.5 py-1.5 font-mono border select-all break-all">
                    {{ setupSecret }}
                  </code>
                  <Button type="button" variant="outline" size="icon" class="h-8 w-8 shrink-0" @click="copyText(setupSecret)">
                    <Copy class="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
              <div class="space-y-1">
                <div class="font-medium">{{ t('profile.twofaUriLabel') }}</div>
                <div class="flex items-center gap-2">
                  <code class="flex-1 min-w-0 rounded bg-background px-2.5 py-1.5 font-mono border truncate">
                    {{ setupUri }}
                  </code>
                  <Button type="button" variant="outline" size="icon" class="h-8 w-8 shrink-0" @click="copyText(setupUri)">
                    <Copy class="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            </div>
          </div>

          <form class="space-y-3" @submit.prevent="confirmEnable2FA">
            <div class="space-y-1.5">
              <Label for="enable-2fa-code">{{ t('profile.twofaCodeLabel') }}</Label>
              <Input
                id="enable-2fa-code"
                v-model="enable2FAForm.code"
                inputmode="numeric"
                maxlength="10"
                autocomplete="one-time-code"
                placeholder="000000"
                class="font-mono tracking-widest max-w-44"
                required
              />
              <p v-if="enable2FAForm.errors.code" class="text-xs text-destructive">
                {{ enable2FAForm.errors.code }}
              </p>
            </div>
            <div class="flex justify-end gap-2">
              <Button type="button" variant="outline" @click="cancelTwoFactorSetup">
                {{ t('common.cancel') }}
              </Button>
              <Button type="submit" :disabled="enable2FAForm.processing">
                <Loader2 v-if="enable2FAForm.processing" class="h-4 w-4 animate-spin" />
                <span>{{ t('profile.twofaConfirmEnable') }}</span>
              </Button>
            </div>
          </form>
        </div>
      </template>
    </Card>
  </div>
</template>
