<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal, LazyEnvironmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Environments · ${project.name}` })

const { notifySuccess, notifyFailure } = useNotify()
const { environmentsQuery, deleteEnvironment, protectEnvironment } = useEnvironments()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const environmentModal = overlay.create(LazyEnvironmentModal)
const confirmModal = overlay.create(LazyConfirmModal)
const { data: environments } = useQuery(environmentsQuery(project.key))

const { mutate: removeEnvironment } = useMutation({
  mutation: (environment: Environment) => deleteEnvironment(project.key, environment.id),
  onSuccess: () => {
    notifySuccess('Environment deleted')
    return queryCache.invalidateQueries({ key: environmentsKey(project.key) })
  },
  onError: notifyFailure
})

const { mutate: setProtection } = useMutation({
  mutation: (environment: Environment) => protectEnvironment(project.key, { environment_id: environment.id, protected: !environment.protected }),
  onSuccess: (updated: Environment) => {
    notifySuccess(updated.protected ? `${updated.name} protected` : `Protection removed from ${updated.name}`)
    return queryCache.invalidateQueries({ key: environmentsKey(project.key) })
  },
  onError: notifyFailure
})

const canCreate = computed(() => access.can(project, 'environment:create'))
const isOwner = computed(() => access.owner(project.id))

const columns = computed<TableColumn<Environment>[]>(() => [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'protected', header: 'Protection' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'created_at', header: 'Created', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(environments.value?.some(environment => environmentActions(environment).length) ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

function environmentActions(environment: Environment): DropdownMenuItem[] {
  return [
    ...(access.can(project, 'environment:update', environment.key) ? [{ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openEnvironmentModal(environment) }] : []),
    ...(isOwner.value && !environment.protected ? [{ label: 'Protect', icon: 'i-lucide-lock', onSelect: () => confirmProtect(environment) }] : []),
    ...(isOwner.value && environment.protected ? [{ label: 'Remove protection', icon: 'i-lucide-lock-open', onSelect: () => confirmRemoveProtection(environment) }] : []),
    ...(access.can(project, 'environment:delete', environment.key) ? [{ label: 'Delete', icon: 'i-lucide-trash', color: 'error' as const, onSelect: () => confirmDeleteEnvironment(environment) }] : [])
  ]
}

async function confirmProtect(environment: Environment) {
  const confirmed = await confirmModal.open({
    title: `Protect ${environment.name}?`,
    description: 'Changes to its flags, and edits to segments they use, wait in Change requests until someone approves them.',
    confirmLabel: 'Protect environment',
    confirmColor: 'primary'
  })
  if (confirmed) {
    setProtection(environment)
  }
}

async function confirmRemoveProtection(environment: Environment) {
  const confirmed = await confirmModal.open({
    title: `Remove protection from ${environment.name}?`,
    description: 'Changes to its flags apply straight away. Pending requests stay open and can still be approved.',
    confirmLabel: 'Remove protection'
  })
  if (confirmed) {
    setProtection(environment)
  }
}

function openEnvironmentModal(environment?: Environment) {
  environmentModal.open({ projectKey: project.key, environment })
}

async function confirmDeleteEnvironment(environment: Environment) {
  const confirmed = await confirmModal.open({
    title: `Delete ${environment.name}?`,
    description: environment.protected
      ? 'It\'s protected, so it can\'t be deleted. Turn protection off before deleting it.'
      : 'It\'s removed for everyone in the project. This can\'t be undone.',
    confirmLabel: 'Delete environment',
    confirmDisabled: environment.protected
  })
  if (confirmed) {
    removeEnvironment(environment)
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Environments"
        description="Environments separate the stages you ship to, like development and production. Each one has a key that never changes."
      >
        <template #links>
          <UButton
            v-if="environments && environments.length > 1"
            label="Compare"
            icon="i-lucide-git-compare-arrows"
            color="neutral"
            variant="outline"
            :to="`/projects/${project.key}/environments/compare`"
          />
          <UButton
            v-if="canCreate && environments?.length && environments?.length > 0"
            label="New environment"
            icon="i-lucide-plus"
            @click="openEnvironmentModal()"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <PanelSection
        v-if="environments?.length"
        scroll
      >
        <UTable
          :data="environments"
          :columns="columns"
        >
          <template #name-cell="{ row }">
            <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
          </template>

          <template #key-cell="{ row }">
            <CopyableKey :value="row.original.key" />
          </template>

          <template #protected-cell="{ row }">
            <EnvironmentProtectedBadge v-if="row.original.protected" />
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>

          <template #description-cell="{ row }">
            <p
              v-if="row.original.description"
              :title="row.original.description"
              class="max-w-xs truncate text-muted"
            >
              {{ row.original.description }}
            </p>
            <span
              v-else
              class="text-muted"
            >—</span>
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
              v-if="environmentActions(row.original).length"
              :items="environmentActions(row.original)"
              :content="{ align: 'end' }"
            >
              <UButton
                icon="i-lucide-ellipsis"
                :aria-label="`Actions for ${row.original.name}`"
                color="neutral"
                variant="ghost"
                size="sm"
              />
            </UDropdownMenu>
          </template>
        </UTable>
      </PanelSection>

      <UEmpty
        v-else
        title="No environments yet"
        :description="canCreate ? 'Create one for each stage you ship to, like development and production.' : 'Someone who can create environments needs to add the first one.'"
        :actions="canCreate ? [{ label: 'New environment', variant: 'link', onClick: () => openEnvironmentModal() }] : []"
      />
    </template>
  </UDashboardPanel>
</template>
