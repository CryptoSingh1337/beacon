<script setup lang="ts">
import type { DropdownMenuItem, NavigationMenuItem } from '@nuxt/ui'

const route = useRoute()
const { user, clear } = useUserSession()
const { projectsQuery } = useProjects()
const access = useProjectAccess()
const createProject = useCreateProject()

const { data: projects, error: projectsError, isPending, refresh, refetch } = useQuery(projectsQuery())
if (isPending.value || access.isPending.value) {
  await Promise.all([refresh(), access.refresh()])
}
const error = computed(() => (!projects.value && projectsError.value) || (!access.data.value && access.error.value) || null)
if (error.value) {
  setResponseStatus(useRequestEvent()!, error.value.status)
}

function retry() {
  return Promise.all([refetch(), access.refetch()])
}

const collapsed = ref(false)
const projectId = computed(() => Number(route.params.projectId) || undefined)
const project = computed(() => projects.value?.find(candidate => candidate.id === projectId.value))
const role = computed(() => project.value && access.role(project.value.id))
const sections = computed(() => project.value ? projectSections(project.value.id) : [])

const appLinks: NavigationMenuItem[] = [
  { label: 'All projects', icon: 'i-lucide-folders', to: '/dashboard', exact: true },
  { label: 'Account', icon: 'i-lucide-user', to: '/account' }
]

const projectItems = computed<DropdownMenuItem[][]>(() => [
  [
    { label: 'Projects', type: 'label' },
    ...(projects.value ?? []).map(candidate => ({
      label: candidate.name,
      avatar: projectAvatar(candidate),
      to: project.value ? route.path.replace(/^\/projects\/\d+/, `/projects/${candidate.id}`) : `/projects/${candidate.id}`
    }))
  ],
  [
    { label: 'All projects', icon: 'i-lucide-folders', to: '/dashboard' },
    { label: 'New project', icon: 'i-lucide-plus', onSelect: createProject }
  ]
])

const userMenuItems = computed<DropdownMenuItem[][]>(() => [
  [{ label: user.value?.name, description: user.value?.email, avatar: { src: user.value?.image, alt: user.value?.name }, type: 'label' }],
  [
    { label: 'Account', icon: 'i-lucide-user', to: '/account' },
    { label: 'Sign out', icon: 'i-lucide-log-out', onSelect: signOut }
  ]
])

async function signOut() {
  await clear()
  await navigateTo('/login')
}

defineShortcuts(computed(() => ({
  'g-p': () => navigateTo('/dashboard'),
  'g-a': () => navigateTo('/account'),
  '[': () => {
    collapsed.value = !collapsed.value
  },
  ...Object.fromEntries(sections.value.map(section => [section.kbds.join('-'), () => navigateTo(section.to)]))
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
          to="/dashboard"
          aria-label="Projects"
          :class="{ 'mx-auto': rail }"
        >
          <BeaconMark
            v-if="rail"
            class="size-7 text-primary"
          />
          <AppLogo v-else />
        </ULink>
      </template>

      <template #default="{ collapsed: rail }">
        <UDropdownMenu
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
              v-bind="projectAvatar(project)"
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
                v-if="role"
                class="block font-mono text-[11px] font-normal text-muted"
              >{{ roleDetails[role].label }}</span>
            </span>
          </UButton>
        </UDropdownMenu>

        <UDashboardSearchButton
          :collapsed="rail"
          class="bg-transparent ring-default"
        />

        <UNavigationMenu
          v-if="sections.length"
          :items="sections"
          :collapsed="rail"
          orientation="vertical"
          tooltip
        />

        <UNavigationMenu
          :items="appLinks"
          :collapsed="rail"
          orientation="vertical"
          tooltip
          class="mt-auto"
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
              :square="rail"
              :block="!rail"
              aria-label="Account menu"
              color="neutral"
              variant="ghost"
              class="justify-start data-[state=open]:bg-elevated"
            />
          </UDropdownMenu>

          <UColorModeButton v-if="!rail" />

          <UDashboardSidebarCollapse />
        </div>
      </template>
    </UDashboardSidebar>

    <AppSearch
      :key="project?.id ?? 'none'"
      :project="project"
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
