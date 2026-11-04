<script setup lang="ts">
import type { DropdownMenuItem, NavigationMenuItem } from '@nuxt/ui'
import type { EntryKey } from '@pinia/colada'

const route = useRoute()
const { user, clear } = useUserSession()
const { organizationsQuery } = useOrganizations()
const { projectsQuery } = useProjects()
const access = useProjectAccess()
const lastOrganizationKey = useLastOrganizationKey()
const createOrganization = useCreateOrganization()
const createProject = useCreateProject()
const accountModal = useAccountModal()
const settingsModal = useSettingsModal()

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

const queryCache = useQueryCache()
const refreshing = ref(false)

async function refreshPage(key: EntryKey) {
  refreshing.value = true
  try {
    await queryCache.invalidateQueries({ key })
  } finally {
    refreshing.value = false
  }
}

const collapsed = ref(false)
const project = computed(() => projects.value?.find(candidate => candidate.key === route.params.projectKey))
const pageOrganization = computed(() => organizations.value?.find(candidate => candidate.key === route.params.orgKey))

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
    return projectSections(project.value.key, () => settingsModal.open('project'))
  }
  if (organization.value) {
    return organizationSections(organization.value.key, () => settingsModal.open('organization'))
  }
  return []
})

function navigationItem(section: Section): NavigationMenuItem {
  return section.to && !section.exact ? { ...section, active: route.path === section.to || route.path.startsWith(`${section.to}/`) } : section
}

const navigationItems = computed<NavigationMenuItem[][]>(() => {
  if (project.value) {
    return projectSectionGroups(project.value.key, () => settingsModal.open('project')).map((group) => {
      const items = group.sections.map(navigationItem)
      return group.label ? [{ label: group.label, type: 'label' }, ...items] : items
    })
  }
  if (organization.value) {
    return [[{ label: 'Organization', type: 'label' }, ...sections.value.map(navigationItem)]]
  }
  return []
})

const organizationItems = computed<DropdownMenuItem[][]>(() => [
  [
    { label: 'Organizations', type: 'label' },
    ...(organizations.value ?? []).map(candidate => ({
      label: candidate.name,
      description: organizationRoleLabel(candidate.role),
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
        description: access.roles(candidate.id) || undefined,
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
  [{ label: user.value?.name, description: user.value?.email, type: 'label', class: 'text-sm font-semibold text-highlighted' }],
  [
    { label: 'Account', icon: 'i-lucide-user', kbds: ['g', 'a'], onSelect: () => accountModal.open() },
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
  'g-a': () => accountModal.open(),
  ...Object.fromEntries(sections.value.map(link => [link.kbds.join('-'), () => link.onSelect ? link.onSelect() : navigateTo(link.to)]))
})))
</script>

<template>
  <UDashboardGroup
    unit="rem"
    class="group/shell flex-col text-sm"
  >
    <header class="flex h-12 shrink-0 items-center gap-2 border-b border-default bg-default px-3 sm:gap-3">
      <div
        class="flex shrink-0 items-center gap-2 border-default sm:gap-3 lg:group-has-[[data-collapsed=false]]/shell:w-[calc(14rem-0.75rem)]"
        :class="navigationItems.length ? 'lg:border-e lg:pe-3' : 'sm:border-e sm:pe-3'"
      >
        <template v-if="navigationItems.length">
          <UDashboardSidebarToggle />
          <UDashboardSidebarCollapse icon="i-lucide-menu" />
        </template>

        <ULink
          to="/dashboard"
          aria-label="Home"
          class="flex shrink-0 items-center gap-2"
          :class="{ 'max-lg:hidden': navigationItems.length }"
        >
          <BeaconMark class="size-5 text-primary" />
          <span class="text-base font-semibold tracking-tight text-highlighted">beacon</span>
        </ULink>
      </div>

      <div class="flex min-w-0 items-center gap-1">
        <div
          class="flex min-w-0 items-center gap-1"
          :class="{ 'max-lg:hidden': navigationItems.length }"
        >
          <OrganizationSwitcher
            :organization="organization"
            :items="organizationItems"
          />

          <span
            v-if="organization"
            class="text-dimmed"
          >/</span>
        </div>

        <UDropdownMenu
          v-if="organization"
          :items="projectItems"
          :content="{ align: 'start' }"
          :ui="{ content: 'w-64' }"
        >
          <UButton
            color="neutral"
            variant="ghost"
            trailing-icon="i-lucide-chevrons-up-down"
            :aria-label="project ? `Switch project, current project ${project.name}` : 'Select a project'"
            class="min-w-0 font-semibold text-highlighted data-[state=open]:bg-elevated"
            :ui="{ trailingIcon: 'text-dimmed' }"
          >
            <UAvatar
              v-if="project"
              v-bind="tileAvatar(project)"
              size="2xs"
            />
            <UIcon
              v-else
              name="i-lucide-box"
              class="size-4 text-muted"
            />
            <span class="max-w-48 truncate">{{ project?.name ?? 'Select a project' }}</span>
          </UButton>
        </UDropdownMenu>
      </div>

      <UDashboardSearchButton
        label="Search or jump to..."
        class="ms-2 hidden min-w-40 max-w-md flex-1 bg-canvas ring-default md:flex"
      />

      <div class="ms-auto flex shrink-0 items-center gap-1">
        <UDashboardSearchButton
          label="Search or jump to..."
          collapsed
          class="md:hidden"
        />

        <UButton
          v-if="route.meta.refreshKey"
          icon="i-lucide-refresh-cw"
          color="neutral"
          variant="ghost"
          aria-label="Refresh"
          :loading="refreshing"
          @click="refreshPage(route.meta.refreshKey)"
        />

        <UColorModeButton />

        <UDropdownMenu
          v-if="user"
          :items="userMenuItems"
          :content="{ align: 'end' }"
          :ui="{ content: 'w-56' }"
        >
          <UButton
            :avatar="{ src: user.image, alt: user.name, loading: 'lazy', size: 'xs' }"
            aria-label="Account menu"
            color="neutral"
            variant="ghost"
            square
            class="p-1 data-[state=open]:bg-elevated"
          />
        </UDropdownMenu>
      </div>
    </header>

    <div class="flex min-h-0 flex-1">
      <UDashboardSidebar
        v-if="navigationItems.length"
        id="nav"
        v-model:collapsed="collapsed"
        collapsible
        :default-size="14"
        toggle-side="right"
        :ui="{ header: 'h-12 justify-between border-b border-default px-3 sm:px-3 lg:hidden' }"
      >
        <template #header>
          <ULink
            to="/dashboard"
            aria-label="Home"
            class="flex items-center gap-2"
          >
            <BeaconMark class="size-5 text-primary" />
            <span class="text-base font-semibold tracking-tight text-highlighted">beacon</span>
          </ULink>
        </template>

        <template #default="{ collapsed: rail }">
          <div class="mb-3 lg:hidden">
            <OrganizationSwitcher
              :organization="organization"
              :items="organizationItems"
              block
            />
          </div>

          <UNavigationMenu
            :items="navigationItems"
            :collapsed="rail"
            orientation="vertical"
            tooltip
          />
        </template>
      </UDashboardSidebar>

      <UDashboardPanel v-if="error">
        <template #header>
          <UPageHeader title="Projects" />
        </template>

        <template #body>
          <UEmpty
            title="Couldn't load your projects"
            :description="error.data?.message ?? 'Beacon didn\'t answer. Check that the server is running, then try again.'"
            :actions="[{ label: 'Try again', variant: 'link', onClick: retry }]"
          />
        </template>
      </UDashboardPanel>

      <slot v-else />
    </div>

    <AppSearch
      :organization="organization"
      :project="project"
      :projects="organizationProjects"
      :sections="sections"
    />

    <AccountModal v-if="user" />

    <ProjectSettingsModal
      v-if="project"
      :project="project"
    />

    <OrganizationSettingsModal
      v-if="organization"
      :organization="organization"
    />
  </UDashboardGroup>
</template>
