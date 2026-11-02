<script setup lang="ts">
import type { DropdownMenuItem, TabsItem } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

definePageMeta({
  validate: route => /^\d+$/.test(String(route.params.flagId))
})

const { project } = defineProps<{
  project: Project
}>()

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyFailure } = useNotify()
const { environmentsQuery } = useEnvironments()
const { flagQuery, toggleFlag, deleteFlag } = useFlags()
const access = useProjectAccess()
const queryCache = useQueryCache()
const confirmModal = useOverlay().create(LazyConfirmModal)
const { data: environments } = useQuery(environmentsQuery(project.key))

const found = environments.value?.find(candidate => candidate.key === route.query.environment)
if (!found) {
  throw createError({ status: 404, statusText: 'Flag not found', fatal: true })
}
const environment: Environment = found
if (!access.can(project, 'environment:read', environment.key)) {
  throw createError({ status: 403, statusText: `You can't see the flags in ${environment.name}`, fatal: true })
}

const flagId = Number(route.params.flagId)
const { data: flag, error, isPending, refresh } = useQuery(flagQuery(project.key, environment.id, flagId))
if (isPending.value) {
  await refresh()
  if (error.value) {
    throw createError({ status: error.value.status, statusText: 'Could not load the flag', fatal: true })
  }
}

useSeoMeta({ title: () => `${flag.value?.name ?? 'Flag'} · Flags · ${project.name}` })

const tabs = [
  { label: 'Settings', icon: 'i-lucide-sliders-horizontal', value: 'settings', slot: 'settings' as const },
  { label: 'History', icon: 'i-lucide-history', value: 'history', slot: 'history' as const }
] satisfies TabsItem[]

const tab = computed({
  get: () => tabs.find(candidate => candidate.value === route.query.tab)?.value ?? 'settings',
  set: (value: string | number) => router.replace({ query: { ...route.query, tab: String(value), version: undefined } })
})

const testing = ref(false)
const canUpdate = computed(() => access.can(project, 'flag:update', environment.key))
const canDelete = computed(() => access.can(project, 'flag:delete', environment.key))

const actions: DropdownMenuItem[] = [
  { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: confirmDeleteFlag }
]

const { mutate: toggle, isLoading: toggling } = useMutation({
  mutation: (enabled: boolean) => toggleFlag(project.key, environment.id, flagId, { enabled }),
  onSuccess: (updated) => {
    notifySuccess(updated.enabled ? 'Flag enabled' : 'Flag disabled')
    return queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
  },
  onError: (error) => {
    notifyFailure(error)
    return queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
  }
})

const { mutate: remove } = useMutation({
  mutation: () => deleteFlag(project.key, environment.id, flagId),
  onSuccess: async () => {
    notifySuccess('Flag deleted')
    await queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id), exact: true })
    await navigateTo({ path: `/projects/${project.key}/flags`, query: { environment: environment.key } })
  },
  onError: notifyFailure
})

async function confirmDeleteFlag() {
  const confirmed = await confirmModal.open({
    title: `Delete ${flag.value?.name}?`,
    description: `It's removed from ${environment.name}. This can't be undone.`,
    confirmLabel: 'Delete flag'
  })
  if (confirmed) {
    remove()
  }
}
</script>

<template>
  <UDashboardPanel v-if="flag">
    <template #header>
      <UPageHeader
        :title="flag.name"
        :description="flag.description ?? undefined"
      >
        <template #headline>
          <ULink
            :to="{ path: `/projects/${project.key}/flags`, query: { environment: environment.key } }"
            class="me-1 inline-flex items-center gap-1"
          >
            <UIcon
              name="i-lucide-arrow-left"
              class="size-3.5"
            />
            Flags
          </ULink>
          <div class="flex items-center ml-auto gap-2">
            <UBadge
              :label="environment.name"
              icon="i-lucide-layers"
              variant="outline"
            />
            <UBadge
              :label="flagTypeLabel(flag.type)"
              variant="outline"
            />
            <CopyableKey :value="flag.key" />
          </div>
        </template>

        <template #links>
          <UButton
            label="Test"
            icon="i-lucide-flask-conical"
            color="neutral"
            variant="outline"
            class="xl:hidden"
            @click="testing = true"
          />

          <div class="flex flex-col items-end gap-1">
            <USwitch
              :model-value="flag.enabled"
              label="Enabled"
              :disabled="!canUpdate"
              :loading="toggling"
              @update:model-value="toggle"
            />
            <FlagSchedule
              :flag="flag"
              class="text-xs"
            />
          </div>

          <UDropdownMenu
            v-if="canDelete"
            :items="actions"
            :content="{ align: 'end' }"
          >
            <UButton
              icon="i-lucide-ellipsis"
              :aria-label="`Actions for ${flag.name}`"
              color="neutral"
              variant="ghost"
            />
          </UDropdownMenu>
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <UTabs
        v-model="tab"
        :items="tabs"
        variant="link"
        :unmount-on-hide="false"
        :ui="{ leadingIcon: 'max-sm:hidden' }"
      >
        <template #settings>
          <FlagForm
            v-model:testing="testing"
            :project="project"
            :environment="environment"
            :flag="flag"
            :readonly="!canUpdate"
          />
        </template>

        <template #history>
          <FlagHistory
            v-if="tab === 'history'"
            :project="project"
            :environment="environment"
            :flag="flag"
            :can-restore="canUpdate"
          />
        </template>
      </UTabs>
    </template>
  </UDashboardPanel>
</template>
