<script setup lang="ts">
useSeoMeta({ title: 'Organizations' })
definePageMeta({
  layout: 'dashboard'
})

const createOrganization = useCreateOrganization()
const lastOrganizationKey = useLastOrganizationKey()
const { organizationsQuery } = useOrganizations()
const { data: organizations, refetch } = useQuery(organizationsQuery())

const { error } = await refetch()
if (error) {
  throw createError({ status: error.status, statusText: 'Could not load your organizations', fatal: true })
}
const organization = organizations.value?.find(candidate => candidate.key === lastOrganizationKey.value) ?? organizations.value?.[0]
if (organization) {
  await navigateTo(`/organizations/${organization.key}`, { replace: true })
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Organizations" />
    </template>

    <template #body>
      <UEmpty
        v-if="!organizations?.length"
        title="Create an organization"
        description="Organizations hold your projects and the people who work on them."
        :actions="[{ label: 'New organization', icon: 'i-lucide-plus', onClick: () => createOrganization() }]"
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
    </template>
  </UDashboardPanel>
</template>
