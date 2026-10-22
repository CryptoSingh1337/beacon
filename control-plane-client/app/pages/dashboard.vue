<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'
import { LazyConfirmDeleteModal, LazyProjectModal } from '#components'

useSeoMeta({ title: 'Dashboard' })
definePageMeta({
  layout: 'dashboard'
})

const { call } = useApi()
const { listProjects, deleteProject } = useProjects()
const access = useAccessStore()
const overlay = useOverlay()
const projectModal = overlay.create(LazyProjectModal)
const confirmDeleteModal = overlay.create(LazyConfirmDeleteModal)

const { data: projects, error, refresh: refreshProjects } = await useAsyncData('projects', () => listProjects())
if (error.value) {
  throw createError({ status: error.value.status, statusText: 'Could not load your projects', fatal: true })
}

await callOnce('projects-access', () => access.loadAll(), { mode: 'navigation' })

async function openProjectModal(project?: Project) {
  if (await projectModal.open({ project })) {
    await Promise.all([refreshProjects(), access.loadAll()])
  }
}

async function confirmDeleteProject(project: Project) {
  const confirmed = await confirmDeleteModal.open({
    title: `Delete ${project.name}?`,
    description: 'Its environments are deleted too.'
  })
  if (!confirmed) {
    return
  }
  const { ok } = await call(() => deleteProject(project.id), { successTitle: 'Project deleted' })
  if (ok) {
    await refreshProjects()
  }
}

function canChangeProject(project: Project) {
  return access.can(project.id, 'project:update') || access.can(project.id, 'project:delete')
}

function projectActions(project: Project) {
  const actions: DropdownMenuItem[] = []
  if (access.can(project.id, 'project:update')) {
    actions.push({ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openProjectModal(project) })
  }
  if (access.can(project.id, 'project:delete')) {
    actions.push({ label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteProject(project) })
  }
  return actions
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Dashboard">
        <template #right>
          <UButton
            label="New project"
            icon="i-lucide-plus"
            @click="openProjectModal()"
          />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UPageGrid v-if="projects?.length">
        <UPageCard
          v-for="project in projects"
          :key="project.id"
          :title="project.name"
          :description="project.description ?? undefined"
          :to="`/projects/${project.id}`"
          :ui="{ wrapper: 'pe-8' }"
        >
          <UDropdownMenu
            v-if="canChangeProject(project)"
            :items="projectActions(project)"
          >
            <UButton
              icon="i-lucide-ellipsis-vertical"
              aria-label="Project actions"
              color="neutral"
              variant="ghost"
              class="absolute top-3 right-3 z-10"
            />
          </UDropdownMenu>
        </UPageCard>
      </UPageGrid>

      <UEmpty
        v-else
        icon="i-lucide-folder-kanban"
        title="No projects yet"
        description="Create a project to start adding environments."
        :actions="[{ label: 'New project', icon: 'i-lucide-plus', onClick: () => openProjectModal() }]"
        class="flex-1"
      />
    </template>
  </UDashboardPanel>
</template>
