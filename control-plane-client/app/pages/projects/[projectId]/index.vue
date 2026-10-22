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

const { data: project, error: projectError } = await useAsyncData(`project-${projectId}`, () => getProject(projectId))
if (projectError.value) {
  const notFound = projectError.value.status === 404
  throw createError({
    status: projectError.value.status,
    statusText: notFound ? 'Project not found' : 'Could not load this project',
    fatal: true
  })
}

await callOnce(`project-${projectId}-access`, () => access.load(projectId), { mode: 'navigation' })

const { data: environments, error: environmentsError, refresh: refreshEnvironments } = await useAsyncData(`project-${projectId}-environments`, () => listEnvironments(projectId))
if (environmentsError.value) {
  throw createError({ status: environmentsError.value.status, statusText: 'Could not load the environments', fatal: true })
}

useSeoMeta({ title: () => project.value?.name })

const canChangeEnvironments = computed(() => access.can(projectId, 'environment:update') || access.can(projectId, 'environment:delete'))

const columns = computed<TableColumn<Environment>[]>(() => [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'description', header: 'Description' },
  ...(canChangeEnvironments.value ? [{ id: 'actions' }] : [])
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

function environmentActions(environment: Environment) {
  const actions: DropdownMenuItem[] = []
  if (access.can(projectId, 'environment:update')) {
    actions.push({ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openEnvironmentModal(environment) })
  }
  if (access.can(projectId, 'environment:delete')) {
    actions.push({ label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteEnvironment(environment) })
  }
  return actions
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
          <UDropdownMenu :items="environmentActions(row.original)">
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
