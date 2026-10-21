<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmDeleteModal, LazyEnvironmentModal } from '#components'

definePageMeta({
  layout: 'dashboard',
  validate: route => /^[1-9]\d*$/.test(String(route.params.projectId))
})

const route = useRoute()
const projectId = Number(route.params.projectId)

const { request } = useApi()
const overlay = useOverlay()
const environmentModal = overlay.create(LazyEnvironmentModal)
const confirmDeleteModal = overlay.create(LazyConfirmDeleteModal)

const { data: project, error } = await useFetch(`/api/projects/${projectId}`)
if (error.value?.statusCode === 404) {
  throw createError({ statusCode: 404, statusMessage: 'Project not found', fatal: true })
}

const environments = ref<Environment[]>()

useSeoMeta({ title: () => project.value?.name })

const columns: TableColumn<Environment>[] = [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'description', header: 'Description' },
  { id: 'actions' }
]

async function loadEnvironments() {
  const { ok, data } = await request<Environment[]>(`/api/projects/${projectId}/environments`)
  if (ok) {
    environments.value = data
  }
}

async function openEnvironmentModal(environment?: Environment) {
  if (await environmentModal.open({ projectId, environment })) {
    await loadEnvironments()
  }
}

async function deleteEnvironment(environment: Environment) {
  const confirmed = await confirmDeleteModal.open({
    title: `Delete ${environment.name}?`,
    description: 'This can\'t be undone.'
  })
  if (!confirmed) {
    return
  }
  const { ok } = await request(`/api/projects/${projectId}/environments/${environment.id}`, {
    method: 'DELETE',
    successTitle: 'Environment deleted'
  })
  if (ok) {
    await loadEnvironments()
  }
}

function environmentActions(environment: Environment): DropdownMenuItem[] {
  return [
    { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openEnvironmentModal(environment) },
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => deleteEnvironment(environment) }
  ]
}

onMounted(loadEnvironments)
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar :title="project?.name">
        <template #right>
          <UButton
            label="New environment"
            icon="i-lucide-plus"
            @click="openEnvironmentModal()"
          />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UTable
        v-if="environments"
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
