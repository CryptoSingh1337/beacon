<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { LazyEnvironmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => project.name })

const access = useProjectAccess()
const environmentModal = useOverlay().create(LazyEnvironmentModal)
const { environmentsQuery } = useEnvironments()
const { data: environments } = useQuery(environmentsQuery(project.key))

const roles = computed(() => access.roles(project.id))
const canCreate = computed(() => access.can(project, 'environment:create'))

const columns: TableColumn<Environment>[] = [
  { accessorKey: 'name', header: 'Name', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } }
]

function openEnvironmentModal() {
  environmentModal.open({ projectKey: project.key })
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        :title="project.name"
        :description="project.description ?? undefined"
      >
        <template #links>
          <UButton
            v-if="canCreate && environments?.length && environments?.length > 0"
            label="New environment"
            icon="i-lucide-plus"
            @click="openEnvironmentModal"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <dl class="grid gap-px border-b border-default bg-border sm:grid-cols-3">
        <div class="bg-default px-4 py-3.5 sm:px-6">
          <dt class="text-xs font-medium text-muted">
            Environments
          </dt>
          <dd class="mt-1 font-mono text-lg font-semibold text-highlighted tabular-nums">
            {{ environments?.length ?? 0 }}
          </dd>
        </div>

        <div class="bg-default px-4 py-3.5 sm:px-6">
          <dt class="text-xs font-medium text-muted">
            Your roles
          </dt>
          <dd class="mt-1 text-lg font-semibold text-highlighted">
            {{ roles || '—' }}
          </dd>
        </div>

        <div class="bg-default px-4 py-3.5 sm:px-6">
          <dt class="text-xs font-medium text-muted">
            Created
          </dt>
          <dd class="mt-1 text-lg font-semibold text-highlighted">
            <NuxtTime
              :datetime="project.created_at"
              date-style="medium"
            />
          </dd>
        </div>
      </dl>

      <PanelSection
        v-if="environments?.length"
        title="Environments"
        flush
      >
        <template #actions>
          <UButton
            label="View all"
            trailing-icon="i-lucide-arrow-right"
            :to="`/projects/${project.key}/environments`"
            color="neutral"
            variant="link"
            size="sm"
          />
        </template>

        <UTable
          :data="environments.slice(0, 5)"
          :columns="columns"
        >
          <template #name-cell="{ row }">
            <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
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
        </UTable>
      </PanelSection>

      <UEmpty
        v-else
        icon="i-lucide-layers"
        title="Add your first environment"
        :description="canCreate ? 'Environments separate the stages you ship to, like development and production.' : 'This project has no environments yet. Someone who can create environments needs to add the first one.'"
        :actions="canCreate ? [{ label: 'New environment', icon: 'i-lucide-plus', onClick: openEnvironmentModal }] : []"
      />
    </template>
  </UDashboardPanel>
</template>
