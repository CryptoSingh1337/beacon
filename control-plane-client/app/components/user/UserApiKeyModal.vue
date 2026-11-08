<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { createUserApiKey } = useUserApiKeys()
const queryCache = useQueryCache()
const state = reactive<Partial<UserApiKeyInput>>({})
const submitted = ref(false)
const expiresInDays = ref(90)
const created = ref<CreatedUserApiKey>()

const { mutate: create, isLoading } = useMutation({
  mutation: createUserApiKey,
  onSuccess: async (apiKey) => {
    notifySuccess('Personal API key created')
    created.value = apiKey
    await queryCache.invalidateQueries({ key: userApiKeysKey })
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<UserApiKeyInput>) {
  create({ ...event.data, expires_at: expiresIn(expiresInDays.value) })
}
</script>

<template>
  <UModal
    :title="created ? 'Copy your API key' : 'New personal API key'"
    :description="created ? 'Store it somewhere safe, like your automation\'s secrets.' : 'It acts as you, with your current permissions, everywhere except your account settings, project API keys and giving anyone more access.'"
    :dismissible="!created"
    :close="!created"
  >
    <template #body>
      <div
        v-if="created"
        class="flex flex-col items-start gap-4"
      >
        <UAlert
          title="Copy this key now. You won't be able to see it again."
          icon="i-lucide-triangle-alert"
          color="warning"
          variant="subtle"
        />
        <CopyableKey
          :value="created.key"
          block
        />
        <p class="text-sm text-muted">
          Send it on each request as <code class="whitespace-nowrap font-mono text-highlighted">Authorization: Bearer &lt;key&gt;</code>.
        </p>
      </div>

      <UForm
        v-else
        id="user-api-key-form"
        :schema="userApiKeySchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          label="Name"
          name="name"
          required
          :eager-validation="submitted"
        >
          <UInput
            v-model="state.name"
            placeholder="my-automation"
            class="w-full"
          />
        </UFormField>

        <UFormField label="Expires">
          <USelect
            v-model="expiresInDays"
            :items="expiryItems"
            class="w-full"
          />
        </UFormField>
      </UForm>
    </template>

    <template #footer>
      <UButton
        v-if="created"
        label="Done"
        @click="emit('close')"
      />

      <template v-else>
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          @click="emit('close')"
        />
        <UButton
          type="submit"
          form="user-api-key-form"
          label="Create API key"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
