<script setup lang="ts">
import type { AuthFormField, ButtonProps, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Sign up' })
definePageMeta({
  layout: 'landing',
  middleware: 'guest'
})

const { request } = useApi()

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

const providers: ButtonProps[] = [{
  label: 'Google',
  icon: 'i-thesvg-color-google',
  to: '/auth/google',
  external: true,
  color: 'neutral',
  variant: 'subtle'
}]

async function onSubmit(event: FormSubmitEvent<SignUp>) {
  const { ok } = await request('/api/auth/sign-up', {
    method: 'POST',
    body: event.data,
    successTitle: 'Account created!',
    successDescription: 'Check your inbox and verify your email.'
  })
  if (ok) {
    navigateTo('/login')
  }
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard class="w-full max-w-md">
      <UAuthForm
        :schema="signUpSchema"
        :fields="fields"
        :providers="providers"
        :submit="{ label: 'Create account' }"
        title="Create your Beacon account"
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
