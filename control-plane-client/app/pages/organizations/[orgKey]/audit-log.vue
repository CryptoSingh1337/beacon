<script setup lang="ts">
const { organization } = defineProps<{
  organization: OrganizationWithRole
}>()

useSeoMeta({ title: () => `Audit log · ${organization.name}` })

const { organizationAuditLogQuery } = useAuditLog()

const canRead = computed(() => organizationCan(organization, 'organization_audit_log:read'))

const { data, isPending, isLoading, refresh, hasNextPage, loadNextPage } = useInfiniteQuery({ ...organizationAuditLogQuery(organization.key), enabled: canRead })
const events = computed(() => data.value?.pages.flatMap(page => page.items))
if (canRead.value && isPending.value) {
  const { error } = await refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the audit log', fatal: true })
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Audit log"
        description="Who changed the organization, its members and its projects, and when."
      />
    </template>

    <template #body>
      <PanelSection
        v-if="events?.length"
        scroll
      >
        <AuditLogTable :events="events" />

        <ListMore
          :has-next-page="hasNextPage"
          :loading="isLoading"
          @load="loadNextPage()"
        />
      </PanelSection>

      <UEmpty
        v-else-if="canRead"
        title="No changes yet"
        description="Changes to the organization show up here."
      />

      <UEmpty
        v-else
        title="You can't see this organization's audit log"
        description="Only owners and admins can."
      />
    </template>
  </UDashboardPanel>
</template>
