<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const { project, environment, flag, canRestore } = defineProps<{
  project: Project
  environment: Environment
  flag: Flag
  canRestore: boolean
}>()

type VersionRow = FlagVersion & { summary: string }

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { flagVersionsQuery, restoreFlagVersion } = useFlags()
const { changeRequestRaised } = useChangeRequests()
const queryCache = useQueryCache()
const confirmModal = useOverlay().create(LazyConfirmModal)

const { data, error, isLoading, hasNextPage, loadNextPage, refetch } = useInfiniteQuery(() => flagVersionsQuery(project.key, environment.id, flag.id))
const versions = computed(() => data.value?.pages.flatMap(page => page.items) ?? [])

const rows = computed<VersionRow[]>(() => versions.value.map((version, index) => {
  const previous = versions.value[index + 1]
  let summary = ''
  if (previous) {
    summary = flagChangeSummary(compareFlagSnapshots(previous, version)) || 'No changes'
  } else if (!hasNextPage.value) {
    summary = version.version === 1 ? 'Created' : 'History starts here'
  }
  return { ...version, summary }
}))

const columns: TableColumn<VersionRow>[] = [
  { id: 'version', header: 'Version' },
  { id: 'summary', header: 'Changes' },
  { id: 'author', header: 'Changed by', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'created', header: 'When', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } }
]

const requestedVersion = computed(() => {
  const requested = Number(route.query.version)
  return Number.isInteger(requested) && requested > 0 && requested <= flag.version ? requested : undefined
})
const shownVersion = ref(requestedVersion.value)
watch(requestedVersion, (version) => {
  if (version !== undefined) {
    shownVersion.value = version
  }
})

const shownEntry = computed(() => {
  const index = versions.value.findIndex(version => version.version === shownVersion.value)
  const previous = versions.value[index + 1]
  if (index < 0 || (!previous && hasNextPage.value)) {
    return undefined
  }
  return { version: versions.value[index]!, previous: previous ?? null }
})

function openVersion(version: number) {
  router.replace({ query: { ...route.query, version: String(version) } })
}

function setOpen(open: boolean) {
  if (!open) {
    router.replace({ query: { ...route.query, version: undefined } })
  }
}

async function refreshFlag() {
  await Promise.all([
    queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) }),
    queryCache.invalidateQueries({ key: flagVersionsKey(project.key, environment.id, flag.id) })
  ])
}

const { mutate: restore, isLoading: restoring } = useMutation({
  mutation: (version: FlagVersion) => restoreFlagVersion(project.key, environment.id, flag.id, version.version, { version: flag.version }),
  onSuccess: async (restored, version) => {
    if (isChangeRequest(restored)) {
      return changeRequestRaised(project.key, restored)
    }
    notifySuccess(`Version ${version.version} restored as version ${restored.version}`)
    await refreshFlag()
    await router.replace({ query: { ...route.query, version: undefined } })
  },
  onError: async (error) => {
    if (isVersionConflict(error)) {
      notifyError('This flag changed since you opened it. History now shows the latest version.')
      await refreshFlag()
    } else {
      notifyFailure(error)
    }
  }
})

async function confirmRestore(version: FlagVersion) {
  const changes = flagChangeSummary(compareFlagSnapshots(flag, version))
  const confirmed = await confirmModal.open({
    title: `Restore version ${version.version}?`,
    description: `Its name, description, schedule, rollout and rules come back as version ${flag.version + 1}, and the flag stays ${flag.enabled ? 'on' : 'off'}. Changes: ${changes}.${environment.protected ? ` ${environment.name} is protected, so this waits for approval.` : ''}`,
    confirmLabel: 'Restore version',
    confirmColor: 'primary'
  })
  if (confirmed) {
    restore(version)
  }
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <PanelSection
      title="Versions"
      description="Each save of the flag's settings."
      scroll
      class="min-w-0"
    >
      <UTable
        v-if="rows.length"
        :data="rows"
        :columns="columns"
        @select="(_, row) => openVersion(row.original.version)"
      >
        <template #version-cell="{ row }">
          <span class="flex items-center gap-2">
            <span class="font-semibold text-highlighted">Version {{ row.original.version }}</span>
            <UBadge
              v-if="row.original.version === flag.version"
              label="Current"
              variant="outline"
            />
          </span>
        </template>

        <template #summary-cell="{ row }">
          <span v-if="row.original.summary">{{ row.original.summary }}</span>
          <span
            v-else
            class="text-muted"
          >—</span>
        </template>

        <template #author-cell="{ row }">
          <UUser
            :name="row.original.created_by"
            :avatar="{ alt: row.original.created_by }"
            size="sm"
          />
        </template>

        <template #created-cell="{ row }">
          <NuxtTime
            :datetime="row.original.created_at"
            date-style="medium"
            time-style="short"
            class="text-muted"
          />
        </template>
      </UTable>

      <div
        v-else-if="error && !data"
        class="px-4 pb-5 sm:px-6"
      >
        <UAlert
          title="Couldn't load the history"
          color="error"
          variant="subtle"
          :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
        />
      </div>

      <div
        v-else-if="!data"
        class="flex justify-center py-6"
      >
        <UIcon
          name="i-lucide-loader-circle"
          class="size-5 animate-spin text-muted"
        />
      </div>

      <UEmpty
        v-else
        title="No saved versions"
        description="Saving the flag adds one."
      />

      <ListMore
        :has-next-page="hasNextPage"
        :loading="isLoading"
        @load="loadNextPage()"
      />
    </PanelSection>

    <USlideover
      :open="requestedVersion !== undefined"
      title="Version history"
      :ui="{ content: 'sm:max-w-2xl', body: 'p-0 sm:p-0' }"
      @update:open="setOpen"
    >
      <template #body>
        <FlagVersionDetail
          v-if="shownVersion"
          :project="project"
          :environment="environment"
          :flag="flag"
          :version="shownVersion"
          :initial="shownEntry"
          :can-restore="canRestore"
          :restoring="restoring"
          class="text-sm"
          @restore="confirmRestore"
        />
      </template>
    </USlideover>
  </div>
</template>
