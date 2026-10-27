<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Log in' })
definePageMeta({
  auth: { unauthenticatedOnly: true }
})

const route = useRoute()
const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { signIn } = useAuth()
const { fetch: fetchSession } = useUserSession()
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
}, {
  name: 'password',
  type: 'password',
  label: 'Password',
  required: true,
  eagerValidation: submitted.value
}])

onMounted(() => {
  if (typeof route.query.error === 'string') {
    notifyError(route.query.error)
  }
})

const { mutate, isLoading } = useMutation({
  mutation: (credentials: SignIn) => signIn(credentials, turnstileToken.value),
  onSuccess: async () => {
    notifySuccess('Signed in')
    await fetchSession()
    await navigateTo('/dashboard')
  },
  onError: (error) => {
    turnstile.value?.reset()
    notifyFailure(error)
  }
})

function onSubmit(event: FormSubmitEvent<SignIn>) {
  mutate(event.data)
}
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard class="w-full max-w-md">
      <UAuthForm
        :schema="signInSchema"
        :fields="fields"
        :providers="authProviders"
        :submit="{ label: 'Log in', disabled: !turnstileToken }"
        title="Log in to Beacon"
        :loading="isLoading"
        @submit="onSubmit"
        @error="submitted = true"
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
        <template #password-hint>
          <ULink
            to="/forgot-password"
            class="font-medium text-primary"
          >
            Forgot password?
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
