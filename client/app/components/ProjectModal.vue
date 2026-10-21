<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  project?: Project
}>()

const emit = defineEmits<{
  close: [saved: boolean]
}>()

const { call } = useApi()
const { createProject, updateProject } = useProjects()

const state = reactive<Partial<ProjectInput>>({
  name: props.project?.name,
  description: props.project?.description ?? undefined
})

async function onSubmit(event: FormSubmitEvent<ProjectInput>) {
  const { project } = props
  const { ok } = await call(
    () => project ? updateProject(project.id, event.data) : createProject(event.data),
    { successTitle: project ? 'Project updated' : 'Project created' }
  )
  if (ok) {
    emit('close', true)
  }
}
</script>

<template>
  <UModal :title="project ? 'Edit project' : 'New project'">
    <template #body>
      <UForm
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
          :label="project ? 'Save' : 'Create project'"
          class="self-end"
          loading-auto
        />
      </UForm>
    </template>
  </UModal>
</template>
