<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { refDebounced } from '@vueuse/core'
import { LazyConfirmModal, LazyEnvironmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Flags · ${project.name}` })

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyFailure } = useNotify()
const { environmentsQuery } = useEnvironments()
const { flagsQuery, flagTagsQuery, patchFlag, archiveFlags, unarchiveFlags, deleteFlag } = useFlags()
const { changeRequestRaised } = useChangeRequests()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const environmentModal = overlay.create(LazyEnvironmentModal)
const confirmModal = overlay.create(LazyConfirmModal)
const { data: environments } = useQuery(environmentsQuery(project.key))

const environment = computed(() => environments.value?.find(candidate => candidate.key === route.query.environment)
  ?? environments.value?.find(candidate => access.can(project, 'environment:read', candidate.key))
  ?? environments.value?.[0])
const environmentId = computed(() => environment.value?.id ?? 0)

const environmentKey = computed({
  get: () => environment.value?.key,
  set: (key?: string) => router.replace({ query: { environment: key } })
})

const environmentItems = computed(() => (environments.value ?? []).map(candidate => ({ label: candidate.name, value: candidate.key })))

const archived = computed(() => route.query.archived === 'true')
const filter = computed<FlagFilter>(() => ({
  q: typeof route.query.q === 'string' && route.query.q.trim() ? route.query.q.trim() : undefined,
  tags: [route.query.tag].flat().filter((tag): tag is string => typeof tag === 'string' && tag !== ''),
  archived: archived.value
}))
const filtered = computed(() => !!filter.value.q || filter.value.tags.length > 0)

function setQuery(changes: Record<string, string | string[] | undefined>) {
  return router.replace({ query: { ...route.query, ...changes } })
}

const search = ref(filter.value.q ?? '')
const searched = refDebounced(search, 300)
watch(searched, (value) => {
  const q = value.trim() || undefined
  if (q !== filter.value.q) {
    setQuery({ q })
  }
})
watch(() => filter.value.q, (q) => {
  if ((q ?? '') !== search.value.trim()) {
    search.value = q ?? ''
  }
})

const selectedTags = computed({
  get: () => filter.value.tags,
  set: (tags: string[]) => setQuery({ tag: tags.length ? tags : undefined })
})

const viewItems = [
  { label: 'Active', value: 'active' },
  { label: 'Archived', value: 'archived' }
]

const view = computed({
  get: () => archived.value ? 'archived' : 'active',
  set: (value: string | number) => setQuery({ archived: value === 'archived' ? 'true' : undefined })
})

function clearFilters() {
  search.value = ''
  setQuery({ q: undefined, tag: undefined })
}

function allowed(action: Action) {
  return !!environment.value && access.can(project, action, environment.value.key)
}

const canRead = computed(() => allowed('environment:read'))
const canCreate = computed(() => allowed('flag:create'))
const canUpdate = computed(() => allowed('flag:update'))
const canDelete = computed(() => allowed('flag:delete'))
const canCreateEnvironment = computed(() => access.can(project, 'environment:create'))

const { data, error, isPending, isLoading, refresh, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(() => ({
  ...flagsQuery(project.key, environmentId.value, filter.value),
  enabled: canRead.value
}))
const flags = computed(() => data.value?.pages.flatMap(page => page.items))
if (canRead.value && isPending.value) {
  await refresh()
  if (error.value) {
    throw createError({ status: error.value.status, statusText: 'Could not load the flags', fatal: true })
  }
}

const { data: tags } = useQuery(() => ({
  ...flagTagsQuery(project.key, environmentId.value),
  enabled: canRead.value
}))
const tagItems = computed(() => [...new Set([...(tags.value ?? []), ...filter.value.tags])].sort())

const firstRun = computed(() => !filtered.value && !archived.value && !isPending.value && !flags.value?.length)

const rowSelection = ref<Record<string, boolean>>({})
const selectedFlags = computed(() => (flags.value ?? []).filter(flag => rowSelection.value[String(flag.id)]))
const selectionFull = computed(() => selectedFlags.value.length >= maxArchivedFlags)
watch(() => JSON.stringify([environmentId.value, filter.value]), () => {
  rowSelection.value = {}
})

function selectLoadedFlags(selected: boolean) {
  if (!selected || selectionFull.value) {
    rowSelection.value = {}
    return
  }
  const added = (flags.value ?? [])
    .filter(flag => !rowSelection.value[String(flag.id)])
    .slice(0, maxArchivedFlags - selectedFlags.value.length)
  rowSelection.value = { ...rowSelection.value, ...Object.fromEntries(added.map(flag => [String(flag.id), true])) }
}

function invalidateFlags() {
  return queryCache.invalidateQueries({ key: flagsKey(project.key, environmentId.value) })
}

const { mutate: toggle, isLoading: toggling, variables: toggled } = useMutation({
  mutation: (flag: Flag) => patchFlag(project.key, flag.environment_id, flag.id, {
    enabled: !flag.enabled
  }),
  onSuccess: (updated) => {
    if (isChangeRequest(updated)) {
      return changeRequestRaised(project.key, updated)
    }
    notifySuccess(updated.enabled ? 'Flag enabled' : 'Flag disabled')
    return invalidateFlags()
  },
  onError: (error) => {
    notifyFailure(error)
    return invalidateFlags()
  }
})

const { mutate: archive, isLoading: archiving } = useMutation({
  mutation: (selected: Flag[]) => archiveFlags(project.key, environmentId.value, { flag_ids: selected.map(flag => flag.id) }),
  onSuccess: (result, selected) => {
    rowSelection.value = {}
    if (isChangeRequest(result)) {
      return changeRequestRaised(project.key, result)
    }
    notifySuccess(flagCountLabel(selected.length, 'archived'))
    return invalidateFlags()
  },
  onError: notifyFailure
})

const { mutate: unarchive, isLoading: unarchiving } = useMutation({
  mutation: (selected: Flag[]) => unarchiveFlags(project.key, environmentId.value, { flag_ids: selected.map(flag => flag.id) }),
  onSuccess: (result, selected) => {
    rowSelection.value = {}
    if (isChangeRequest(result)) {
      return changeRequestRaised(project.key, result)
    }
    notifySuccess(flagCountLabel(selected.length, 'unarchived'))
    return invalidateFlags()
  },
  onError: notifyFailure
})

const { mutate: removeFlag } = useMutation({
  mutation: (flag: Flag) => deleteFlag(project.key, flag.environment_id, flag.id),
  onSuccess: (result) => {
    if (isChangeRequest(result)) {
      return changeRequestRaised(project.key, result)
    }
    notifySuccess('Flag deleted')
    return invalidateFlags()
  },
  onError: notifyFailure
})

const waitsForApproval = computed(() => environment.value?.protected ? ` ${environment.value.name} is protected, so this waits for approval.` : '')

const section = useTemplateRef('section')
const rowHeight = 37
const virtualize = {
  estimateSize: rowHeight,
  initialRect: { width: 0, height: (flags.value?.length ?? 0) * rowHeight },
  getScrollElement: () => section.value?.scroller ?? null
}

const columns = computed<TableColumn<Flag>[]>(() => [
  ...(canUpdate.value ? [{ id: 'select', meta: { class: { th: 'w-10' } } }] : []),
  { accessorKey: 'name', header: 'Name', meta: { class: { th: 'w-44' } } },
  { accessorKey: 'key', header: 'Key', meta: { class: { th: 'w-44' } } },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'w-40 max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'type', header: 'Type', meta: { class: { th: 'w-22 max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'tags', header: 'Tags', meta: { class: { th: 'w-44 max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'schedule', header: 'Schedule', meta: { class: { th: 'w-34 max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'rollout', header: 'Rollout', meta: { class: { th: 'w-28 max-sm:hidden', td: 'max-sm:hidden' } } },
  archived.value
    ? { accessorKey: 'archived_at', header: 'Archived', meta: { class: { th: 'w-32' } } }
    : { accessorKey: 'enabled', header: 'Enabled', meta: { class: { th: 'w-18' } } },
  ...(canUpdate.value || canDelete.value ? [{ id: 'actions', meta: { class: { th: 'w-16', td: 'text-end' } } }] : [])
])

function flagActions(flag: Flag): DropdownMenuItem[][] {
  return [
    canUpdate.value
      ? [flag.archived_at
          ? { label: 'Unarchive', icon: 'i-lucide-archive-restore', onSelect: () => unarchive([flag]) }
          : { label: 'Archive', icon: 'i-lucide-archive', onSelect: () => confirmArchive([flag]) }]
      : [],
    canDelete.value ? [{ label: 'Delete', icon: 'i-lucide-trash', color: 'error' as const, onSelect: () => confirmDeleteFlag(flag) }] : []
  ].filter(group => group.length)
}

function tagBadges(flag: Flag) {
  return flag.tags.map(tag => ({ key: tag, label: tag }))
}

function flagLocation(path: string) {
  return { path: `/projects/${project.key}/flags/${path}`, query: { environment: environment.value?.key } }
}

function openEnvironmentModal() {
  environmentModal.open({ projectKey: project.key })
}

async function confirmArchive(selected: Flag[]) {
  const one = selected.length === 1
  const confirmed = await confirmModal.open({
    title: one ? `Archive ${selected[0]?.name}?` : `Archive ${selected.length} flags?`,
    description: (one
      ? 'It leaves the list and can\'t be changed until it\'s unarchived. Its history is kept. Only a flag that\'s off can be archived.'
      : 'They leave the list and can\'t be changed until they\'re unarchived. Their history is kept. Only flags that are off can be archived.') + waitsForApproval.value,
    confirmLabel: one ? 'Archive flag' : 'Archive flags',
    confirmColor: 'primary'
  })
  if (confirmed) {
    archive(selected)
  }
}

async function confirmDeleteFlag(flag: Flag) {
  const confirmed = await confirmModal.open({
    title: `Delete ${flag.name}?`,
    description: `It's removed from ${environment.value?.name}. This can't be undone.${waitsForApproval.value}`,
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
            v-if="canRead && environments && environments.length > 1"
            label="Compare"
            icon="i-lucide-git-compare-arrows"
            color="neutral"
            variant="outline"
            :to="{ path: `/projects/${project.key}/environments/compare`, query: { from: environment?.key } }"
          />
          <UButton
            v-if="canCreate && !firstRun"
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
        title="Add an environment first"
        :description="canCreateEnvironment ? 'Flags live in an environment, like development or production.' : 'Flags live in an environment. Someone who can create environments needs to add the first one.'"
        :actions="canCreateEnvironment ? [{ label: 'New environment', variant: 'link', onClick: openEnvironmentModal }] : []"
      />

      <PanelSection
        v-else
        ref="section"
        scroll
        :fill="!canRead || (!isPending && !flags?.length)"
      >
        <template #header>
          <USelect
            v-model="environmentKey"
            :items="environmentItems"
            icon="i-lucide-layers"
            aria-label="Environment"
            class="w-full sm:w-56"
          />

          <EnvironmentProtectedBadge v-if="environment?.protected" />

          <template v-if="canRead">
            <UInput
              v-model="search"
              icon="i-lucide-search"
              placeholder="Search by name or key"
              aria-label="Search flags"
              class="w-full sm:w-64"
            />

            <USelectMenu
              v-if="tagItems.length"
              v-model="selectedTags"
              :items="tagItems"
              multiple
              icon="i-lucide-tag"
              placeholder="Tags"
              aria-label="Filter by tags"
              class="w-full sm:w-48"
            />
          </template>
        </template>

        <template
          v-if="canRead"
          #actions
        >
          <UTabs
            v-model="view"
            :items="viewItems"
            :content="false"
            variant="pill"
            color="neutral"
            size="xs"
          />
        </template>

        <template
          v-if="selectedFlags.length"
          #bar
        >
          <div class="flex flex-wrap items-center gap-2 border-y border-default bg-muted/40 px-4 py-2 sm:px-6">
            <p class="me-2 font-medium text-highlighted">
              {{ selectedFlags.length }} selected
            </p>
            <UButton
              v-if="archived"
              label="Unarchive"
              icon="i-lucide-archive-restore"
              color="neutral"
              variant="outline"
              :loading="unarchiving"
              @click="unarchive(selectedFlags)"
            />
            <UButton
              v-else
              label="Archive"
              icon="i-lucide-archive"
              color="neutral"
              variant="outline"
              :loading="archiving"
              @click="confirmArchive(selectedFlags)"
            />
            <UButton
              label="Clear selection"
              color="neutral"
              variant="ghost"
              @click="rowSelection = {}"
            />
            <p
              v-if="selectionFull"
              class="text-xs text-muted"
            >
              At most {{ maxArchivedFlags }} at a time
            </p>
          </div>
        </template>

        <UEmpty
          v-if="!canRead"
          :title="`You can't see the flags in ${environment.name}`"
          description="Ask a project owner if you need access."
        />

        <UEmpty
          v-else-if="error && !flags"
          title="Couldn't load the flags"
          :description="error.data?.message ?? error.message"
          :actions="[{ label: 'Try again', variant: 'link', onClick: () => refetch() }]"
        />

        <template v-else-if="isPending || flags?.length">
          <UTable
            v-model:row-selection="rowSelection"
            :data="flags ?? []"
            :columns="columns"
            :get-row-id="(flag: Flag) => String(flag.id)"
            :row-selection-options="{ enableRowSelection: row => row.getIsSelected() || !selectionFull }"
            :virtualize="virtualize"
            :loading="isPending"
            :ui="{ base: 'w-full table-fixed', td: 'truncate' }"
            @select="(_, row) => navigateTo(flagLocation(String(row.original.id)))"
          >
            <template #loading>
              Loading flags…
            </template>

            <template #select-header="{ table }">
              <UCheckbox
                :model-value="table.getIsAllRowsSelected() || (table.getIsSomeRowsSelected() && 'indeterminate')"
                aria-label="Select every flag"
                @update:model-value="value => selectLoadedFlags(!!value)"
              />
            </template>

            <template #select-cell="{ row }">
              <UCheckbox
                :model-value="row.getIsSelected()"
                :disabled="!row.getCanSelect()"
                :aria-label="`Select ${row.original.name}`"
                @update:model-value="value => row.toggleSelected(!!value)"
              />
            </template>

            <template #name-cell="{ row }">
              <span
                :title="row.original.name"
                class="font-semibold text-highlighted"
              >{{ row.original.name }}</span>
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

            <template #tags-cell="{ row }">
              <div
                v-if="row.original.temporary || row.original.tags.length"
                class="flex min-w-0 items-center gap-1"
              >
                <UBadge
                  v-if="row.original.temporary"
                  label="Temporary"
                  variant="outline"
                  class="shrink-0"
                />
                <BadgeSummary
                  v-if="row.original.tags.length"
                  :items="tagBadges(row.original)"
                  :max="row.original.temporary ? 1 : 2"
                />
              </div>
              <span
                v-else
                class="text-muted"
              >—</span>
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

            <template #rollout-cell="{ row }">
              <span
                v-if="row.original.rollout"
                class="font-mono tabular-nums"
              >{{ flagRolloutLabel(row.original.rollout) }}</span>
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

            <template #archived_at-cell="{ row }">
              <NuxtTime
                v-if="row.original.archived_at"
                :datetime="row.original.archived_at"
                date-style="medium"
                class="text-muted"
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
        </template>

        <UEmpty
          v-else-if="filtered"
          :title="archived ? 'No archived flags match' : 'No flags match'"
          description="Try another search or fewer tags."
          :actions="[{ label: 'Clear filters', variant: 'link', onClick: clearFilters }]"
        />

        <UEmpty
          v-else-if="archived"
          :title="`No archived flags in ${environment.name}`"
          description="Archived flags are hidden here and keep their history."
        />

        <UEmpty
          v-else
          :title="`No flags in ${environment.name} yet`"
          :description="canCreate ? 'Create a flag to turn a feature on or off without a deploy.' : 'Someone who can create flags here needs to add the first one.'"
          :actions="canCreate ? [{ label: 'New flag', variant: 'link', to: flagLocation('new') }] : []"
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
