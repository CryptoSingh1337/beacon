<script setup lang="ts">
import { useMediaQuery } from '@vueuse/core'

definePageMeta({
  refreshKey: ['change-requests']
})

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Change requests · ${project.name}` })

const route = useRoute()
const router = useRouter()
const { environmentsQuery } = useEnvironments()
const { changeRequestsQuery } = useChangeRequests()
const access = useProjectAccess()
const wide = useMediaQuery('(min-width: 80rem)')
const { data: environments } = useQuery(environmentsQuery(project.key))

const status = computed(() => changeRequestStatusItems.find(item => item.value.toLowerCase() === route.query.status)?.value ?? 'PENDING')

const view = computed({
  get: () => status.value,
  set: (value: string | number) => router.replace({ query: { ...route.query, status: value === 'PENDING' ? undefined : String(value).toLowerCase(), request: undefined } })
})

const { data, isPending, isLoading, refresh, hasNextPage, loadNextPage } = useInfiniteQuery(() => changeRequestsQuery(project.key, status.value))
const requests = computed(() => data.value?.pages.flatMap(page => page.items) ?? [])
if (isPending.value) {
  const { error } = await refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the change requests', fatal: true })
  }
}

const requestedId = computed(() => {
  const requested = Number(route.query.request)
  return Number.isInteger(requested) && requested > 0 ? requested : undefined
})
const selectedId = computed(() => requestedId.value ?? requests.value[0]?.id)
const selectedRequest = computed(() => requests.value.find(request => request.id === selectedId.value))

const detailOpen = ref(!!requestedId.value)

function select(request: ChangeRequest) {
  router.replace({ query: { ...route.query, request: String(request.id) } })
  detailOpen.value = true
}

function environmentName(request: ChangeRequest) {
  if (request.environment_id === null) {
    return 'Segment'
  }
  return environments.value?.find(environment => environment.id === request.environment_id)?.name ?? 'Deleted environment'
}

function resolution(request: ChangeRequest) {
  if (!request.updated_by) {
    return ''
  }
  return request.status === 'APPLIED' ? ` · Approved by ${request.updated_by.name}` : ` · Closed by ${request.updated_by.name}`
}

const protectedCount = computed(() => environments.value?.filter(environment => environment.protected).length ?? 0)
const isOwner = computed(() => access.owner(project.id))

const empty = computed(() => {
  if (status.value === 'PENDING' && !protectedCount.value) {
    return {
      title: 'No environment is protected',
      description: isOwner.value
        ? 'Protect an environment, and changes to its flags wait here until someone approves them.'
        : 'An owner can protect an environment, so changes to its flags wait here until someone approves them.',
      actions: isOwner.value ? [{ label: 'Open environments', variant: 'link' as const, to: `/projects/${project.key}/environments` }] : []
    }
  }
  const titles: Record<ChangeRequestStatus, string> = {
    PENDING: 'Nothing is waiting for approval',
    APPLIED: 'No applied requests',
    CLOSED: 'No closed requests'
  }
  const descriptions: Record<ChangeRequestStatus, string> = {
    PENDING: 'Changes to protected environments wait here until someone approves them.',
    APPLIED: 'Requests show up here once someone approves them.',
    CLOSED: 'Requests show up here once someone closes them.'
  }
  return { title: titles[status.value], description: descriptions[status.value], actions: [] }
})
</script>

<template>
  <UDashboardPanel :ui="{ body: 'overflow-hidden' }">
    <template #header>
      <UPageHeader
        title="Change requests"
        description="Changes to protected environments wait here until someone approves them."
      />
    </template>

    <template #body>
      <div class="flex min-h-0 flex-1 flex-col xl:flex-row">
        <PanelSection
          title="Requests"
          scroll
          :fill="!requests.length"
          class="min-w-0 xl:max-h-full xl:flex-[2]"
          :class="{ 'xl:self-start': requests.length }"
        >
          <template #actions>
            <UTabs
              v-model="view"
              :items="changeRequestStatusItems"
              :content="false"
              variant="pill"
              color="neutral"
              size="xs"
            />
          </template>

          <ul
            v-if="requests.length"
            class="divide-y divide-default border-t border-default"
          >
            <li
              v-for="request in requests"
              :key="request.id"
            >
              <button
                type="button"
                class="relative flex w-full items-start gap-3 px-4 py-2.5 text-start hover:bg-muted sm:px-6"
                :class="{ 'bg-selected after:absolute after:inset-y-0 after:start-0 after:w-0.5 after:bg-primary hover:bg-selected': request.id === selectedId }"
                :aria-current="request.id === selectedId ? 'true' : undefined"
                @click="select(request)"
              >
                <UAvatar
                  :src="request.created_by.image"
                  :alt="request.created_by.name"
                  size="xs"
                  class="mt-0.5"
                />
                <span class="flex min-w-0 flex-1 flex-col">
                  <span class="flex items-center gap-2">
                    <ChangeRequestTitle
                      :title="changeRequestTitle(request, environments ?? [])"
                      class="truncate font-semibold text-highlighted"
                    />
                    <NuxtTime
                      :datetime="request.created_at"
                      date-style="medium"
                      time-style="short"
                      class="ms-auto shrink-0 text-xs text-muted"
                    />
                  </span>
                  <span class="truncate text-xs text-muted">
                    {{ environmentName(request) }} · {{ request.created_by.name }}{{ resolution(request) }}
                  </span>
                </span>
              </button>
            </li>
          </ul>

          <UEmpty
            v-else
            :title="empty.title"
            :description="empty.description"
            :actions="empty.actions"
          />

          <ListMore
            :has-next-page="hasNextPage"
            :loading="isLoading"
            @load="loadNextPage()"
          />
        </PanelSection>

        <template v-if="selectedId">
          <ChangeRequestDetail
            :key="selectedId"
            :project="project"
            :environments="environments ?? []"
            :request-id="selectedId"
            :initial="selectedRequest"
            class="max-xl:hidden xl:max-h-full xl:min-w-0 xl:flex-[3] xl:self-start xl:overflow-y-auto xl:border-s xl:border-default"
          />

          <USlideover
            :open="detailOpen && !wide"
            title="Change request"
            :ui="{ content: 'sm:max-w-2xl', body: 'p-0 sm:p-0' }"
            @update:open="detailOpen = $event"
          >
            <template #body>
              <ChangeRequestDetail
                :key="selectedId"
                :project="project"
                :environments="environments ?? []"
                :request-id="selectedId"
                :initial="selectedRequest"
                class="text-sm"
              />
            </template>
          </USlideover>
        </template>
      </div>
    </template>
  </UDashboardPanel>
</template>
