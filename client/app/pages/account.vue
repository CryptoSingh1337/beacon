<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Account' })
definePageMeta({
  layout: 'dashboard'
})

const { request } = useApi()
const { clear } = useUserSession()

const fields: AuthFormField[] = [{
  name: 'current_password',
  type: 'password',
  label: 'Current password',
  required: true
}, {
  name: 'new_password',
  type: 'password',
  label: 'New password',
  help: 'At least 8 characters.',
  required: true
}]

async function onSubmit(event: FormSubmitEvent<ChangePassword>) {
  const { ok } = await request('/api/auth/change-password', {
    method: 'POST',
    body: event.data,
    successTitle: 'Password changed',
    successDescription: 'Your other devices were signed out.'
  })
  if (ok) {
    await navigateTo('/dashboard')
  }
}

async function signOutEverywhere() {
  const { ok } = await request('/api/auth/sign-out-all', {
    method: 'POST',
    successTitle: 'Signed out of all devices'
  })
  if (ok) {
    await clear()
    await navigateTo('/login')
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Account" />
    </template>

    <template #body>
      <div class="flex flex-col items-center gap-6">
        <UPageCard class="w-full max-w-md">
          <UAuthForm
            :schema="changePasswordSchema"
            :fields="fields"
            :submit="{ label: 'Change password' }"
            title="Change password"
            description="Your other devices will be signed out."
            loading-auto
            @submit="onSubmit"
          />
        </UPageCard>

        <UPageCard
          title="Sign out of all devices"
          description="Signs you out everywhere, including this browser."
          class="w-full max-w-md"
        >
          <UButton
            label="Sign out everywhere"
            icon="i-lucide-log-out"
            color="error"
            variant="outline"
            class="self-start"
            loading-auto
            @click="signOutEverywhere"
          />
        </UPageCard>
      </div>
    </template>
  </UDashboardPanel>
</template>
