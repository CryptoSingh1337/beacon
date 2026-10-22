<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Settings · ${project.name}` })

const { call } = useApi()
const { updateProject, deleteProject } = useProjects()
const access = useAccessStore()
const confirmModal = useOverlay().create(LazyConfirmModal)

const canUpdate = computed(() => access.can(project.id, 'project:update'))
const canDelete = computed(() => access.can(project.id, 'project:delete'))

const state = reactive<Partial<ProjectInput>>({
  name: project.name,
  description: project.description ?? undefined
})

async function onSubmit(event: FormSubmitEvent<ProjectInput>) {
  const { ok } = await call(() => updateProject(project.id, event.data), { successTitle: 'Project updated' })
  if (ok) {
    await refreshNuxtData('projects')
  }
}

async function confirmDeleteProject() {
  const confirmed = await confirmModal.open({
    title: `Delete ${project.name}?`,
    description: 'This deletes the project and all of its environments for everyone. This can\'t be undone.',
    confirmLabel: 'Delete project',
    confirmText: project.name
  })
  if (!confirmed) {
    return
  }
  const { ok } = await call(() => deleteProject(project.id), { successTitle: 'Project deleted' })
  if (ok) {
    await navigateTo('/dashboard')
    await refreshNuxtData('projects')
  }
}
</script>

<template>
  <div class="flex flex-1 flex-col gap-8">
    <UPageHeader
      title="Settings"
      :description="`Manage ${project.name}.`"
    />

    <div class="flex max-w-2xl flex-col gap-8">
      <UPageCard
        title="General"
        description="The name and description everyone in the project sees."
        variant="outline"
      >
        <UForm
          :schema="projectSchema"
          :state="state"
          :disabled="!canUpdate"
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
            hint="Optional"
          >
            <UTextarea
              v-model="state.description"
              class="w-full"
            />
          </UFormField>

          <UFormField label="Project ID">
            <CopyableKey :value="String(project.id)" />
          </UFormField>

          <div class="flex items-center justify-end gap-3 border-t border-default pt-4">
            <UButton
              v-if="canUpdate"
              type="submit"
              label="Save changes"
              loading-auto
            />
            <p
              v-else
              class="me-auto flex items-center gap-1.5 text-sm text-muted"
            >
              <UIcon
                name="i-lucide-lock"
                class="size-4"
              />
              You don't have permission to change these settings.
            </p>
          </div>
        </UForm>
      </UPageCard>

      <UPageCard
        v-if="canDelete"
        title="Danger zone"
        description="Deleting a project removes it and its environments for everyone."
        variant="outline"
        :ui="{ root: 'ring-error/40', title: 'text-error' }"
      >
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div>
            <p class="text-sm font-medium text-highlighted">
              Delete this project
            </p>
            <p class="text-sm text-muted">
              You'll be asked to type its name to confirm.
            </p>
          </div>
          <UButton
            label="Delete project"
            icon="i-lucide-trash"
            color="error"
            variant="subtle"
            @click="confirmDeleteProject"
          />
        </div>
      </UPageCard>
    </div>
  </div>
</template>
