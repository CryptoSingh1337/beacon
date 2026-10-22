<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: [project?: Project]
}>()

const { call } = useApi()
const { createProject } = useProjects()
const form = useTemplateRef('form')

const state = reactive<Partial<ProjectInput>>({})

async function onSubmit(event: FormSubmitEvent<ProjectInput>) {
  const { ok, data } = await call(() => createProject(event.data), { successTitle: 'Project created' })
  if (ok) {
    emit('close', data)
  }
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
        ref="form"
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
        :loading="form?.loading"
      />
    </template>
  </UModal>
</template>
