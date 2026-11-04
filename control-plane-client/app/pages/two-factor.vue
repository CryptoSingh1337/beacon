<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'

useSeoMeta({ title: 'Two-factor authentication' })
definePageMeta({
  layout: 'auth',
  auth: { unauthenticatedOnly: true }
})

const { notifySuccess, notifyFailure } = useNotify()
const { signInWithCode } = useAuth()
const { fetch: fetchSession } = useUserSession()
const submitted = ref(false)

const fields = computed<AuthFormField[]>(() => [{
  name: 'code',
  size: 'lg',
  type: 'text',
  label: 'Code',
  placeholder: '123456',
  help: 'The 6-digit code, or one of your recovery codes.',
  autocomplete: 'one-time-code',
  spellcheck: 'false',
  ui: { base: 'font-mono' },
  required: true,
  eagerValidation: submitted.value
}])

const { mutate, isLoading } = useMutation({
  mutation: signInWithCode,
  onSuccess: async () => {
    notifySuccess('Signed in')
    await fetchSession()
    await navigateTo('/dashboard')
  },
  onError: async (error) => {
    notifyFailure(error)
    if ((error as { status?: number }).status === 401) {
      await navigateTo('/login')
    }
  }
})

function onSubmit(event: FormSubmitEvent<TotpCode>) {
  mutate(event.data)
}
</script>

<template>
  <UPageCard
    class="w-full"
  >
    <UAuthForm
      :schema="totpCodeSchema"
      :fields="fields"
      :submit="{ label: 'Continue', size: 'lg' }"
      title="Two-factor authentication"
      description="Enter the code from your authenticator app."
      :loading="isLoading"
      @submit="onSubmit"
      @error="submitted = true"
    >
      <template #footer>
        <ULink
          to="/login"
          class="font-medium text-primary"
        >
          Back to log in
        </ULink>
      </template>
    </UAuthForm>
  </UPageCard>
</template>
