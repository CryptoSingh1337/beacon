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
const form = useTemplateRef('form')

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
  <UModal
    :title="environment ? 'Edit environment' : 'New environment'"
    :description="environment ? 'Renaming keeps the key, so your services keep working.' : 'The key is generated from the name. It can\'t be changed later.'"
  >
    <template #body>
      <UForm
        id="environment-form"
        ref="form"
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
            placeholder="Production"
            class="w-full"
          />
        </UFormField>

        <UFormField
          v-if="environment"
          label="Key"
        >
          <CopyableKey :value="environment.key" />
        </UFormField>

        <UFormField
          label="Description"
          name="description"
          hint="Optional"
        >
          <UTextarea
            v-model="state.description"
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
        @click="emit('close', false)"
      />

      <UButton
        type="submit"
        form="environment-form"
        :label="environment ? 'Save changes' : 'Create environment'"
        :loading="form?.loading"
      />
    </template>
  </UModal>
</template>
