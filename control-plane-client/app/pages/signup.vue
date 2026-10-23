<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Sign up' })
definePageMeta({
  auth: { unauthenticatedOnly: true }
})

const { notifySuccess, notifyFailure } = useNotify()
const { signUp } = useAuth()

const fields: AuthFormField[] = [{
  name: 'name',
  type: 'text',
  label: 'Name',
  placeholder: 'Ada Lovelace',
  required: true
}, {
  name: 'email',
  type: 'email',
  label: 'Email',
  placeholder: 'you@example.com',
  required: true
}, {
  name: 'password',
  type: 'password',
  label: 'Password',
  help: 'At least 8 characters.',
  required: true
}]

const { mutate, isLoading } = useMutation({
  mutation: signUp,
  onSuccess: async () => {
    notifySuccess('Account created', 'Check your inbox and verify your email.')
    await navigateTo('/login')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<SignUp>) {
  mutate(event.data)
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard class="w-full max-w-md">
      <UAuthForm
        :schema="signUpSchema"
        :fields="fields"
        :providers="authProviders"
        :submit="{ label: 'Create account' }"
        title="Create your Beacon account"
        :loading="isLoading"
        @submit="onSubmit"
      >
        <template #description>
          Already have an account?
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
