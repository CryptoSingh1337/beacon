<script setup lang="ts">
import type { DropdownMenuItem, TabsItem } from '@nuxt/ui'
import { LazyConfirmModal, LazyFlagTagsModal } from '#components'

definePageMeta({
  validate: route => /^\d+$/.test(String(route.params.flagId))
})

const { project } = defineProps<{
  project: Project
}>()

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyFailure, notifyChangeRequest } = useNotify()
const { environmentsQuery } = useEnvironments()
const { flagQuery, patchFlag, archiveFlags, unarchiveFlags, deleteFlag } = useFlags()
const { pendingChangeRequestsQuery } = useChangeRequests()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const confirmModal = overlay.create(LazyConfirmModal)
const tagsModal = overlay.create(LazyFlagTagsModal)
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
const archived = computed(() => !!flag.value?.archived_at)
const editable = computed(() => canUpdate.value && !archived.value)

const actions = computed(() => {
  const groups: DropdownMenuItem[][] = []
  if (editable.value) {
    groups.push([
      { label: 'Edit tags', icon: 'i-lucide-tags', onSelect: openTagsModal },
      { label: 'Archive', icon: 'i-lucide-archive', onSelect: confirmArchive }
    ])
  } else if (canUpdate.value) {
    groups.push([{ label: 'Unarchive', icon: 'i-lucide-archive-restore', onSelect: () => unarchive() }])
  }
  if (canDelete.value) {
    groups.push([{ label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: confirmDeleteFlag }])
  }
  return groups
})

const { data: pendingRequests } = useQuery(() => ({
  ...pendingChangeRequestsQuery(project.key, environment.id),
  enabled: environment.protected
}))
const flagRequests = computed(() => flag.value ? (pendingRequests.value ?? []).filter(request => changeRequestTouchesFlag(request, flag.value!)) : [])
const changeRequestsPath = `/projects/${project.key}/change-requests`
const waitsForApproval = environment.protected ? ` ${environment.name} is protected, so this waits for approval.` : ''

function raised(request: ChangeRequest) {
  notifyChangeRequest(project.key, request)
  return queryCache.invalidateQueries({ key: changeRequestsKey(project.key) })
}

const { mutate: toggle, isLoading: toggling } = useMutation({
  mutation: (enabled: boolean) => patchFlag(project.key, environment.id, flagId, { enabled }),
  onSuccess: (updated) => {
    if (isChangeRequest(updated)) {
      return raised(updated)
    }
    notifySuccess(updated.enabled ? 'Flag enabled' : 'Flag disabled')
    return queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
  },
  onError: (error) => {
    notifyFailure(error)
    return queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
  }
})

const { mutate: archive } = useMutation({
  mutation: () => archiveFlags(project.key, environment.id, { flag_ids: [flagId] }),
  onSuccess: (result) => {
    if (isChangeRequest(result)) {
      return raised(result)
    }
    notifySuccess('Flag archived')
    return queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
  },
  onError: notifyFailure
})

const { mutate: unarchive, isLoading: unarchiving } = useMutation({
  mutation: () => unarchiveFlags(project.key, environment.id, { flag_ids: [flagId] }),
  onSuccess: (result) => {
    if (isChangeRequest(result)) {
      return raised(result)
    }
    notifySuccess('Flag unarchived')
    return queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
  },
  onError: notifyFailure
})

const { mutate: remove } = useMutation({
  mutation: () => deleteFlag(project.key, environment.id, flagId),
  onSuccess: async (result) => {
    if (isChangeRequest(result)) {
      return raised(result)
    }
    notifySuccess('Flag deleted')
    await Promise.all([
      queryCache.invalidateQueries({ key: flagListsKey(project.key, environment.id) }),
      queryCache.invalidateQueries({ key: flagTagsKey(project.key, environment.id) })
    ])
    await navigateTo({ path: `/projects/${project.key}/flags`, query: { environment: environment.key } })
  },
  onError: notifyFailure
})

function openTagsModal() {
  if (flag.value) {
    tagsModal.open({ project, environment, flag: flag.value })
  }
}

async function confirmArchive() {
  const confirmed = await confirmModal.open({
    title: `Archive ${flag.value?.name}?`,
    description: `It leaves the list and can't be changed until it's unarchived. Its history is kept. Only a flag that's off can be archived.${waitsForApproval}`,
    confirmLabel: 'Archive flag',
    confirmColor: 'primary'
  })
  if (confirmed) {
    archive()
  }
}

async function confirmDeleteFlag() {
  const confirmed = await confirmModal.open({
    title: `Delete ${flag.value?.name}?`,
    description: `It's removed from ${environment.name}. This can't be undone.${waitsForApproval}`,
    confirmLabel: 'Delete flag'
  })
  if (confirmed) {
    remove()
  }
}
</script>

<template>
  <UDashboardPanel
    v-if="flag"
    :ui="{ body: 'overflow-hidden' }"
  >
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
          <div class="ml-auto flex max-w-full flex-wrap items-center gap-2">
            <UBadge
              :label="environment.name"
              icon="i-lucide-layers"
              variant="outline"
            />
            <EnvironmentProtectedBadge v-if="environment.protected" />
            <UBadge
              :label="flagTypeLabel(flag.type)"
              variant="outline"
            />
            <UBadge
              :label="flagLifetimeLabel(flag)"
              variant="outline"
            />
            <BadgeSummary
              v-if="flag.tags.length"
              :items="flag.tags.map(tag => ({ key: tag, label: tag }))"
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
              :disabled="!editable"
              :loading="toggling"
              @update:model-value="toggle"
            />
            <FlagSchedule
              :flag="flag"
              class="text-xs"
            />
          </div>

          <UDropdownMenu
            v-if="actions.length"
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
      <PanelSection v-if="archived">
        <UAlert
          title="This flag is archived"
          description="It's off and can't be changed until it's unarchived."
          icon="i-lucide-archive"
          color="neutral"
          variant="subtle"
          :actions="canUpdate ? [{ label: 'Unarchive', color: 'neutral', variant: 'outline', loading: unarchiving, onClick: () => unarchive() }] : []"
        />
      </PanelSection>

      <PanelSection v-if="flagRequests.length">
        <UAlert
          :title="flagRequests.length === 1 ? 'A change to this flag is waiting for approval' : `${flagRequests.length} changes to this flag are waiting for approval`"
          :description="`${environment.name} is protected, so changes apply once someone approves them.`"
          icon="i-lucide-git-pull-request-arrow"
          color="warning"
          variant="subtle"
          :actions="[flagRequests.length === 1
            ? { label: 'View request', color: 'warning', variant: 'outline', to: { path: changeRequestsPath, query: { request: String(flagRequests[0]!.id) } } }
            : { label: 'View requests', color: 'warning', variant: 'outline', to: changeRequestsPath }]"
        />
      </PanelSection>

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
            :readonly="!editable"
          />
        </template>

        <template #history>
          <FlagHistory
            v-if="tab === 'history'"
            :project="project"
            :environment="environment"
            :flag="flag"
            :can-restore="editable"
          />
        </template>
      </UTabs>
    </template>
  </UDashboardPanel>
</template>
