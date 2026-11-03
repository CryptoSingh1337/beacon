<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal, LazyRolloutStrategyModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Rollout strategies · ${project.name}` })

const { notifySuccess, notifyFailure } = useNotify()
const { rolloutStrategiesQuery, deleteRolloutStrategy } = useRolloutStrategies()
const { attributesQuery } = useAttributes()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const strategyModal = overlay.create(LazyRolloutStrategyModal)
const confirmModal = overlay.create(LazyConfirmModal)

const { data: strategies, isPending: strategiesPending, refresh: refreshStrategies } = useQuery(rolloutStrategiesQuery(project.key))
const { data: attributes, isPending: attributesPending, refresh: refreshAttributes } = useQuery(attributesQuery(project.key))
if (strategiesPending.value || attributesPending.value) {
  const [strategiesState, attributesState] = await Promise.all([refreshStrategies(), refreshAttributes()])
  const error = strategiesState.error ?? attributesState.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the rollout strategies', fatal: true })
  }
}

const { mutate: remove } = useMutation({
  mutation: (strategy: RolloutStrategy) => deleteRolloutStrategy(project.key, strategy.id),
  onSuccess: () => {
    notifySuccess('Strategy deleted')
    return queryCache.invalidateQueries({ key: rolloutStrategiesKey(project.key) })
  },
  onError: notifyFailure
})

const canManage = computed(() => access.can(project, 'rollout_strategy:manage'))
const hasIdentifier = computed(() => !!attributes.value?.some(attribute => attribute.identifier))

const columns = computed<TableColumn<RolloutStrategy>[]>(() => [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'type', header: 'Type' },
  { id: 'attribute', header: 'Split by' },
  { id: 'serves', header: 'Serves' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(canManage.value ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

function strategyActions(strategy: RolloutStrategy): DropdownMenuItem[] {
  return [
    { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openStrategyModal(strategy) },
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteStrategy(strategy) }
  ]
}

function openStrategyModal(strategy?: RolloutStrategy) {
  strategyModal.open({ projectKey: project.key, strategy, readonly: !canManage.value })
}

async function confirmDeleteStrategy(strategy: RolloutStrategy) {
  const confirmed = await confirmModal.open({
    title: `Delete ${strategy.name}?`,
    description: 'Flags that copied it keep their rollouts.',
    confirmLabel: 'Delete strategy'
  })
  if (confirmed) {
    remove(strategy)
  }
}

const emptyDescription = computed(() => {
  if (!canManage.value) {
    return 'Someone who can manage rollout strategies needs to add the first one.'
  }
  return hasIdentifier.value
    ? 'Save a percentage or a ramp that flags can start from.'
    : 'Rollouts split subjects by an identifier attribute, such as Rider.id. Mark one in Attributes first.'
})

const emptyActions = computed(() => {
  if (!canManage.value) {
    return []
  }
  return hasIdentifier.value
    ? [{ label: 'New strategy', variant: 'link' as const, onClick: () => openStrategyModal() }]
    : [{ label: 'Open Attributes', variant: 'link' as const, to: `/projects/${project.key}/attributes` }]
})
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Rollout strategies"
        description="Percentages and ramps a flag can start from."
      >
        <template #links>
          <UButton
            v-if="canManage && strategies?.length"
            label="New strategy"
            icon="i-lucide-plus"
            @click="openStrategyModal()"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <PanelSection
        v-if="strategies?.length"
        scroll
      >
        <UTable
          :data="strategies"
          :columns="columns"
          @select="(_, row) => openStrategyModal(row.original)"
        >
          <template #name-cell="{ row }">
            <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
          </template>

          <template #type-cell="{ row }">
            <UBadge
              :label="rolloutTypeLabel(row.original.type)"
              variant="outline"
            />
          </template>

          <template #attribute-cell="{ row }">
            <span class="font-mono">{{ row.original.config.attribute }}</span>
          </template>

          <template #serves-cell="{ row }">
            <span class="tabular-nums">{{ rolloutSummary(row.original.type, row.original.config) }}</span>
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

          <template #actions-cell="{ row }">
            <UDropdownMenu
              :items="strategyActions(row.original)"
              :content="{ align: 'end' }"
            >
              <UButton
                icon="i-lucide-ellipsis"
                :aria-label="`Actions for ${row.original.name}`"
                color="neutral"
                variant="ghost"
                size="sm"
              />
            </UDropdownMenu>
          </template>
        </UTable>
      </PanelSection>

      <UEmpty
        v-else
        title="No rollout strategies yet"
        :description="emptyDescription"
        :actions="emptyActions"
      />
    </template>
  </UDashboardPanel>
</template>
