<script setup lang="ts">
import { LazyConfirmModal } from '#components'

const { project, environments, requestId, initial } = defineProps<{
  project: Project
  environments: Environment[]
  requestId: number
  initial?: ChangeRequest
}>()

const { user } = useUserSession()
const access = useProjectAccess()
const queryCache = useQueryCache()
const { notifySuccess, notifyFailure } = useNotify()
const { changeRequestQuery, approveChangeRequest, closeChangeRequest } = useChangeRequests()
const confirmModal = useOverlay().create(LazyConfirmModal)

const { data: request, error, refetch } = useQuery(() => ({ ...changeRequestQuery(project.key, requestId), initialData: () => initial }))

const environment = computed(() => environments.find(candidate => candidate.id === request.value?.environment_id) ?? null)
const title = computed(() => request.value ? changeRequestTitle(request.value, environments) : null)
const pending = computed(() => request.value?.status === 'PENDING')
const isAuthor = computed(() => !!request.value && request.value.created_by.user_id === user.value?.id)

const mayApprove = computed(() => {
  if (!request.value) {
    return false
  }
  if (request.value.environment_id !== null) {
    return !!environment.value && access.can(project, 'change_request:approve', environment.value.key)
  }
  const protectedEnvironments = environments.filter(candidate => candidate.protected)
  if (!protectedEnvironments.length) {
    return access.can(project, 'segment:manage')
  }
  return protectedEnvironments.every(candidate => access.can(project, 'change_request:approve', candidate.key))
})
const ownRequest = computed(() => isAuthor.value && !access.owner(project.id))
const canApprove = computed(() => mayApprove.value && !ownRequest.value)
const canClose = computed(() => isAuthor.value || mayApprove.value)

const approveNote = computed(() => {
  if (mayApprove.value && ownRequest.value) {
    return 'You can\'t approve your own request.'
  }
  if (environment.value) {
    return `Only someone who can approve changes in ${environment.value.name} can approve this.`
  }
  return 'Only someone who can approve changes in every protected environment can approve this.'
})

const staleNote = computed(() => {
  if (!request.value || !title.value) {
    return ''
  }
  if (request.value.type === 'FLAG_CREATE') {
    return `If someone creates ${title.value.target} first, this request can't apply and has to be raised again.`
  }
  if (isFlagCount(title.value.target)) {
    return 'If any of these flags changes before approval, this request can\'t apply and has to be raised again.'
  }
  return `If ${title.value.target} changes before approval, this request can't apply and has to be raised again.`
})

const statusColor = computed(() => {
  if (request.value?.status === 'APPLIED') {
    return 'success' as const
  }
  return request.value?.status === 'PENDING' ? 'warning' as const : 'neutral' as const
})

async function refreshAfter(resolved: ChangeRequest) {
  const keys: (string | number)[][] = [changeRequestsKey(project.key)]
  if (resolved.status === 'APPLIED') {
    if (resolved.environment_id === null) {
      keys.push(segmentsKey(project.key))
    } else {
      keys.push(flagsKey(project.key, resolved.environment_id), environmentFlagVersionsKey(project.key, resolved.environment_id))
    }
  }
  await Promise.all(keys.map(key => queryCache.invalidateQueries({ key })))
}

const { mutate: approve, isLoading: approving } = useMutation({
  mutation: () => approveChangeRequest(project.key, requestId),
  onSuccess: (applied) => {
    notifySuccess('Change applied')
    return refreshAfter(applied)
  },
  onError: (failure) => {
    notifyFailure(failure)
    return queryCache.invalidateQueries({ key: changeRequestsKey(project.key) })
  }
})

const { mutate: close, isLoading: closing } = useMutation({
  mutation: () => closeChangeRequest(project.key, requestId),
  onSuccess: (closed) => {
    notifySuccess('Request closed')
    return refreshAfter(closed)
  },
  onError: (failure) => {
    notifyFailure(failure)
    return queryCache.invalidateQueries({ key: changeRequestsKey(project.key) })
  }
})

async function confirmClose() {
  const confirmed = await confirmModal.open({
    title: 'Close this request?',
    description: 'Nothing in it is applied, and it can\'t be reopened.',
    confirmLabel: 'Close request'
  })
  if (confirmed) {
    close()
  }
}
</script>

<template>
  <PanelSection flush>
    <template #header>
      <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
        <h2 class="text-sm font-semibold text-highlighted">
          <ChangeRequestTitle
            v-if="title"
            :title="title"
          />
          <template v-else>
            Change request
          </template>
        </h2>
        <UBadge
          v-if="request"
          :label="changeRequestStatusLabel(request.status)"
          :color="statusColor"
          class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
        />
      </div>
    </template>

    <div class="flex flex-col gap-5 px-4 pt-2 pb-5 sm:px-6">
      <UAlert
        v-if="error && !request"
        :title="error.status === 404 ? 'This request doesn\'t exist, or you can\'t see it' : 'Couldn\'t load the request'"
        color="error"
        variant="subtle"
        :actions="error.status === 404 ? [] : [{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
      />

      <div
        v-else-if="!request"
        class="flex justify-center py-6"
      >
        <UIcon
          name="i-lucide-loader-circle"
          class="size-5 animate-spin text-muted"
        />
      </div>

      <template v-else>
        <dl class="grid gap-4 text-sm sm:grid-cols-2">
          <div>
            <dt class="font-medium text-default">
              Environment
            </dt>
            <dd class="mt-1 text-highlighted">
              {{ environment?.name ?? (request.environment_id === null ? 'Every protected environment using the segment' : 'Deleted environment') }}
            </dd>
          </div>
          <div>
            <dt class="font-medium text-default">
              Requested by
            </dt>
            <dd class="mt-1 text-highlighted">
              {{ request.created_by.name }} ·
              <NuxtTime
                :datetime="request.created_at"
                date-style="medium"
                time-style="short"
              />
            </dd>
          </div>
          <div v-if="request.updated_by && request.updated_at">
            <dt class="font-medium text-default">
              {{ request.status === 'APPLIED' ? 'Approved by' : 'Closed by' }}
            </dt>
            <dd class="mt-1 text-highlighted">
              {{ request.updated_by.name }} ·
              <NuxtTime
                :datetime="request.updated_at"
                date-style="medium"
                time-style="short"
              />
            </dd>
          </div>
        </dl>

        <ChangeRequestChanges
          :project="project"
          :environment="environment"
          :environments="environments"
          :request="request"
        />
      </template>
    </div>

    <div
      v-if="request && pending"
      class="sticky bottom-0 z-10 -mt-px flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-y border-default bg-default px-4 py-3 sm:px-6"
    >
      <p class="min-w-0 flex-1 basis-64 text-xs text-muted">
        {{ staleNote }}
      </p>

      <div class="ms-auto flex flex-wrap items-center justify-end gap-2">
        <p
          v-if="!canApprove"
          class="flex items-center gap-1.5 text-xs text-muted"
        >
          <UIcon
            name="i-lucide-lock"
            class="size-3.5 shrink-0"
          />
          {{ approveNote }}
        </p>
        <UButton
          v-if="canClose"
          label="Close request"
          color="neutral"
          variant="subtle"
          :loading="closing"
          :disabled="approving"
          @click="confirmClose"
        />
        <UButton
          v-if="canApprove"
          label="Approve and apply"
          icon="i-lucide-check"
          :loading="approving"
          :disabled="closing"
          @click="approve()"
        />
      </div>
    </div>
  </PanelSection>
</template>
