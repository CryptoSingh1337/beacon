<script setup lang="ts">
const { project, environment, flag, version, initial, canRestore, restoring } = defineProps<{
  project: Project
  environment: Environment
  flag: Flag
  version: number
  initial?: { version: FlagVersion, previous: FlagVersion | null }
  canRestore: boolean
  restoring?: boolean
}>()

const emit = defineEmits<{
  restore: [version: FlagVersion]
}>()

const { flagVersionQuery } = useFlags()
const { data, error, refetch } = useQuery(() => ({ ...flagVersionQuery(project.key, environment.id, flag.id, version), initialData: () => initial }))

const chosen = ref<'previous' | 'current'>('previous')
const showUnchanged = ref(false)

watch(() => version, () => {
  chosen.value = 'previous'
  showUnchanged.value = false
})

const isCurrent = computed(() => version === flag.version)
const restorable = computed(() => !isCurrent.value && canRestore)
const selected = computed(() => data.value?.version)
const previous = computed(() => data.value?.previous ?? null)

const compareItems = computed(() => [
  ...(previous.value ? [{ label: `Version ${previous.value.version}`, value: 'previous' as const, snapshot: previous.value }] : []),
  ...(isCurrent.value ? [] : [{ label: `Current, version ${flag.version}`, value: 'current' as const, snapshot: flag }])
])

const base = computed(() => compareItems.value.find(item => item.value === chosen.value) ?? compareItems.value[0])

const comparisons = computed(() => selected.value ? compareFlagSnapshots(base.value?.snapshot ?? selected.value, selected.value) : [])
const changed = computed(() => comparisons.value.filter(comparison => comparison.status !== 'unchanged'))
const unchanged = computed(() => comparisons.value.filter(comparison => comparison.status === 'unchanged'))
const sameAsCurrent = computed(() => !!selected.value && sameFlagSnapshots(flag, selected.value))

const summary = computed(() => {
  const count = changed.value.length
  if (base.value?.value === 'current') {
    return count ? `${count} ${count === 1 ? 'difference' : 'differences'} from the current version` : 'Same as the current version'
  }
  return count ? `${count} ${count === 1 ? 'change' : 'changes'} from version ${previous.value?.version}` : `No changes from version ${previous.value?.version}`
})

const origin = computed(() => version === 1 ? 'Version 1 created the flag.' : 'History starts here. Earlier changes weren\'t recorded.')
</script>

<template>
  <PanelSection flush>
    <template #header>
      <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
        <h2 class="text-sm font-semibold text-highlighted">
          Version {{ version }}
        </h2>
        <UBadge
          v-if="isCurrent"
          label="Current"
          variant="outline"
        />
        <p
          v-if="selected"
          class="text-sm text-muted"
        >
          {{ selected.created_by }} ·
          <NuxtTime
            :datetime="selected.created_at"
            date-style="medium"
            time-style="short"
          />
        </p>
      </div>
    </template>

    <template
      v-if="compareItems.length > 1"
      #actions
    >
      <label class="flex items-center gap-2 text-xs text-muted">
        Compare with
        <USelect
          v-model="chosen"
          :items="compareItems"
          size="xs"
          class="w-40"
        />
      </label>
    </template>

    <div class="flex flex-col gap-5 px-4 pt-2 pb-5 sm:px-6">
      <UAlert
        v-if="error && !selected"
        :title="`Couldn't load version ${version}`"
        color="error"
        variant="subtle"
        :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
      />

      <div
        v-else-if="!selected"
        class="flex justify-center py-6"
      >
        <UIcon
          name="i-lucide-loader-circle"
          class="size-5 animate-spin text-muted"
        />
      </div>

      <template v-else>
        <p
          v-if="!previous"
          class="text-sm text-muted"
        >
          {{ origin }}
        </p>

        <template v-if="base">
          <p class="text-sm text-muted">
            {{ summary }}
          </p>

          <FlagVersionChange
            v-for="comparison in changed"
            :key="comparison.key"
            :comparison="comparison"
            :before-label="base.label"
            :after-label="`Version ${version}`"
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
        </template>

        <template v-if="!base || showUnchanged">
          <FlagVersionChange
            v-for="comparison in unchanged"
            :key="comparison.key"
            :comparison="comparison"
            single
          />
        </template>
      </template>
    </div>

    <div class="sticky bottom-0 z-10 -mt-px flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-y border-default bg-default px-4 py-3 sm:px-6">
      <div class="flex min-w-0 flex-1 basis-64 flex-col gap-1 text-xs text-muted">
        <p>
          Turning the flag on or off doesn't create a version.
        </p>
        <p v-if="restorable && sameAsCurrent">
          Same as the current version, so there's nothing to restore.
        </p>
        <p
          v-else-if="!isCurrent && !canRestore"
          class="flex items-start gap-1.5"
        >
          <UIcon
            name="i-lucide-lock"
            class="mt-px size-3.5 shrink-0"
          />
          Restoring a version needs permission to edit this flag.
        </p>
      </div>

      <UButton
        v-if="restorable"
        :label="`Restore version ${version}`"
        icon="i-lucide-history"
        :disabled="!selected || sameAsCurrent"
        :loading="restoring"
        class="ms-auto"
        @click="selected && emit('restore', selected)"
      />
    </div>
  </PanelSection>
</template>
