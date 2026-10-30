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
  <div class="flex flex-1 flex-col gap-8">
    <UPageHeader
      title="New flag"
      :description="`In ${environment.name}. The key and type can't be changed later.`"
    />

    <FlagForm
      :project="project"
      :environment="environment"
    />
  </div>
</template>
