<script setup lang="ts">
definePageMeta({
  layout: 'dashboard',
  validate: route => keyPattern.test(String(route.params.orgKey))
})

const route = useRoute()
const organizationKey = String(route.params.orgKey)

const access = useProjectAccess()
const { organizationsQuery } = useOrganizations()
const { projectsQuery } = useProjects()
const { data: organizations, isPending: organizationsPending, refresh: refreshOrganizations } = useQuery(organizationsQuery())
const { isPending: projectsPending, refresh: refreshProjects } = useQuery(projectsQuery())
if (organizationsPending.value || projectsPending.value || access.isPending.value) {
  const [organizationsState, projectsState, accessState] = await Promise.all([refreshOrganizations(), refreshProjects(), access.refresh()])
  const error = organizationsState.error ?? projectsState.error ?? accessState.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load your organizations', fatal: true })
  }
}
const organization = computed(() => organizations.value?.find(candidate => candidate.key === organizationKey))

if (!organization.value) {
  throw createError({ status: 404, statusText: 'Organization not found', fatal: true })
}
</script>

<template>
  <NuxtPage
    v-if="organization"
    :organization="organization"
  />
</template>
