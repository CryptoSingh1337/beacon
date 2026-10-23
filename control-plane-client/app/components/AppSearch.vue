<script setup lang="ts">
import type { CommandPaletteGroup } from '@nuxt/ui'

const { project } = defineProps<{
  project?: Project
}>()

const createProject = useCreateProject()
const { projectsQuery } = useProjects()
const { environmentsQuery } = useEnvironments()
const { data: projects } = useQuery(projectsQuery())
const { data: environments } = useQuery({ ...environmentsQuery(project?.id ?? 0), enabled: !!project })

const groups = computed<CommandPaletteGroup[]>(() => [
  {
    id: 'project',
    label: project?.name,
    items: project ? projectSections(project.id) : []
  },
  {
    id: 'environments',
    label: 'Environments',
    items: project
      ? (environments.value ?? []).map(environment => ({
          label: environment.name,
          suffix: environment.key,
          icon: 'i-lucide-layers',
          to: `/projects/${project.id}/environments`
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
      to: `/projects/${candidate.id}`
    }))
  },
  {
    id: 'actions',
    label: 'Actions',
    items: [
      { label: 'New project', icon: 'i-lucide-plus', onSelect: createProject },
      { label: 'All projects', icon: 'i-lucide-folders', to: '/dashboard', kbds: ['g', 'p'] },
      { label: 'Account', icon: 'i-lucide-user', to: '/account', kbds: ['g', 'a'] }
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
