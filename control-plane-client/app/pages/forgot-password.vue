<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Forgot password' })
definePageMeta({
  auth: { unauthenticatedOnly: true }
})

const { notifySuccess, notifyFailure } = useNotify()
const { forgotPassword } = useAuth()
const submitted = ref(false)
const turnstile = useTemplateRef('turnstile')
const turnstileToken = ref('')

const fields = computed<AuthFormField[]>(() => [{
  name: 'email',
  type: 'email',
  label: 'Email',
  placeholder: 'you@example.com',
  required: true,
  eagerValidation: submitted.value
}])

const { mutate, isLoading } = useMutation({
  mutation: (request: ForgotPassword) => forgotPassword(request, turnstileToken.value),
  onSuccess: async () => {
    notifySuccess('Check your inbox', 'If an account exists for that email, we sent a link to reset your password.')
    await navigateTo('/login')
  },
  onError: (error) => {
    turnstile.value?.reset()
    notifyFailure(error)
  }
})

function onSubmit(event: FormSubmitEvent<ForgotPassword>) {
  mutate(event.data)
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard class="w-full max-w-md">
      <UAuthForm
        :schema="forgotPasswordSchema"
        :fields="fields"
        :submit="{ label: 'Send reset link', disabled: !turnstileToken }"
        title="Reset your password"
        :loading="isLoading"
        @submit="onSubmit"
        @error="submitted = true"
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
        <template #validation>
          <AuthTurnstile
            ref="turnstile"
            v-model="turnstileToken"
          />
        </template>
      </UAuthForm>
    </UPageCard>
  </UContainer>
</template>
