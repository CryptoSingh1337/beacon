<script setup lang="ts">
import { useMediaQuery } from '@vueuse/core'
import { LazyConfirmModal } from '#components'

const { project, environment, flag, canRestore } = defineProps<{
  project: Project
  environment: Environment
  flag: Flag
  canRestore: boolean
}>()

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyError, notifyFailure, notifyChangeRequest } = useNotify()
const { flagVersionsQuery, restoreFlagVersion } = useFlags()
const queryCache = useQueryCache()
const confirmModal = useOverlay().create(LazyConfirmModal)
const wide = useMediaQuery('(min-width: 80rem)')

const { data, error, isLoading, hasNextPage, loadNextPage, refetch } = useInfiniteQuery(() => flagVersionsQuery(project.key, environment.id, flag.id))
const versions = computed(() => data.value?.pages.flatMap(page => page.items) ?? [])

const rows = computed(() => versions.value.map((version, index) => {
  const previous = versions.value[index + 1]
  let summary = ''
  if (previous) {
    summary = flagChangeSummary(compareFlagSnapshots(previous, version)) || 'No changes'
  } else if (!hasNextPage.value) {
    summary = version.version === 1 ? 'Created' : 'History starts here'
  }
  return { ...version, summary }
}))

const selectedVersion = computed(() => {
  const requested = Number(route.query.version)
  return Number.isInteger(requested) && requested > 0 && requested <= flag.version ? requested : flag.version
})

const selectedEntry = computed(() => {
  const index = versions.value.findIndex(version => version.version === selectedVersion.value)
  const previous = versions.value[index + 1]
  if (index < 0 || (!previous && hasNextPage.value)) {
    return undefined
  }
  return { version: versions.value[index]!, previous: previous ?? null }
})

const detailOpen = ref(false)

async function refreshFlag() {
  await Promise.all([
    queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) }),
    queryCache.invalidateQueries({ key: flagVersionsKey(project.key, environment.id, flag.id) })
  ])
}

function select(version: number) {
  router.replace({ query: { ...route.query, version: version === flag.version ? undefined : String(version) } })
  detailOpen.value = true
}

const { mutate: restore, isLoading: restoring } = useMutation({
  mutation: (version: FlagVersion) => restoreFlagVersion(project.key, environment.id, flag.id, version.version, { version: flag.version }),
  onSuccess: async (restored, version) => {
    if (isChangeRequest(restored)) {
      notifyChangeRequest(project.key, restored)
      await queryCache.invalidateQueries({ key: changeRequestsKey(project.key) })
      return
    }
    notifySuccess(`Version ${version.version} restored as version ${restored.version}`)
    await refreshFlag()
    await router.replace({ query: { ...route.query, version: undefined } })
    detailOpen.value = false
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
  <div class="flex min-h-0 flex-1 flex-col xl:flex-row">
    <PanelSection
      title="Versions"
      description="Each save of the flag's settings."
      scroll
      class="min-w-0 xl:max-h-full xl:flex-[2] xl:self-start"
    >
      <ul
        v-if="rows.length"
        class="divide-y divide-default border-t border-default"
      >
        <li
          v-for="row in rows"
          :key="row.version"
        >
          <button
            type="button"
            class="relative flex w-full items-start gap-3 px-4 py-2.5 text-start hover:bg-muted sm:px-6"
            :class="{ 'bg-selected after:absolute after:inset-y-0 after:start-0 after:w-0.5 after:bg-primary hover:bg-selected': row.version === selectedVersion }"
            :aria-current="row.version === selectedVersion ? 'true' : undefined"
            @click="select(row.version)"
          >
            <UAvatar
              :alt="row.created_by"
              size="xs"
              class="mt-0.5"
            />
            <span class="flex min-w-0 flex-1 flex-col">
              <span class="flex items-center gap-2">
                <span class="font-semibold text-highlighted">Version {{ row.version }}</span>
                <UBadge
                  v-if="row.version === flag.version"
                  label="Current"
                  variant="outline"
                />
                <NuxtTime
                  :datetime="row.created_at"
                  date-style="medium"
                  time-style="short"
                  class="ms-auto shrink-0 text-xs text-muted"
                />
              </span>
              <span class="truncate text-xs text-muted">
                {{ row.created_by }}<template v-if="row.summary"> · {{ row.summary }}</template>
              </span>
            </span>
          </button>
        </li>
      </ul>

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

    <FlagVersionDetail
      :project="project"
      :environment="environment"
      :flag="flag"
      :version="selectedVersion"
      :initial="selectedEntry"
      :can-restore="canRestore"
      :restoring="restoring"
      class="max-xl:hidden xl:max-h-full xl:min-w-0 xl:flex-[3] xl:self-start xl:overflow-y-auto xl:border-s xl:border-default"
      @restore="confirmRestore"
    />

    <USlideover
      :open="detailOpen && !wide"
      title="Version history"
      :ui="{ content: 'sm:max-w-2xl', body: 'p-0 sm:p-0' }"
      @update:open="detailOpen = $event"
    >
      <template #body>
        <FlagVersionDetail
          :project="project"
          :environment="environment"
          :flag="flag"
          :version="selectedVersion"
          :initial="selectedEntry"
          :can-restore="canRestore"
          :restoring="restoring"
          class="text-sm"
          @restore="confirmRestore"
        />
      </template>
    </USlideover>
  </div>
</template>
