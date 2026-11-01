<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'

const { organization } = defineProps<{
  organization: OrganizationWithRole
}>()

useSeoMeta({ title: () => organization.name })

const access = useProjectAccess()
const createProject = useCreateProject()
const { projectsQuery } = useProjects()
const { data: allProjects } = useQuery(projectsQuery())

const projects = computed(() => (allProjects.value ?? []).filter(project => project.organization_id === organization.id))
const canCreate = computed(() => organizationCan(organization, 'project:create'))

const columns: TableColumn<Project>[] = [
  { accessorKey: 'name', header: 'Project', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'key', header: 'Key', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'roles', header: 'Your roles' },
  { accessorKey: 'created_at', header: 'Created', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } }
]
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Projects"
        description="Each project holds the environments for one product or service."
      >
        <template #links>
          <UButton
            v-if="canCreate && projects.length > 0"
            label="New project"
            icon="i-lucide-plus"
            @click="createProject(organization)"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <PanelSection
        v-if="projects.length"
        flush
      >
        <UTable
          :data="projects"
          :columns="columns"
          @select="(_, row) => navigateTo(`/projects/${row.original.key}`)"
        >
          <template #name-cell="{ row }">
            <div class="flex items-center gap-2.5">
              <UAvatar
                v-bind="tileAvatar(row.original)"
                size="sm"
              />
              <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
            </div>
          </template>

          <template #key-cell="{ row }">
            <CopyableKey :value="row.original.key" />
          </template>

          <template #description-cell="{ row }">
            <p
              v-if="row.original.description"
              :title="row.original.description"
              class="max-w-xs truncate text-muted"
            >
              {{ row.original.description }}
            </p>
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>

          <template #roles-cell="{ row }">
            <UBadge
              v-if="access.roles(row.original.id)"
              :label="access.roles(row.original.id)"
            />
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>

          <template #created_at-cell="{ row }">
            <NuxtTime
              :datetime="row.original.created_at"
              date-style="medium"
              class="text-muted"
            />
          </template>
        </UTable>
      </PanelSection>

      <UEmpty
        v-else-if="canCreate"
        title="Create your first project"
        description="Projects hold your environments. Flags and API keys will live here too."
        :actions="[{ label: 'New project', icon: 'i-lucide-plus', onClick: () => createProject(organization) }]"
      >
        <template #leading>
          <BeaconPulse />
        </template>

        <template #footer>
          <p class="text-xs text-muted">
            Have an invitation? Open the link in the email to join.
          </p>
        </template>
      </UEmpty>

      <UEmpty
        v-else
        icon="i-lucide-folders"
        title="No projects yet"
        :description="`An owner or admin of ${organization.name} has to add you to a project.`"
      />
    </template>
  </UDashboardPanel>
</template>
