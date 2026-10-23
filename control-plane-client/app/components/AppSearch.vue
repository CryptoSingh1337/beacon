<script setup lang="ts">
import type { CommandPaletteGroup } from '@nuxt/ui'

const { project } = defineProps<{
  project?: Project
}>()

const createProject = useCreateProject()
const { projectsQuery } = useProjects()
const { environmentsQuery } = useEnvironments()
const { data: projects } = useQuery(projectsQuery())
const { data: environments } = useQuery(() => ({ ...environmentsQuery(project?.key ?? ''), enabled: !!project }))

const groups = computed<CommandPaletteGroup[]>(() => [
  {
    id: 'project',
    label: project?.name,
    items: project ? projectSections(project.key) : []
  },
  {
    id: 'environments',
    label: 'Environments',
    items: project
      ? (environments.value ?? []).map(environment => ({
          label: environment.name,
          suffix: environment.key,
          icon: 'i-lucide-layers',
          to: `/projects/${project.key}/environments`
        }))
      : []
  },
  {
    id: 'projects',
    label: 'Projects',
    items: (projects.value ?? []).map(candidate => ({
      label: candidate.name,
      suffix: candidate.description ?? undefined,
      avatar: projectAvatar(candidate),
      to: `/projects/${candidate.key}`
    }))
  },
  {
    id: 'actions',
    label: 'Actions',
    items: [
      { label: 'New project', icon: 'i-lucide-plus', onSelect: createProject },
      ...appLinks
    ]
  }
].filter(group => group.items?.length))
</script>

<template>
  <UDashboardSearch
    :groups="groups"
    placeholder="Search projects, environments and actions"
  />
</template>
