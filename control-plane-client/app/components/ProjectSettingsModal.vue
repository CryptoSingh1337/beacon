<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

const { target, close } = useSettingsModal()
const isOpen = computed({
  get: () => target.value === 'project',
  set: (value) => {
    if (!value) {
      close()
    }
  }
})

const { notifySuccess, notifyFailure } = useNotify()
const { updateProject, deleteProject } = useProjects()
const access = useProjectAccess()
const queryCache = useQueryCache()
const confirmModal = useOverlay().create(LazyConfirmModal)

const canUpdate = computed(() => access.can(project, 'project:update'))
const canDelete = computed(() => access.can(project, 'project:delete'))

const state = reactive<Partial<ProjectInput>>({})
const submitted = ref(false)

watch(isOpen, (value) => {
  if (value) {
    state.name = project.name
    state.description = project.description ?? undefined
    submitted.value = false
  }
}, { immediate: true })

const { mutate: update, isLoading: updating } = useMutation({
  mutation: (body: ProjectInput) => updateProject(project.key, body),
  onSuccess: () => {
    notifySuccess('Project updated')
    return queryCache.invalidateQueries({ key: projectsKey })
  },
  onError: notifyFailure
})

const { mutate: remove } = useMutation({
  mutation: () => deleteProject(project.key),
  onSuccess: async () => {
    notifySuccess('Project deleted')
    await navigateTo('/dashboard')
    await queryCache.invalidateQueries({ key: projectsKey })
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<ProjectInput>) {
  update(event.data)
}

async function confirmDeleteProject() {
  const confirmed = await confirmModal.open({
    title: `Delete ${project.name}?`,
    description: 'This deletes the project and all of its environments for everyone. This can\'t be undone.',
    confirmLabel: 'Delete project',
    confirmText: project.name
  })
  if (confirmed) {
    remove()
  }
}
</script>

<template>
  <UModal
    v-model:open="isOpen"
    title="Project settings"
    :ui="{ content: 'sm:max-w-xl' }"
  >
    <template #body>
      <div class="flex flex-col gap-7">
        <section class="flex flex-col gap-4">
          <div>
            <h3 class="text-sm font-semibold text-highlighted">
              General
            </h3>
            <p class="text-sm text-muted">
              The name and description everyone in the project sees.
            </p>
          </div>

          <UForm
            :schema="projectSchema"
            :state="state"
            :disabled="!canUpdate"
            class="flex flex-col gap-4"
            @submit="onSubmit"
            @error="submitted = true"
          >
            <UFormField
              label="Project key"
              orientation="horizontal"
            >
              <CopyableKey :value="project.key" />
            </UFormField>

            <UFormField
              label="Name"
              name="name"
              required
              :eager-validation="submitted"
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
              :eager-validation="submitted"
            >
              <UTextarea
                v-model="state.description"
                class="w-full"
              />
            </UFormField>

            <div class="flex items-center justify-end gap-3">
              <UButton
                v-if="canUpdate"
                type="submit"
                label="Save changes"
                :loading="updating"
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
        </section>

        <template v-if="canDelete">
          <USeparator />

          <section class="flex flex-wrap items-center justify-between gap-4">
            <div class="min-w-0 flex-1 basis-64">
              <h3 class="text-sm font-semibold text-error">
                Delete this project
              </h3>
              <p class="text-sm text-muted">
                It removes the project and its environments for everyone. You'll be asked to type its name to confirm.
              </p>
            </div>
            <UButton
              label="Delete project"
              icon="i-lucide-trash"
              color="error"
              variant="subtle"
              @click="confirmDeleteProject"
            />
          </section>
        </template>
      </div>
    </template>
  </UModal>
</template>
