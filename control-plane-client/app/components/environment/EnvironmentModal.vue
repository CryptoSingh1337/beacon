<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  environment?: Environment
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createEnvironment, updateEnvironment } = useEnvironments()
const queryCache = useQueryCache()

const state = reactive<Partial<EnvironmentInput>>({
  name: props.environment?.name,
  description: props.environment?.description ?? undefined
})
const submitted = ref(false)

const { mutate: save, isLoading } = useMutation({
  mutation: (body: EnvironmentInput) => {
    const { projectKey, environment } = props
    return environment
      ? updateEnvironment(projectKey, environment.id, { ...body, version: environment.version })
      : createEnvironment(projectKey, body)
  },
  onSuccess: async () => {
    notifySuccess(props.environment ? 'Environment updated' : 'Environment created')
    await queryCache.invalidateQueries({ key: environmentsKey(props.projectKey) })
    emit('close')
  },
  onError: async (error) => {
    if (isVersionConflict(error)) {
      notifyError('This environment changed since you opened it. Open it again to edit the latest version.')
      await queryCache.invalidateQueries({ key: environmentsKey(props.projectKey) })
      emit('close')
    } else {
      notifyFailure(error)
    }
  }
})

function onSubmit(event: FormSubmitEvent<EnvironmentInput>) {
  save(event.data)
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
        :schema="environmentSchema"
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
            placeholder="Production"
            class="w-full"
          />
        </UFormField>

        <UFormField
          v-if="environment"
          label="Key"
          orientation="horizontal"
        >
          <CopyableKey :value="environment.key" />
        </UFormField>

        <UFormField
          label="Description"
          name="description"
          hint="Optional"
          :eager-validation="submitted"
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
        @click="emit('close')"
      />

      <UButton
        type="submit"
        form="environment-form"
        :label="environment ? 'Save changes' : 'Create environment'"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
