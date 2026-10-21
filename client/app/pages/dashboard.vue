<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'
import { LazyConfirmDeleteModal, LazyProjectModal } from '#components'

useSeoMeta({ title: 'Dashboard' })
definePageMeta({
  layout: 'dashboard'
})

const { request } = useApi()
const overlay = useOverlay()
const projectModal = overlay.create(LazyProjectModal)
const confirmDeleteModal = overlay.create(LazyConfirmDeleteModal)

const projects = ref<Project[]>()

async function loadProjects() {
  const { ok, data } = await request<Project[]>('/api/projects')
  if (ok) {
    projects.value = data
  }
}

async function openProjectModal(project?: Project) {
  if (await projectModal.open({ project })) {
    await loadProjects()
  }
}

async function deleteProject(project: Project) {
  const confirmed = await confirmDeleteModal.open({
    title: `Delete ${project.name}?`,
    description: 'Its environments are deleted too.'
  })
  if (!confirmed) {
    return
  }
  const { ok } = await request(`/api/projects/${project.id}`, {
    method: 'DELETE',
    successTitle: 'Project deleted'
  })
  if (ok) {
    await loadProjects()
  }
}

function projectActions(project: Project): DropdownMenuItem[] {
  return [
    { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openProjectModal(project) },
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => deleteProject(project) }
  ]
}

onMounted(loadProjects)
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
          <UDropdownMenu :items="projectActions(project)">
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
        v-else-if="projects"
        icon="i-lucide-folder-kanban"
        title="No projects yet"
        description="Create a project to start adding environments."
        :actions="[{ label: 'New project', icon: 'i-lucide-plus', onClick: () => openProjectModal() }]"
        class="flex-1"
      />
    </template>
  </UDashboardPanel>
</template>
