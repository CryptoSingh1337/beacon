<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal, LazyEnvironmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Flags · ${project.name}` })

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyFailure } = useNotify()
const { environmentsQuery } = useEnvironments()
const { flagsQuery, toggleFlag, deleteFlag } = useFlags()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const environmentModal = overlay.create(LazyEnvironmentModal)
const confirmModal = overlay.create(LazyConfirmModal)
const { data: environments } = useQuery(environmentsQuery(project.key))

const environment = computed(() => environments.value?.find(candidate => candidate.key === route.query.environment)
  ?? environments.value?.find(candidate => access.can(project, 'environment:read', candidate.key))
  ?? environments.value?.[0])

const environmentKey = computed({
  get: () => environment.value?.key,
  set: (key?: string) => router.replace({ query: { environment: key } })
})

const environmentItems = computed(() => (environments.value ?? []).map(candidate => ({ label: candidate.name, value: candidate.key })))

function allowed(action: Action) {
  return !!environment.value && access.can(project, action, environment.value.key)
}

const canRead = computed(() => allowed('environment:read'))
const canCreate = computed(() => allowed('flag:create'))
const canUpdate = computed(() => allowed('flag:update'))
const canDelete = computed(() => allowed('flag:delete'))
const canCreateEnvironment = computed(() => access.can(project, 'environment:create'))

const { data, error, isPending, isLoading, refresh, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(() => ({
  ...flagsQuery(project.key, environment.value?.id ?? 0),
  enabled: canRead.value
}))
const flags = computed(() => data.value?.pages.flatMap(page => page.items))
if (canRead.value && isPending.value) {
  await refresh()
  if (error.value) {
    throw createError({ status: error.value.status, statusText: 'Could not load the flags', fatal: true })
  }
}

const { mutate: toggle, isLoading: toggling, variables: toggled } = useMutation({
  mutation: (flag: Flag) => toggleFlag(project.key, flag.environment_id, flag.id, {
    enabled: !flag.enabled
  }),
  onSuccess: (updated) => {
    notifySuccess(updated.enabled ? 'Flag enabled' : 'Flag disabled')
    return queryCache.invalidateQueries({ key: flagsKey(project.key, updated.environment_id) })
  },
  onError: (error, flag) => {
    notifyFailure(error)
    return queryCache.invalidateQueries({ key: flagsKey(project.key, flag.environment_id) })
  }
})

const { mutate: removeFlag } = useMutation({
  mutation: (flag: Flag) => deleteFlag(project.key, flag.environment_id, flag.id),
  onSuccess: (_, flag) => {
    notifySuccess('Flag deleted')
    return queryCache.invalidateQueries({ key: flagsKey(project.key, flag.environment_id) })
  },
  onError: notifyFailure
})

const columns = computed<TableColumn<Flag>[]>(() => [
  { accessorKey: 'name', header: 'Name', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'type', header: 'Type', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'schedule', header: 'Schedule', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'enabled', header: 'Enabled' },
  ...(canDelete.value ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

function flagActions(flag: Flag): DropdownMenuItem[] {
  return [
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteFlag(flag) }
  ]
}

function flagLocation(path: string) {
  return { path: `/projects/${project.key}/flags/${path}`, query: { environment: environment.value?.key } }
}

function openEnvironmentModal() {
  environmentModal.open({ projectKey: project.key })
}

async function confirmDeleteFlag(flag: Flag) {
  const confirmed = await confirmModal.open({
    title: `Delete ${flag.name}?`,
    description: `It's removed from ${environment.value?.name}. This can't be undone.`,
    confirmLabel: 'Delete flag'
  })
  if (confirmed) {
    removeFlag(flag)
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Flags"
        description="Turn features on and off in each environment, for everyone or only for those a rule matches."
      >
        <template #links>
          <UButton
            v-if="canCreate && flags?.length"
            label="New flag"
            icon="i-lucide-plus"
            :to="flagLocation('new')"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <UEmpty
        v-if="!environment"
        icon="i-lucide-layers"
        title="Add an environment first"
        :description="canCreateEnvironment ? 'Flags live in an environment, like development or production.' : 'Flags live in an environment. Someone who can create environments needs to add the first one.'"
        :actions="canCreateEnvironment ? [{ label: 'New environment', icon: 'i-lucide-plus', onClick: openEnvironmentModal }] : []"
      />

      <PanelSection
        v-else
        flush
      >
        <template #header>
          <USelect
            v-model="environmentKey"
            :items="environmentItems"
            icon="i-lucide-layers"
            aria-label="Environment"
            size="sm"
            class="w-full sm:w-56"
          />
        </template>

        <UEmpty
          v-if="!canRead"
          icon="i-lucide-lock"
          :title="`You can't see the flags in ${environment.name}`"
          description="Ask a project owner if you need access."
        />

        <UEmpty
          v-else-if="error && !flags"
          icon="i-lucide-circle-alert"
          title="Couldn't load the flags"
          :description="error.data?.message ?? error.message"
          :actions="[{ label: 'Try again', icon: 'i-lucide-refresh-cw', onClick: () => refetch() }]"
        />

        <UTable
          v-else-if="isPending || flags?.length"
          :data="flags ?? []"
          :columns="columns"
          :loading="isPending"
          @select="(_, row) => navigateTo(flagLocation(String(row.original.id)))"
        >
          <template #loading>
            Loading flags…
          </template>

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

          <template #type-cell="{ row }">
            <UBadge
              :label="flagTypeLabel(row.original.type)"
              variant="outline"
            />
          </template>

          <template #schedule-cell="{ row }">
            <FlagSchedule
              v-if="flagSchedule(row.original)"
              :flag="row.original"
            />
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>

          <template #enabled-cell="{ row }">
            <USwitch
              :model-value="row.original.enabled"
              :disabled="!canUpdate"
              :loading="toggling && toggled?.id === row.original.id"
              :aria-label="`Enable ${row.original.name}`"
              @update:model-value="toggle(row.original)"
            />
          </template>

          <template #actions-cell="{ row }">
            <UDropdownMenu
              :items="flagActions(row.original)"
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

        <UEmpty
          v-else
          icon="i-lucide-flag"
          :title="`No flags in ${environment.name} yet`"
          :description="canCreate ? 'Create a flag to turn a feature on or off without a deploy.' : 'Someone who can create flags here needs to add the first one.'"
          :actions="canCreate ? [{ label: 'New flag', icon: 'i-lucide-plus', to: flagLocation('new') }] : []"
        />

        <ListMore
          :has-next-page="hasNextPage"
          :loading="isLoading"
          @load="loadNextPage()"
        />
      </PanelSection>
    </template>
  </UDashboardPanel>
</template>
