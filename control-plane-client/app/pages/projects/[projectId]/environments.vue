<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal, LazyEnvironmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Environments · ${project.name}` })

const { call } = useApi()
const { deleteEnvironment } = useEnvironments()
const access = useAccessStore()
const overlay = useOverlay()
const environmentModal = overlay.create(LazyEnvironmentModal)
const confirmModal = overlay.create(LazyConfirmModal)
const { data: environments } = useNuxtData<Environment[]>(environmentsKey(project.id))

const canCreate = computed(() => access.can(project.id, 'environment:create'))

const environmentActions = computed(() => {
  const actions: ((environment: Environment) => DropdownMenuItem)[] = []
  if (access.can(project.id, 'environment:update')) {
    actions.push(environment => ({ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openEnvironmentModal(environment) }))
  }
  if (access.can(project.id, 'environment:delete')) {
    actions.push(environment => ({ label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteEnvironment(environment) }))
  }
  return actions
})

const columns = computed<TableColumn<Environment>[]>(() => [
  { accessorKey: 'name', header: 'Name', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'created_at', header: 'Created', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(environmentActions.value.length ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

async function openEnvironmentModal(environment?: Environment) {
  if (await environmentModal.open({ projectId: project.id, environment })) {
    await refreshNuxtData(environmentsKey(project.id))
  }
}

async function confirmDeleteEnvironment(environment: Environment) {
  const confirmed = await confirmModal.open({
    title: `Delete ${environment.name}?`,
    description: 'It\'s removed for everyone in the project. This can\'t be undone.',
    confirmLabel: 'Delete environment'
  })
  if (!confirmed) {
    return
  }
  const { ok } = await call(() => deleteEnvironment(project.id, environment.id), { successTitle: 'Environment deleted' })
  if (ok) {
    await refreshNuxtData(environmentsKey(project.id))
  }
}
</script>

<template>
  <div class="flex flex-1 flex-col gap-8">
    <UPageHeader
      title="Environments"
      description="Environments separate the stages you ship to, like development and production. Each one has a key that never changes."
    >
      <template #links>
        <UButton
          v-if="canCreate"
          label="New environment"
          icon="i-lucide-plus"
          @click="openEnvironmentModal()"
        />
      </template>
    </UPageHeader>

    <UTable
      v-if="environments?.length"
      :data="environments"
      :columns="columns"
    >
      <template #name-cell="{ row }">
        <p class="font-medium text-highlighted">
          {{ row.original.name }}
        </p>
        <p
          v-if="row.original.description"
          class="line-clamp-2 max-w-sm text-muted"
        >
          {{ row.original.description }}
        </p>
      </template>

      <template #key-cell="{ row }">
        <CopyableKey :value="row.original.key" />
      </template>

      <template #created_at-cell="{ row }">
        <NuxtTime
          :datetime="row.original.created_at"
          date-style="medium"
          class="text-muted"
        />
      </template>

      <template #actions-cell="{ row }">
        <UDropdownMenu
          :items="environmentActions.map(action => action(row.original))"
          :content="{ align: 'end' }"
        >
          <UButton
            icon="i-lucide-ellipsis-vertical"
            :aria-label="`Actions for ${row.original.name}`"
            color="neutral"
            variant="ghost"
          />
        </UDropdownMenu>
      </template>
    </UTable>

    <UEmpty
      v-else
      icon="i-lucide-layers"
      title="No environments yet"
      :description="canCreate ? 'Create one for each stage you ship to, like development and production.' : 'Someone who can create environments needs to add the first one.'"
      :actions="canCreate ? [{ label: 'New environment', icon: 'i-lucide-plus', onClick: () => openEnvironmentModal() }] : []"
      class="flex-1"
    />
  </div>
</template>
