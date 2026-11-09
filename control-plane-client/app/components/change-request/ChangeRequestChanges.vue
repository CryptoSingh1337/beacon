<script setup lang="ts">
const { project, environment, environments, request } = defineProps<{
  project: Project
  environment: Environment | null
  environments: Environment[]
  request: ChangeRequest
}>()

const { flagVersionQuery } = useFlags()
const { segmentsQuery, segmentFlagsQuery } = useSegments()

const type = request.type
const change = computed(() => request.change)
const environmentId = request.environment_id ?? 0
const flagId = request.change.flag_id ?? 0
const comparesVersions = type === 'FLAG_UPDATE' || type === 'FLAG_RESTORE'

const { data: from, error: fromError, refetch: refetchFrom } = useQuery(() => ({
  ...flagVersionQuery(project.key, environmentId, flagId, change.value.version ?? 0),
  enabled: comparesVersions
}))
const { data: restored, error: restoredError, refetch: refetchRestored } = useQuery(() => ({
  ...flagVersionQuery(project.key, environmentId, flagId, change.value.restore_version ?? 0),
  enabled: type === 'FLAG_RESTORE'
}))
const { data: segments } = useQuery(() => ({ ...segmentsQuery(project.key), enabled: type === 'SEGMENT_UPDATE' }))
const segment = computed(() => segments.value?.find(candidate => candidate.id === change.value.segment_id))
const segmentFlags = type === 'SEGMENT_UPDATE' ? segmentFlagsQuery(project.key, request.change.segment_id ?? 0) : undefined

const pending = computed(() => request.status === 'PENDING')
const segmentStale = computed(() => !!segment.value && segment.value.version !== change.value.version)
const comparesSegment = computed(() => pending.value && !!segment.value && !segmentStale.value)

const versionError = computed(() => fromError.value ?? restoredError.value)
const loading = computed(() => {
  if (comparesVersions) {
    return !from.value || (type === 'FLAG_RESTORE' && !restored.value)
  }
  return type === 'SEGMENT_UPDATE' && !segments.value
})

const comparisons = computed<FlagComparison[]>(() => {
  switch (type) {
    case 'FLAG_UPDATE':
      return from.value ? compareFlagSnapshots(from.value.version, proposedSnapshot(change.value)) : []
    case 'FLAG_RESTORE':
      return from.value && restored.value ? compareFlagSnapshots(from.value.version, restored.value.version) : []
    case 'FLAG_PATCH':
      return comparePatch(change.value)
    case 'SEGMENT_UPDATE':
      return comparesSegment.value ? compareSegment(segment.value!, change.value) : []
    default:
      return []
  }
})
const changed = computed(() => comparisons.value.filter(comparison => comparison.status !== 'unchanged'))
const unchanged = computed(() => comparisons.value.filter(comparison => comparison.status === 'unchanged'))
const showUnchanged = ref(false)

const labels = computed(() => {
  switch (type) {
    case 'FLAG_RESTORE':
      return { before: `Version ${change.value.version}`, after: `Version ${change.value.restore_version}` }
    case 'FLAG_PATCH':
      return { before: 'When requested', after: 'Requested' }
    case 'SEGMENT_UPDATE':
      return { before: 'Now', after: 'Requested' }
    default:
      return { before: `Version ${change.value.version}`, after: 'Requested' }
  }
})

const summary = computed(() => {
  const count = changed.value.length
  if (type === 'FLAG_RESTORE') {
    return count ? `${count} ${count === 1 ? 'change' : 'changes'} from version ${change.value.version}` : `Same as version ${change.value.version}`
  }
  if (type === 'FLAG_UPDATE') {
    return count ? `${count} ${count === 1 ? 'change' : 'changes'} from version ${change.value.version}` : `No changes from version ${change.value.version}`
  }
  return ''
})

const requestedSegment = computed<FlagComparison[]>(() => [
  textComparison('name', 'Name', null, change.value.name ?? null),
  textComparison('description', 'Description', null, change.value.description ?? null),
  textComparison('expression', 'Rule', null, change.value.expression ?? null, 'expression')
])

const created = computed(() => type === 'FLAG_CREATE' ? describeCreate(change.value) : [])

const listedFlags = computed(() => {
  if (type === 'FLAG_DELETE') {
    return [{ id: change.value.flag_id, key: change.value.key ?? request.target_name }]
  }
  return type === 'FLAG_ARCHIVE' || type === 'FLAG_UNARCHIVE' ? change.value.flags ?? [] : []
})

const listedVerb = computed(() => {
  if (type === 'FLAG_DELETE') {
    return `Deletes the flag from ${environment?.name ?? 'its environment'}. This can't be undone.`
  }
  return type === 'FLAG_ARCHIVE'
    ? 'Archives these flags. Only flags that are off can be archived.'
    : 'Unarchives these flags, so they can be changed again.'
})

const source = computed(() => environments.find(candidate => candidate.id === change.value.source_environment_id))

function flagLocation(id?: number) {
  return id && environment ? { path: `/projects/${project.key}/flags/${id}`, query: { environment: environment.key } } : undefined
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <template v-if="comparesVersions || type === 'SEGMENT_UPDATE'">
      <UAlert
        v-if="versionError"
        title="Couldn't load the flag's versions"
        color="error"
        variant="subtle"
        :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => { refetchFrom(); refetchRestored() } }]"
      />

      <div
        v-else-if="loading"
        class="flex justify-center py-6"
      >
        <UIcon
          name="i-lucide-loader-circle"
          class="size-5 animate-spin text-muted"
        />
      </div>
    </template>

    <template v-if="type === 'SEGMENT_UPDATE' && segments">
      <UAlert
        v-if="pending && !segment"
        title="The segment no longer exists"
        description="Approving this request will fail. Close it instead."
        color="warning"
        variant="subtle"
      />
      <UAlert
        v-else-if="pending && segmentStale"
        :title="`${request.target_name} changed since this request was raised`"
        description="Approving it will fail. Close it, and raise a new one from the segment's latest version."
        color="warning"
        variant="subtle"
      />

      <template v-if="!comparesSegment">
        <FlagVersionChange
          v-for="comparison in requestedSegment"
          :key="comparison.key"
          :comparison="comparison"
          single
        />
      </template>
    </template>

    <template v-if="comparisons.length">
      <p
        v-if="summary"
        class="text-sm text-muted"
      >
        {{ summary }}
      </p>

      <FlagVersionChange
        v-for="comparison in changed"
        :key="comparison.key"
        :comparison="comparison"
        :before-label="labels.before"
        :after-label="labels.after"
        :absent="{ before: `Not in ${labels.before.toLowerCase()}`, after: 'Removed' }"
      />

      <div v-if="unchanged.length">
        <UButton
          :label="showUnchanged ? 'Hide unchanged fields' : `Show ${unchanged.length} unchanged ${unchanged.length === 1 ? 'field' : 'fields'}`"
          :trailing-icon="showUnchanged ? 'i-lucide-chevron-up' : 'i-lucide-chevron-down'"
          color="neutral"
          variant="link"
          size="sm"
          class="p-0"
          @click="showUnchanged = !showUnchanged"
        />
      </div>

      <template v-if="showUnchanged">
        <FlagVersionChange
          v-for="comparison in unchanged"
          :key="comparison.key"
          :comparison="comparison"
          single
        />
      </template>
    </template>

    <template v-if="type === 'FLAG_CREATE'">
      <p class="text-sm text-muted">
        Creates the flag in {{ environment?.name ?? 'its environment' }}, turned off.
      </p>
      <FlagVersionChange
        v-for="comparison in created"
        :key="comparison.key"
        :comparison="comparison"
        single
      />
    </template>

    <template v-if="listedFlags.length">
      <p class="text-sm text-muted">
        {{ listedVerb }}
      </p>
      <ul class="divide-y divide-default overflow-hidden rounded-md border border-default">
        <li
          v-for="item in listedFlags"
          :key="item.key"
          class="px-3 py-2"
        >
          <ULink
            v-if="flagLocation(item.id)"
            :to="flagLocation(item.id)"
            class="font-mono text-highlighted hover:underline"
          >
            {{ item.key }}
          </ULink>
          <span
            v-else
            class="font-mono text-highlighted"
          >{{ item.key }}</span>
        </li>
      </ul>
    </template>

    <template v-if="type === 'FLAG_PROMOTE'">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <p class="text-sm text-muted">
          Copies these flags from {{ source?.name ?? 'another environment' }}, all or none. {{ environment?.name ?? 'The environment' }} keeps each flag's on/off switch.
        </p>
        <UButton
          v-if="source && environment"
          :label="`Compare ${source.name} with ${environment.name}`"
          trailing-icon="i-lucide-arrow-right"
          color="neutral"
          variant="link"
          size="sm"
          class="p-0"
          :to="{ path: `/projects/${project.key}/environments/compare`, query: { from: source.key, to: environment.key } }"
        />
      </div>
      <ul class="divide-y divide-default overflow-hidden rounded-md border border-default">
        <li
          v-for="item in change.flags ?? []"
          :key="item.key"
          class="flex items-center justify-between gap-3 px-3 py-2"
        >
          <span class="truncate font-mono text-highlighted">{{ item.key }}</span>
          <span class="shrink-0 text-xs text-muted">
            {{ item.target_version ? `Version ${item.version} from ${source?.name ?? 'the source'}` : 'Creates the flag' }}
          </span>
        </li>
      </ul>
    </template>

    <div
      v-if="segmentFlags"
      class="flex flex-col gap-1.5"
    >
      <p class="text-sm font-semibold text-highlighted">
        Used by
      </p>
      <FlagUsage
        :project-key="project.key"
        :query="segmentFlags"
      />
    </div>
  </div>
</template>
