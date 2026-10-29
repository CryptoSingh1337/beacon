<script setup lang="ts">
import type { DropdownMenuItem, NavigationMenuItem } from '@nuxt/ui'

const route = useRoute()
const { user, clear } = useUserSession()
const { organizationsQuery } = useOrganizations()
const { projectsQuery } = useProjects()
const access = useProjectAccess()
const lastOrganizationKey = useLastOrganizationKey()
const createOrganization = useCreateOrganization()
const createProject = useCreateProject()

const { data: organizations, error: organizationsError, isPending: organizationsPending, refresh: refreshOrganizations, refetch: refetchOrganizations } = useQuery(organizationsQuery())
const { data: projects, error: projectsError, isPending: projectsPending, refresh: refreshProjects, refetch: refetchProjects } = useQuery(projectsQuery())
if (organizationsPending.value || projectsPending.value || access.isPending.value) {
  await Promise.all([refreshOrganizations(), refreshProjects(), access.refresh()])
}
const error = computed(() => (!organizations.value && organizationsError.value) || (!projects.value && projectsError.value) || (!access.data.value && access.error.value) || null)
if (error.value) {
  setResponseStatus(useRequestEvent()!, error.value.status)
}

function retry() {
  return Promise.all([refetchOrganizations(), refetchProjects(), access.refetch()])
}

const collapsed = ref(false)
const project = computed(() => projects.value?.find(candidate => candidate.key === route.params.projectKey))
const pageOrganization = computed(() => organizations.value?.find(candidate => candidate.key === route.params.orgKey))
const roles = computed(() => project.value ? access.roles(project.value.id) : '')

const organization = computed(() => {
  if (project.value) {
    return organizations.value?.find(candidate => candidate.id === project.value?.organization_id)
  }
  return pageOrganization.value ?? lastOrganization(organizations.value, lastOrganizationKey.value)
})
const organizationProjects = computed(() => (projects.value ?? []).filter(candidate => candidate.organization_id === organization.value?.id))

watch(organization, (current) => {
  if (current) {
    lastOrganizationKey.value = current.key
  }
}, { immediate: true })

const sections = computed(() => {
  if (project.value) {
    return projectSections(project.value.key)
  }
  if (pageOrganization.value) {
    return organizationSections(pageOrganization.value.key)
  }
  return []
})

const navigationItems = computed<NavigationMenuItem[][]>(() => {
  if (project.value) {
    return projectSectionGroups(project.value.key).map(group => group.label
      ? [{ label: group.label, type: 'label' }, ...group.sections]
      : group.sections)
  }
  if (pageOrganization.value) {
    return [[{ label: pageOrganization.value.name, type: 'label' }, ...sections.value]]
  }
  return []
})

const organizationItems = computed<DropdownMenuItem[][]>(() => [
  [
    { label: 'Organizations', type: 'label' },
    ...(organizations.value ?? []).map(candidate => ({
      label: candidate.name,
      avatar: tileAvatar(candidate),
      to: pageOrganization.value ? route.path.replace(/^\/organizations\/[^/]+/, `/organizations/${candidate.key}`) : `/organizations/${candidate.key}`
    }))
  ],
  [
    { label: 'New organization', icon: 'i-lucide-plus', onSelect: createOrganization }
  ]
])

const projectItems = computed<DropdownMenuItem[][]>(() => {
  const current = organization.value
  if (!current) {
    return []
  }
  return [
    [
      { label: 'Projects', type: 'label' },
      ...organizationProjects.value.map(candidate => ({
        label: candidate.name,
        avatar: tileAvatar(candidate),
        to: project.value ? route.path.replace(/^\/projects\/[^/]+/, `/projects/${candidate.key}`) : `/projects/${candidate.key}`
      }))
    ],
    [
      { label: 'All projects', icon: 'i-lucide-folders', to: `/organizations/${current.key}` },
      ...(organizationCan(current, 'project:create') ? [{ label: 'New project', icon: 'i-lucide-plus', onSelect: () => createProject(current) }] : [])
    ]
  ]
})

const userMenuItems = computed<DropdownMenuItem[][]>(() => [
  [{ label: user.value?.name, description: user.value?.email, type: 'label' }],
  [
    ...appLinks,
    { label: 'Sign out', icon: 'i-lucide-log-out', onSelect: signOut }
  ]
])

async function signOut() {
  await clear()
  await navigateTo('/login')
}

defineShortcuts(computed(() => ({
  '[': () => {
    collapsed.value = !collapsed.value
  },
  ...Object.fromEntries([...appLinks, ...sections.value].map(link => [link.kbds.join('-'), () => navigateTo(link.to)]))
})))
</script>

<template>
  <UDashboardGroup unit="rem">
    <UDashboardSidebar
      id="main"
      v-model:collapsed="collapsed"
      collapsible
    >
      <template #header="{ collapsed: rail }">
        <ULink
          v-if="!rail"
          to="/dashboard"
          aria-label="Home"
        >
          <AppLogo />
        </ULink>

        <UDashboardSidebarCollapse :class="rail ? 'mx-auto' : 'ms-auto'" />
      </template>

      <template #default="{ collapsed: rail }">
        <UDropdownMenu
          :items="organizationItems"
          :content="{ align: 'start' }"
          :ui="{ content: rail ? 'w-60' : 'w-(--reka-dropdown-menu-trigger-width)' }"
        >
          <UButton
            color="neutral"
            :variant="rail ? 'ghost' : 'outline'"
            :block="!rail"
            :square="rail"
            :trailing-icon="rail ? undefined : 'i-lucide-chevrons-up-down'"
            :aria-label="organization ? `Switch organization, current organization ${organization.name}` : 'Select an organization'"
            class="data-[state=open]:bg-elevated"
            :ui="{ trailingIcon: 'ms-auto text-dimmed' }"
          >
            <UAvatar
              v-if="organization"
              v-bind="tileAvatar(organization)"
              :size="rail ? '2xs' : 'md'"
            />
            <UIcon
              v-else
              name="i-lucide-building-2"
              class="size-5 text-muted"
            />
            <span
              v-if="!rail"
              class="min-w-0 text-start"
            >
              <span class="block truncate text-highlighted">{{ organization?.name ?? 'Select an organization' }}</span>
              <span
                v-if="organization"
                class="block truncate font-mono text-[11px] font-normal text-muted"
              >{{ organizationRoleLabel(organization.role) }}</span>
            </span>
          </UButton>
        </UDropdownMenu>

        <UDropdownMenu
          v-if="organization"
          :items="projectItems"
          :content="{ align: 'start' }"
          :ui="{ content: rail ? 'w-60' : 'w-(--reka-dropdown-menu-trigger-width)' }"
        >
          <UButton
            color="neutral"
            :variant="rail ? 'ghost' : 'outline'"
            :block="!rail"
            :square="rail"
            :trailing-icon="rail ? undefined : 'i-lucide-chevrons-up-down'"
            :aria-label="project ? `Switch project, current project ${project.name}` : 'Select a project'"
            class="data-[state=open]:bg-elevated"
            :ui="{ trailingIcon: 'ms-auto text-dimmed' }"
          >
            <UAvatar
              v-if="project"
              v-bind="tileAvatar(project)"
              :size="rail ? '2xs' : 'md'"
            />
            <UIcon
              v-else
              name="i-lucide-box"
              class="size-5 text-muted"
            />
            <span
              v-if="!rail"
              class="min-w-0 text-start"
            >
              <span class="block truncate text-highlighted">{{ project?.name ?? 'Select a project' }}</span>
              <span
                v-if="roles"
                class="block truncate font-mono text-[11px] font-normal text-muted"
              >{{ roles }}</span>
            </span>
          </UButton>
        </UDropdownMenu>

        <UDashboardSearchButton
          :collapsed="rail"
          class="bg-transparent ring-default"
        />

        <UNavigationMenu
          v-if="navigationItems.length"
          :items="navigationItems"
          :collapsed="rail"
          orientation="vertical"
          tooltip
          :ui="{ label: 'font-normal text-muted', separator: 'bg-transparent' }"
        />
      </template>

      <template #footer="{ collapsed: rail }">
        <div
          class="flex w-full items-center gap-1.5"
          :class="{ 'flex-col': rail }"
        >
          <UDropdownMenu
            v-if="user"
            :items="userMenuItems"
            :content="{ align: rail ? 'start' : 'center', side: rail ? 'right' : 'top' }"
            :ui="{ content: 'w-56' }"
          >
            <UButton
              :avatar="{ src: user.image, alt: user.name, loading: 'lazy' }"
              :label="rail ? undefined : user.name"
              :trailing-icon="rail ? undefined : 'i-lucide-chevrons-up-down'"
              :square="rail"
              :block="!rail"
              :active="route.path === '/account'"
              aria-label="Account menu"
              color="neutral"
              variant="ghost"
              active-variant="soft"
              class="justify-start data-[state=open]:bg-elevated"
              :ui="{ trailingIcon: 'ms-auto text-dimmed' }"
            />
          </UDropdownMenu>

          <UColorModeButton v-if="!rail" />
        </div>
      </template>
    </UDashboardSidebar>

    <AppSearch
      :organization="organization"
      :project="project"
      :projects="organizationProjects"
      :sections="sections"
    />

    <UDashboardPanel v-if="error">
      <template #header>
        <UDashboardNavbar title="Projects" />
      </template>

      <template #body>
        <UEmpty
          icon="i-lucide-cloud-off"
          title="Couldn't load your projects"
          :description="error.data?.message ?? 'Beacon didn\'t answer. Check that the server is running, then try again.'"
          :actions="[{ label: 'Try again', icon: 'i-lucide-rotate-cw', onClick: retry }]"
          class="flex-1"
        />
      </template>
    </UDashboardPanel>

    <slot v-else />
  </UDashboardGroup>
</template>
