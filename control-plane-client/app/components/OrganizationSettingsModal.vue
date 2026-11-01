<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const { organization } = defineProps<{
  organization: OrganizationWithRole
}>()

const { target, close } = useSettingsModal()
const isOpen = computed({
  get: () => target.value === 'organization',
  set: (value) => {
    if (!value) {
      close()
    }
  }
})

const { notifySuccess, notifyFailure } = useNotify()
const { updateOrganization, deleteOrganization } = useOrganizations()
const queryCache = useQueryCache()
const confirmModal = useOverlay().create(LazyConfirmModal)

const canUpdate = computed(() => organizationCan(organization, 'organization:update'))
const canDelete = computed(() => organizationCan(organization, 'organization:delete'))

const state = reactive<Partial<OrganizationInput>>({})
const submitted = ref(false)

watch(isOpen, (value) => {
  if (value) {
    state.name = organization.name
    submitted.value = false
  }
}, { immediate: true })

const { mutate: update, isLoading: updating } = useMutation({
  mutation: (body: OrganizationInput) => updateOrganization(organization.key, body),
  onSuccess: () => {
    notifySuccess('Organization updated')
    return queryCache.invalidateQueries({ key: organizationsKey })
  },
  onError: notifyFailure
})

const { mutate: remove } = useMutation({
  mutation: () => deleteOrganization(organization.key),
  onSuccess: async () => {
    notifySuccess('Organization deleted')
    await close()
    await Promise.all([
      queryCache.invalidateQueries({ key: organizationsKey }),
      queryCache.invalidateQueries({ key: projectsKey })
    ])
    await navigateTo('/dashboard')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<OrganizationInput>) {
  update(event.data)
}

async function confirmDeleteOrganization() {
  const confirmed = await confirmModal.open({
    title: `Delete ${organization.name}?`,
    description: 'This deletes the organization and all of its projects and environments for everyone. This can\'t be undone.',
    confirmLabel: 'Delete organization',
    confirmText: organization.name
  })
  if (confirmed) {
    remove()
  }
}
</script>

<template>
  <UModal
    v-model:open="isOpen"
    title="Organization settings"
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
              The name everyone in the organization sees.
            </p>
          </div>

          <UForm
            :schema="organizationSchema"
            :state="state"
            :disabled="!canUpdate"
            class="flex flex-col gap-4"
            @submit="onSubmit"
            @error="submitted = true"
          >
            <UFormField
              label="Organization key"
              orientation="horizontal"
            >
              <CopyableKey :value="organization.key" />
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
                Only owners and admins can change these settings.
              </p>
            </div>
          </UForm>
        </section>

        <template v-if="canDelete">
          <USeparator />

          <section class="flex flex-wrap items-center justify-between gap-4">
            <div class="min-w-0 flex-1 basis-64">
              <h3 class="text-sm font-semibold text-error">
                Delete this organization
              </h3>
              <p class="text-sm text-muted">
                It removes the organization and all of its projects for everyone. You'll be asked to type its name to confirm.
              </p>
            </div>
            <UButton
              label="Delete organization"
              icon="i-lucide-trash"
              color="error"
              variant="subtle"
              @click="confirmDeleteOrganization"
            />
          </section>
        </template>
      </div>
    </template>
  </UModal>
</template>
