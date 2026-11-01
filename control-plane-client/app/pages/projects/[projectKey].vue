<script setup lang="ts">
definePageMeta({
  layout: 'dashboard',
  validate: route => keyPattern.test(String(route.params.projectKey))
})

const route = useRoute()
const projectKey = String(route.params.projectKey)

const access = useProjectAccess()
const { projectsQuery } = useProjects()
const { environmentsQuery } = useEnvironments()
const { data: projects, isPending, refresh } = useQuery(projectsQuery())
if (isPending.value || access.isPending.value) {
  const [projectsState, accessState] = await Promise.all([refresh(), access.refresh()])
  const error = projectsState.error ?? accessState.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load your projects', fatal: true })
  }
}
const project = computed(() => projects.value?.find(candidate => candidate.key === projectKey))

if (!project.value) {
  throw createError({ status: 404, statusText: 'Project not found', fatal: true })
}
if (!access.can(project.value, 'project:read')) {
  throw createError({ status: 403, statusText: 'You don\'t have access to this project', fatal: true })
}

const environments = useQuery(environmentsQuery(projectKey))
if (environments.isPending.value) {
  const { error } = await environments.refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the environments', fatal: true })
  }
}
</script>

<template>
  <NuxtPage
    v-if="project"
    :project="project"
  />
</template>
