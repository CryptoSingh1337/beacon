<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Forgot password' })
definePageMeta({
  auth: { unauthenticatedOnly: true }
})

const { request } = useApi()

const fields: AuthFormField[] = [{
  name: 'email',
  type: 'email',
  label: 'Email',
  placeholder: 'you@example.com',
  required: true
}]

async function onSubmit(event: FormSubmitEvent<ForgotPassword>) {
  const { ok } = await request('/api/auth/forgot-password', {
    method: 'POST',
    body: event.data,
    successTitle: 'Check your inbox',
    successDescription: 'If an account exists for that email, we sent a link to reset your password.'
  })
  if (ok) {
    await navigateTo('/login')
  }
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard class="w-full max-w-md">
      <UAuthForm
        :schema="forgotPasswordSchema"
        :fields="fields"
        :submit="{ label: 'Send reset link' }"
        title="Reset your password"
        loading-auto
        @submit="onSubmit"
      >
        <template #description>
          Remembered it?
          <ULink
            to="/login"
            class="font-medium text-primary"
          >
            Log in
          </ULink>
        </template>
      </UAuthForm>
    </UPageCard>
  </UContainer>
</template>
