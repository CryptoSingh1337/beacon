<script setup lang="ts">
const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `New flag · ${project.name}` })

const route = useRoute()
const { environmentsQuery } = useEnvironments()
const access = useProjectAccess()
const { data: environments } = useQuery(environmentsQuery(project.key))

const environment = environments.value?.find(candidate => candidate.key === route.query.environment)
if (!environment) {
  throw createError({ status: 404, statusText: 'Environment not found', fatal: true })
}
if (!access.can(project, 'flag:create', environment.key)) {
  throw createError({ status: 403, statusText: `You can't create flags in ${environment.name}`, fatal: true })
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="New flag"
        :description="`In ${environment.name}. The key and type can't be changed later.`"
      >
        <template #headline>
          <ULink
            :to="{ path: `/projects/${project.key}/flags`, query: { environment: environment.key } }"
            class="inline-flex items-center gap-1"
          >
            <UIcon
              name="i-lucide-arrow-left"
              class="size-3.5"
            />
            Flags
          </ULink>
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <FlagForm
        :project="project"
        :environment="environment"
        class="max-w-4xl"
      />
    </template>
  </UDashboardPanel>
</template>
