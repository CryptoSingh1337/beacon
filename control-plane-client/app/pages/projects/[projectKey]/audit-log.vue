<script setup lang="ts">
const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Audit log · ${project.name}` })

const { projectAuditLogQuery } = useAuditLog()
const access = useProjectAccess()

const canRead = computed(() => access.can(project, 'project_audit_log:read'))

const { data, isPending, isLoading, refresh, hasNextPage, loadNextPage } = useInfiniteQuery({ ...projectAuditLogQuery(project.key), enabled: canRead })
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
        description="Who changed what in the project, and when."
      />
    </template>

    <template #body>
      <PanelSection
        v-if="events?.length"
        scroll
      >
        <AuditLogTable
          :events="events"
          show-environment
        />

        <ListMore
          :has-next-page="hasNextPage"
          :loading="isLoading"
          @load="loadNextPage()"
        />
      </PanelSection>

      <UEmpty
        v-else-if="canRead"
        title="No changes yet"
        description="Changes to the project show up here."
      />

      <UEmpty
        v-else
        title="You can't see this project's audit log"
        description="Ask a project owner if you need access."
      />
    </template>
  </UDashboardPanel>
</template>
