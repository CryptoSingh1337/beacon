<script setup lang="ts">
import type { AuthFormField, ButtonProps, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Log in' })
definePageMeta({
  layout: 'landing',
  middleware: 'guest'
})

const route = useRoute()
const { request, notifyError } = useApi()
const { fetch: fetchSession } = useUserSession()

const fields: AuthFormField[] = [{
  name: 'email',
  type: 'email',
  label: 'Email',
  placeholder: 'you@example.com',
  required: true
}, {
  name: 'password',
  type: 'password',
  label: 'Password',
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

onMounted(() => {
  if (typeof route.query.error === 'string') {
    notifyError(route.query.error)
  }
})

async function onSubmit(event: FormSubmitEvent<SignIn>) {
  const { ok } = await request('/api/auth/sign-in', {
    method: 'POST',
    body: event.data,
    successTitle: 'Signed in'
  })
  if (ok) {
    await fetchSession()
    await navigateTo('/')
  }
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard class="w-full max-w-md">
      <UAuthForm
        :schema="signInSchema"
        :fields="fields"
        :providers="providers"
        :submit="{ label: 'Log in' }"
        title="Log in to Beacon"
        @submit="onSubmit"
      >
        <template #description>
          Don't have an account?
          <ULink
            to="/signup"
            class="font-medium text-primary"
          >
            Sign up
          </ULink>
        </template>
      </UAuthForm>
    </UPageCard>
  </UContainer>
</template>
