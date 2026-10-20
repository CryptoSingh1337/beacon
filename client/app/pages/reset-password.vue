<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Reset password' })
definePageMeta({
  auth: false
})

const route = useRoute()
const { request, notifyError } = useApi()

const token = typeof route.query.token === 'string' ? route.query.token : ''
const validToken = isWellFormedToken(token, 'password_reset')
const schema = resetPasswordSchema.pick({ password: true })

const fields: AuthFormField[] = [{
  name: 'password',
  type: 'password',
  label: 'New password',
  help: 'At least 8 characters.',
  required: true
}]

onMounted(async () => {
  if (!validToken) {
    notifyError('Password reset link is invalid or has expired')
    await navigateTo('/forgot-password', { replace: true })
  }
})

async function onSubmit(event: FormSubmitEvent<Pick<ResetPassword, 'password'>>) {
  const { ok } = await request('/api/auth/reset-password', {
    method: 'POST',
    body: { ...event.data, token },
    successTitle: 'Password updated',
    successDescription: 'Log in with your new password.'
  })
  if (ok) {
    await navigateTo('/login')
  }
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard
      v-if="validToken"
      class="w-full max-w-md"
    >
      <UAuthForm
        :schema="schema"
        :fields="fields"
        :submit="{ label: 'Update password' }"
        title="Choose a new password"
        loading-auto
        @submit="onSubmit"
      />
    </UPageCard>
  </UContainer>
</template>
