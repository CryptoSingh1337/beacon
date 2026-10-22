<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmDeleteModal, LazyEnvironmentModal } from '#components'

definePageMeta({
  layout: 'dashboard',
  validate: route => /^[1-9]\d*$/.test(String(route.params.projectId))
})

const route = useRoute()
const projectId = Number(route.params.projectId)

const { call } = useApi()
const { getProject } = useProjects()
const { listEnvironments, deleteEnvironment } = useEnvironments()
const access = useAccessStore()
const overlay = useOverlay()
const environmentModal = overlay.create(LazyEnvironmentModal)
const confirmDeleteModal = overlay.create(LazyConfirmDeleteModal)

const { data: project, error: projectError } = await useAsyncData(`project-${projectId}`, async () => {
  const [project] = await Promise.all([getProject(projectId), access.load(projectId)])
  return project
})
if (projectError.value) {
  const notFound = projectError.value.status === 404
  throw createError({
    status: projectError.value.status,
    statusText: notFound ? 'Project not found' : 'Could not load this project',
    fatal: true
  })
}

const { data: environments, error: environmentsError, refresh: refreshEnvironments } = await useAsyncData(`project-${projectId}-environments`, () => listEnvironments(projectId))
if (environmentsError.value) {
  throw createError({ status: environmentsError.value.status, statusText: 'Could not load the environments', fatal: true })
}

useSeoMeta({ title: () => project.value?.name })

const environmentActions = computed(() => {
  const actions: ((environment: Environment) => DropdownMenuItem)[] = []
  if (access.can(projectId, 'environment:update')) {
    actions.push(environment => ({ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openEnvironmentModal(environment) }))
  }
  if (access.can(projectId, 'environment:delete')) {
    actions.push(environment => ({ label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteEnvironment(environment) }))
  }
  return actions
})

const columns = computed<TableColumn<Environment>[]>(() => [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'description', header: 'Description' },
  ...(environmentActions.value.length ? [{ id: 'actions' }] : [])
])

async function openEnvironmentModal(environment?: Environment) {
  if (await environmentModal.open({ projectId, environment })) {
    await refreshEnvironments()
  }
}

async function confirmDeleteEnvironment(environment: Environment) {
  const confirmed = await confirmDeleteModal.open({
    title: `Delete ${environment.name}?`,
    description: 'This can\'t be undone.'
  })
  if (!confirmed) {
    return
  }
  const { ok } = await call(() => deleteEnvironment(projectId, environment.id), { successTitle: 'Environment deleted' })
  if (ok) {
    await refreshEnvironments()
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar :title="project?.name">
        <template #trailing>
          <UBadge
            v-if="access.role(projectId)"
            :label="access.role(projectId)"
            color="neutral"
            variant="subtle"
          />
        </template>

        <template #right>
          <UButton
            v-if="access.can(projectId, 'member:invite')"
            label="Invitations"
            icon="i-lucide-mail"
            color="neutral"
            variant="outline"
            :to="`/projects/${projectId}/invitations`"
          />

          <UButton
            v-if="access.can(projectId, 'environment:create')"
            label="New environment"
            icon="i-lucide-plus"
            @click="openEnvironmentModal()"
          />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UTable
        :data="environments"
        :columns="columns"
        empty="No environments yet"
      >
        <template #actions-cell="{ row }">
          <UDropdownMenu :items="environmentActions.map(action => action(row.original))">
            <UButton
              icon="i-lucide-ellipsis-vertical"
              aria-label="Environment actions"
              color="neutral"
              variant="ghost"
            />
          </UDropdownMenu>
        </template>
      </UTable>
    </template>
  </UDashboardPanel>
</template>
