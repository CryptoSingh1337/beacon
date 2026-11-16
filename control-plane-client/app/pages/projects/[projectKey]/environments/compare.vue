<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { useMediaQuery } from '@vueuse/core'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Compare environments · ${project.name}` })

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyFailure } = useNotify()
const { environmentsQuery } = useEnvironments()
const { flagComparisonQuery, promoteFlags } = useFlags()
const { changeRequestRaised } = useChangeRequests()
const access = useProjectAccess()
const queryCache = useQueryCache()
const wide = useMediaQuery('(min-width: 80rem)')
const { data: environments } = useQuery(environmentsQuery(project.key))

const readable = computed(() => (environments.value ?? []).filter(environment => access.can(project, 'environment:read', environment.key)))

function queryValue(name: string) {
  const value = route.query[name]
  return typeof value === 'string' ? value : undefined
}

function setQuery(changes: Record<string, string | undefined>) {
  return router.replace({ query: { ...route.query, ...changes } })
}

const from = computed(() => readable.value.find(environment => environment.key === queryValue('from')) ?? readable.value[0])
const to = computed(() => {
  const others = readable.value.filter(environment => environment.key !== from.value?.key)
  const next = readable.value[readable.value.findIndex(environment => environment.key === from.value?.key) + 1]
  return others.find(environment => environment.key === queryValue('to')) ?? next ?? others[0]
})

const fromKey = computed({
  get: () => from.value?.key,
  set: (key?: string) => setQuery({ from: key, to: key === to.value?.key ? undefined : to.value?.key })
})
const toKey = computed({
  get: () => to.value?.key,
  set: (key?: string) => setQuery({ to: key })
})
const fromItems = computed(() => readable.value.map(environment => ({ label: environment.name, value: environment.key })))
const toItems = computed(() => fromItems.value.filter(item => item.value !== from.value?.key))

const viewItems = [
  { label: 'Different', value: 'differs' },
  { label: 'All', value: 'all' }
]
const differs = computed(() => route.query.view !== 'all')
const view = computed({
  get: () => differs.value ? 'differs' : 'all',
  set: (value: string | number) => setQuery({ view: value === 'all' ? 'all' : undefined })
})

const ready = computed(() => !!from.value && !!to.value)

const { data, error, isPending, isLoading, refresh, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(() => ({
  ...flagComparisonQuery(project.key, to.value?.id ?? 0, from.value?.id ?? 0, differs.value),
  enabled: ready.value
}))
const pairs = computed(() => data.value?.pages.flatMap(page => page.items))
if (ready.value && isPending.value) {
  await refresh()
  if (error.value) {
    throw createError({ status: error.value.status, statusText: 'Could not compare the environments', fatal: true })
  }
}

const empty = computed(() => !isPending.value && !pairs.value?.length)

function showAll() {
  view.value = 'all'
}

const canPromote = computed(() => !!to.value && access.can(project, 'flag:update', to.value.key))
const canCreate = computed(() => !!to.value && access.can(project, 'flag:create', to.value.key))
const canCreateEnvironment = computed(() => access.can(project, 'environment:create'))

function blocker(pair: FlagPair) {
  return to.value ? promotionBlocker(pair, to.value) : null
}

const summaries = new WeakMap<FlagPair, string>()

function summary(pair: FlagPair) {
  if (!summaries.has(pair)) {
    summaries.set(pair, promotionSummary(pair))
  }
  return summaries.get(pair)!
}

const rowSelection = ref<Record<string, boolean>>({})
const reviewing = ref(false)
const selectedPairs = computed(() => (pairs.value ?? []).filter(pair => rowSelection.value[pair.source.key] && !blocker(pair)))
const selectionFull = computed(() => selectedPairs.value.length >= maxPromotedFlags)
watch(() => JSON.stringify([from.value?.id, to.value?.id, differs.value]), () => {
  rowSelection.value = {}
})

function selectLoadedPairs(selected: boolean) {
  if (!selected || selectionFull.value) {
    rowSelection.value = {}
    return
  }
  const added = (pairs.value ?? [])
    .filter(pair => !rowSelection.value[pair.source.key] && !blocker(pair))
    .slice(0, maxPromotedFlags - selectedPairs.value.length)
  rowSelection.value = { ...rowSelection.value, ...Object.fromEntries(added.map(pair => [pair.source.key, true])) }
}

const openFlag = ref<string>()
watch(() => selectedPairs.value.map(pair => pair.source.key), (keys, previous) => {
  openFlag.value = keys.find(key => !previous.includes(key)) ?? openFlag.value
})

const { mutate: promote, isLoading: promoting } = useMutation({
  mutation: ({ source, target, selected }: { source: Environment, target: Environment, selected: FlagPair[] }) => promoteFlags(project.key, target.id, {
    source_environment_id: source.id,
    flags: selected.map(pair => ({ key: pair.source.key, version: pair.source.version, target_version: pair.target?.version ?? null }))
  }),
  onSuccess: (result, { target, selected }) => {
    rowSelection.value = {}
    reviewing.value = false
    if (isChangeRequest(result)) {
      return changeRequestRaised(project.key, result)
    }
    notifySuccess(flagCountLabel(selected.length, `promoted to ${target.name}`))
    return Promise.all([
      queryCache.invalidateQueries({ key: flagsKey(project.key, target.id) }),
      queryCache.invalidateQueries({ key: environmentFlagVersionsKey(project.key, target.id) })
    ])
  },
  onError: (error, { target }) => {
    notifyFailure(error)
    return queryCache.invalidateQueries({ key: flagsKey(project.key, target.id) })
  }
})

function promoteSelected() {
  if (from.value && to.value) {
    promote({ source: from.value, target: to.value, selected: selectedPairs.value })
  }
}

const preview = computed(() => ({
  from: from.value!,
  to: to.value!,
  pairs: selectedPairs.value,
  canPromote: canPromote.value,
  canCreate: canCreate.value,
  promoting: promoting.value
}))

const section = useTemplateRef('section')
const rowHeight = 37
const virtualize = {
  estimateSize: rowHeight,
  initialRect: { width: 0, height: (pairs.value?.length ?? 0) * rowHeight },
  getScrollElement: () => section.value?.scroller ?? null
}

const columns = computed<TableColumn<FlagPair>[]>(() => [
  { id: 'select', meta: { class: { th: 'w-10' } } },
  { id: 'name', header: 'Name', meta: { class: { th: 'w-44' } } },
  { id: 'key', header: 'Key', meta: { class: { th: 'w-44' } } },
  { id: 'from', header: from.value?.name, meta: { class: { th: 'w-36 max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'to', header: to.value?.name, meta: { class: { th: 'w-36 max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'changes', header: 'Changes', meta: { class: { th: 'w-72' } } }
])
</script>

<template>
  <UDashboardPanel :ui="{ body: 'overflow-hidden' }">
    <template #header>
      <UPageHeader
        title="Compare environments"
        description="See how flags differ between two environments, then copy the ones you pick."
      >
        <template #headline>
          <ULink
            :to="`/projects/${project.key}/environments`"
            class="me-1 inline-flex items-center gap-1"
          >
            <UIcon
              name="i-lucide-arrow-left"
              class="size-3.5"
            />
            Environments
          </ULink>
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <UEmpty
        v-if="!from || !to"
        title="Compare needs two environments you can see"
        :description="(environments?.length ?? 0) > 1 ? 'Ask a project owner if you need access to another environment.' : canCreateEnvironment ? 'Add another environment, like production, to compare with.' : 'Someone who can create environments needs to add another one.'"
        :actions="[{ label: 'Go to environments', variant: 'link', to: `/projects/${project.key}/environments` }]"
      />

      <div
        v-else
        class="flex min-h-0 flex-1 flex-col xl:flex-row"
      >
        <PanelSection
          ref="section"
          scroll
          :fill="empty"
          :class="{ 'min-w-0 xl:max-h-full xl:flex-[3] xl:self-start': !empty }"
        >
          <template #header>
            <div class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
              <USelect
                v-model="fromKey"
                :items="fromItems"
                icon="i-lucide-layers"
                aria-label="From"
                class="w-full sm:w-48"
              />
              <UIcon
                name="i-lucide-arrow-right"
                class="size-4 shrink-0 text-muted max-sm:hidden"
              />
              <USelect
                v-model="toKey"
                :items="toItems"
                icon="i-lucide-layers"
                aria-label="To"
                class="w-full sm:w-48"
              />
            </div>
          </template>

          <template #actions>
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
            v-if="selectedPairs.length"
            #bar
          >
            <div class="flex flex-wrap items-center gap-2 border-y border-default bg-muted/40 px-4 py-2 sm:px-6">
              <p class="me-2 font-medium text-highlighted">
                {{ selectedPairs.length }} selected
              </p>
              <UButton
                :label="selectedPairs.length === 1 ? 'Review flag' : `Review ${selectedPairs.length} flags`"
                icon="i-lucide-git-compare-arrows"
                color="neutral"
                variant="outline"
                class="xl:hidden"
                @click="reviewing = true"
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
                At most {{ maxPromotedFlags }} at a time
              </p>
            </div>
          </template>

          <UEmpty
            v-if="error && !pairs"
            title="Couldn't compare the environments"
            :description="error.data?.message ?? error.message"
            :actions="[{ label: 'Try again', variant: 'link', onClick: () => refetch() }]"
          />

          <UEmpty
            v-else-if="empty && differs"
            :title="`Every flag in ${from.name} matches ${to.name}`"
            description="Promoting would change nothing."
            :actions="[{ label: 'Show all flags', variant: 'link', onClick: showAll }]"
          />

          <UEmpty
            v-else-if="empty"
            :title="`${from.name} has no flags yet`"
            description="Flags created there show up here to compare."
          />

          <template v-else>
            <UTable
              v-model:row-selection="rowSelection"
              :data="pairs ?? []"
              :columns="columns"
              :get-row-id="(pair: FlagPair) => pair.source.key"
              :row-selection-options="{ enableRowSelection: row => !blocker(row.original) && (row.getIsSelected() || !selectionFull) }"
              :virtualize="virtualize"
              :loading="isPending"
              :ui="{ base: 'w-full table-fixed', td: 'truncate' }"
              @select="(_, row) => row.getCanSelect() && row.toggleSelected()"
            >
              <template #loading>
                Comparing flags…
              </template>

              <template #select-header="{ table }">
                <UCheckbox
                  :model-value="table.getIsAllRowsSelected() || (table.getIsSomeRowsSelected() && 'indeterminate')"
                  aria-label="Select every flag"
                  @update:model-value="value => selectLoadedPairs(!!value)"
                />
              </template>

              <template #select-cell="{ row }">
                <UCheckbox
                  :model-value="row.getIsSelected()"
                  :disabled="!row.getCanSelect()"
                  :aria-label="`Select ${row.original.source.name}`"
                  @update:model-value="value => row.toggleSelected(!!value)"
                />
              </template>

              <template #name-cell="{ row }">
                <span
                  :title="row.original.source.name"
                  class="font-semibold text-highlighted"
                >{{ row.original.source.name }}</span>
              </template>

              <template #key-cell="{ row }">
                <CopyableKey :value="row.original.source.key" />
              </template>

              <template #from-cell="{ row }">
                <span class="text-muted">{{ flagSummary(row.original.source) }}</span>
              </template>

              <template #to-cell="{ row }">
                <span class="text-muted">{{ row.original.target ? flagSummary(row.original.target) : `Not in ${to.name}` }}</span>
              </template>

              <template #changes-cell="{ row }">
                <span
                  v-if="blocker(row.original)"
                  :title="blocker(row.original) ?? undefined"
                  class="flex items-center gap-1.5 text-muted"
                >
                  <UIcon
                    name="i-lucide-ban"
                    class="size-3.5 shrink-0"
                  />
                  <span class="truncate">{{ blocker(row.original) }}</span>
                </span>
                <p
                  v-else
                  :title="summary(row.original)"
                  class="max-w-xs truncate text-highlighted"
                >
                  {{ summary(row.original) }}
                </p>
              </template>
            </UTable>

            <ListMore
              :has-next-page="hasNextPage"
              :loading="isLoading"
              @load="loadNextPage()"
            />
          </template>
        </PanelSection>

        <template v-if="!empty">
          <FlagPromotionPreview
            v-model:open="openFlag"
            v-bind="preview"
            class="max-xl:hidden xl:max-h-full xl:min-w-96 xl:flex-[2] xl:overflow-y-auto xl:border-s xl:border-default"
            @promote="promoteSelected"
          />

          <USlideover
            :open="reviewing && !wide"
            title="Review promotion"
            :ui="{ content: 'sm:max-w-2xl', body: 'p-0 sm:p-0' }"
            @update:open="reviewing = $event"
          >
            <template #body>
              <FlagPromotionPreview
                v-model:open="openFlag"
                v-bind="preview"
                class="min-h-full text-sm"
                @promote="promoteSelected"
              />
            </template>
          </USlideover>
        </template>
      </div>
    </template>
  </UDashboardPanel>
</template>
