<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Reset password' })
definePageMeta({
  auth: false
})

const route = useRoute()
const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { resetPassword } = useAuth()

const token = typeof route.query.token === 'string' ? route.query.token : ''
const validToken = isWellFormedToken(token, 'password_reset')
const schema = resetPasswordSchema.pick({ password: true })
const submitted = ref(false)

const fields = computed<AuthFormField[]>(() => [{
  name: 'password',
  type: 'password',
  label: 'New password',
  help: 'At least 8 characters.',
  required: true,
  eagerValidation: submitted.value
}])

onMounted(async () => {
  if (!validToken) {
    notifyError('Password reset link is invalid or has expired')
    await navigateTo('/forgot-password', { replace: true })
  }
})

const { mutate, isLoading } = useMutation({
  mutation: resetPassword,
  onSuccess: async () => {
    notifySuccess('Password updated', 'Log in with your new password.')
    await navigateTo('/login')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<Pick<ResetPassword, 'password'>>) {
  mutate({ ...event.data, token })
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
        :loading="isLoading"
        @submit="onSubmit"
        @error="submitted = true"
      />
    </UPageCard>
  </UContainer>
</template>
