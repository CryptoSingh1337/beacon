<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { disableTotp } = useTotp()
const queryCache = useQueryCache()
const state = reactive<Partial<TotpCode>>({})
const submitted = ref(false)

const { mutate: disable, isLoading } = useMutation({
  mutation: disableTotp,
  onSuccess: async () => {
    notifySuccess('Two-factor authentication turned off')
    await queryCache.invalidateQueries({ key: totpKey })
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<TotpCode>) {
  disable(event.data)
}
</script>

<template>
  <UModal
    title="Turn off two-factor authentication?"
    description="Signing in will ask only for your password again."
  >
    <template #body>
      <UForm
        id="totp-disable-form"
        :schema="totpCodeSchema"
        :state="state"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          label="Code"
          name="code"
          description="The 6-digit code from your authenticator app, or one of your recovery codes."
          required
          :eager-validation="submitted"
        >
          <UInput
            v-model="state.code"
            placeholder="123456"
            autocomplete="one-time-code"
            spellcheck="false"
            :ui="{ base: 'font-mono' }"
            class="w-full"
          />
        </UFormField>
      </UForm>
    </template>

    <template #footer>
      <UButton
        label="Cancel"
        color="neutral"
        variant="subtle"
        @click="emit('close')"
      />
      <UButton
        type="submit"
        form="totp-disable-form"
        label="Turn off"
        color="error"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
