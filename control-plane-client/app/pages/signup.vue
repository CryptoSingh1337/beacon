<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Sign up' })
definePageMeta({
  auth: { unauthenticatedOnly: true }
})

const { notifySuccess, notifyFailure } = useNotify()
const { signUp } = useAuth()
const submitted = ref(false)
const turnstile = useTemplateRef('turnstile')
const turnstileToken = ref('')

const fields = computed<AuthFormField[]>(() => [{
  name: 'name',
  type: 'text',
  label: 'Name',
  placeholder: 'Ada Lovelace',
  required: true,
  eagerValidation: submitted.value
}, {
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
  help: 'At least 8 characters.',
  required: true,
  eagerValidation: submitted.value
}])

const { mutate, isLoading } = useMutation({
  mutation: (account: SignUp) => signUp(account, turnstileToken.value),
  onSuccess: async () => {
    notifySuccess('Account created', 'Check your inbox and verify your email.')
    await navigateTo('/login')
  },
  onError: (error) => {
    turnstile.value?.reset()
    notifyFailure(error)
  }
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
        :submit="{ label: 'Create account', disabled: !turnstileToken }"
        title="Create your Beacon account"
        :loading="isLoading"
        @submit="onSubmit"
        @error="submitted = true"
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
