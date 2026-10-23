<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: [project?: Project]
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { createProject } = useProjects()
const queryCache = useQueryCache()

const state = reactive<Partial<ProjectInput>>({})

const { mutate: create, isLoading } = useMutation({
  mutation: createProject,
  onSuccess: async (project) => {
    notifySuccess('Project created')
    await queryCache.invalidateQueries({ key: projectsKey })
    emit('close', project)
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<ProjectInput>) {
  create(event.data)
}
</script>

<template>
  <UModal
    title="New project"
    description="A project groups the environments for one product or service."
  >
    <template #body>
      <UForm
        id="project-form"
        :schema="projectSchema"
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
            placeholder="Checkout"
            class="w-full"
          />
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
        @click="emit('close')"
      />

      <UButton
        type="submit"
        form="project-form"
        label="Create project"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
