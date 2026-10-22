<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectId: number
  environment?: Environment
}>()

const emit = defineEmits<{
  close: [saved: boolean]
}>()

const { call } = useApi()
const { createEnvironment, updateEnvironment } = useEnvironments()

const state = reactive<Partial<EnvironmentInput>>({
  name: props.environment?.name,
  description: props.environment?.description ?? undefined
})

async function onSubmit(event: FormSubmitEvent<EnvironmentInput>) {
  const { projectId, environment } = props
  const { ok } = await call(
    () => environment ? updateEnvironment(projectId, environment.id, event.data) : createEnvironment(projectId, event.data),
    { successTitle: environment ? 'Environment updated' : 'Environment created' }
  )
  if (ok) {
    emit('close', true)
  }
}
</script>

<template>
  <UModal :title="environment ? 'Edit environment' : 'New environment'">
    <template #body>
      <UForm
        :schema="environmentSchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
      >
        <UFormField
          label="Name"
          name="name"
          required
        >
          <UInput
            v-model="state.name"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Description"
          name="description"
        >
          <UTextarea
            v-model="state.description"
            class="w-full"
          />
        </UFormField>

        <UButton
          type="submit"
          :label="environment ? 'Save' : 'Create environment'"
          class="self-end"
          loading-auto
        />
      </UForm>
    </template>
  </UModal>
</template>
