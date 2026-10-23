<script setup lang="ts">
useSeoMeta({ title: 'Projects' })
definePageMeta({
  layout: 'dashboard'
})

const access = useProjectAccess()
const createProject = useCreateProject()
const { projectsQuery } = useProjects()
const { data: projects } = useQuery(projectsQuery())
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Projects" />
    </template>

    <template #body>
      <div class="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-8">
        <UPageHeader
          title="Projects"
          description="Each project holds the environments for one product or service."
        >
          <template #links>
            <UButton
              label="New project"
              icon="i-lucide-plus"
              @click="createProject()"
            />
          </template>
        </UPageHeader>

        <div
          v-if="projects?.length"
          class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
        >
          <UPageCard
            v-for="project in projects"
            :key="project.id"
            :title="project.name"
            :description="project.description ?? 'No description'"
            :to="`/projects/${project.key}`"
            variant="outline"
            :ui="{ description: 'mb-4 line-clamp-2', footer: 'flex w-full items-center justify-between gap-3 border-t border-default pt-3' }"
          >
            <template #leading>
              <UAvatar
                v-bind="projectAvatar(project)"
                size="md"
              />
            </template>

            <template #footer>
              <UBadge
                v-if="access.role(project.id)"
                :label="roleDetails[access.role(project.id)!].label"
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
          v-else
          title="Create your first project"
          description="Projects hold your environments. Flags and API keys will live here too."
          :actions="[{ label: 'New project', icon: 'i-lucide-plus', onClick: () => createProject() }]"
          class="flex-1"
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
      </div>
    </template>
  </UDashboardPanel>
</template>
