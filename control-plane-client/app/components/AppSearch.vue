<script setup lang="ts">
import type { CommandPaletteGroup } from '@nuxt/ui'

const { organization, project, projects, sections } = defineProps<{
  organization?: OrganizationWithRole
  project?: Project
  projects: Project[]
  sections: ReturnType<typeof projectSections | typeof organizationSections>
}>()

const createOrganization = useCreateOrganization()
const createProject = useCreateProject()
const accountModal = useAccountModal()
const { organizationsQuery } = useOrganizations()
const { environmentsQuery } = useEnvironments()
const { data: organizations } = useQuery(organizationsQuery())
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
    items: projects.map(candidate => ({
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
      { label: 'Account', icon: 'i-lucide-user', kbds: ['g', 'a'], onSelect: () => accountModal.open() }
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
