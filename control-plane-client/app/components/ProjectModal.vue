<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  organization: Organization
}>()

const emit = defineEmits<{
  close: [project?: Project]
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { createProject } = useProjects()
const queryCache = useQueryCache()

const state = reactive<Partial<ProjectInput>>({})
const submitted = ref(false)

const { mutate: create, isLoading } = useMutation({
  mutation: (body: ProjectInput) => createProject(props.organization.key, body),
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
    :description="`A project in ${organization.name} groups the environments for one product or service.`"
  >
    <template #body>
      <UForm
        id="project-form"
        :schema="projectSchema"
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
            placeholder="Checkout"
            class="w-full"
          />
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
        form="project-form"
        label="Create project"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
