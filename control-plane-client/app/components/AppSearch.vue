<script setup lang="ts">
import type { CommandPaletteGroup } from '@nuxt/ui'

const { organization, project, sections } = defineProps<{
  organization?: OrganizationWithRole
  project?: Project
  sections: ReturnType<typeof projectSections | typeof organizationSections>
}>()

const createOrganization = useCreateOrganization()
const createProject = useCreateProject()
const { organizationsQuery } = useOrganizations()
const { projectsQuery } = useProjects()
const { environmentsQuery } = useEnvironments()
const { data: organizations } = useQuery(organizationsQuery())
const { data: projects } = useQuery(projectsQuery())
const { data: environments } = useQuery(() => ({ ...environmentsQuery(project?.key ?? ''), enabled: !!project }))

const groups = computed<CommandPaletteGroup[]>(() => [
  {
    id: 'sections',
    label: project?.name ?? organization?.name,
    items: sections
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
    items: (projects.value ?? [])
      .filter(candidate => candidate.organization_id === organization?.id)
      .map(candidate => ({
        label: candidate.name,
        suffix: candidate.description ?? undefined,
        avatar: tileAvatar(candidate),
        to: `/projects/${candidate.key}`
      }))
  },
  {
    id: 'organizations',
    label: 'Organizations',
    items: (organizations.value ?? []).map(candidate => ({
      label: candidate.name,
      suffix: organizationRoleLabel(candidate.role),
      avatar: tileAvatar(candidate),
      to: `/organizations/${candidate.key}`
    }))
  },
  {
    id: 'actions',
    label: 'Actions',
    items: [
      ...(organization && organizationCan(organization, 'project:create') ? [{ label: 'New project', icon: 'i-lucide-plus', onSelect: () => createProject(organization) }] : []),
      { label: 'New organization', icon: 'i-lucide-plus', onSelect: createOrganization },
      ...appLinks
    ]
  }
].filter(group => group.items?.length))
</script>

<template>
  <UDashboardSearch
    :groups="groups"
    placeholder="Search projects, organizations and actions"
  />
</template>
