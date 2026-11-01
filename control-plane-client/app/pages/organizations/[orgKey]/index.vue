<script setup lang="ts">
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
      <div
        v-if="projects.length"
        class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
      >
        <UPageCard
          v-for="project in projects"
          :key="project.id"
          :title="project.name"
          :description="project.description ?? 'No description'"
          :to="`/projects/${project.key}`"
          variant="outline"
          :ui="{ description: 'line-clamp-2', footer: 'flex w-full items-center justify-between' }"
        >
          <template #leading>
            <UAvatar
              v-bind="tileAvatar(project)"
              size="md"
            />
          </template>

          <template #footer>
            <UBadge
              v-if="access.roles(project.id)"
              :label="access.roles(project.id)"
            />
            <span class="font-mono text-[11px] text-muted">
              Created <NuxtTime
                :datetime="project.created_at"
                date-style="medium"
              />
            </span>
          </template>
        </UPageCard>
      </div>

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
          <p class="font-mono text-[11px] text-muted">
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
