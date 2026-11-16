<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'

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
const shownId = ref(requestedId.value)
watch(requestedId, (id) => {
  if (id !== undefined) {
    shownId.value = id
  }
})
const shownRequest = computed(() => requests.value.find(request => request.id === shownId.value))

function openRequest(request: ChangeRequest) {
  router.replace({ query: { ...route.query, request: String(request.id) } })
}

function setOpen(open: boolean) {
  if (!open) {
    router.replace({ query: { ...route.query, request: undefined } })
  }
}

const columns = computed<TableColumn<ChangeRequest>[]>(() => [
  { id: 'change', header: 'Change', meta: { class: { th: 'w-72' } } },
  { id: 'environment', header: 'Environment', meta: { class: { th: 'w-36' } } },
  { id: 'author', header: 'Requested by', meta: { class: { th: 'w-52' } } },
  { id: 'requested', header: 'Requested', meta: { class: { th: 'w-44 max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(status.value === 'PENDING'
    ? []
    : [
        { id: 'resolver', header: status.value === 'APPLIED' ? 'Approved by' : 'Closed by', meta: { class: { th: 'w-52 max-sm:hidden', td: 'max-sm:hidden' } } },
        { id: 'resolved', header: status.value === 'APPLIED' ? 'Approved' : 'Closed', meta: { class: { th: 'w-44 max-sm:hidden', td: 'max-sm:hidden' } } }
      ])
])

const section = useTemplateRef('section')
const rowHeight = 45
const virtualize = {
  estimateSize: rowHeight,
  initialRect: { width: 0, height: requests.value.length * rowHeight },
  getScrollElement: () => section.value?.scroller ?? null
}

function environmentName(request: ChangeRequest) {
  if (request.environment_id === null) {
    return '—'
  }
  return environments.value?.find(environment => environment.id === request.environment_id)?.name ?? 'Deleted environment'
}

const emptyStates: Record<ChangeRequestStatus, { title: string, description: string }> = {
  PENDING: { title: 'Nothing is waiting for approval', description: 'Changes to protected environments wait here until someone approves them.' },
  APPLIED: { title: 'No applied requests', description: 'Requests show up here once someone approves them.' },
  CLOSED: { title: 'No closed requests', description: 'Requests show up here once someone closes them.' }
}

const empty = computed(() => {
  if (status.value === 'PENDING' && !environments.value?.some(environment => environment.protected)) {
    const isOwner = access.owner(project.id)
    return {
      title: 'No environment is protected',
      description: isOwner
        ? 'Protect an environment, and changes to its flags wait here until someone approves them.'
        : 'An owner can protect an environment, so changes to its flags wait here until someone approves them.',
      actions: isOwner ? [{ label: 'Open environments', variant: 'link' as const, to: `/projects/${project.key}/environments` }] : []
    }
  }
  return { ...emptyStates[status.value], actions: [] }
})
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Change requests"
        description="Changes to protected environments wait here until someone approves them."
      />
    </template>

    <template #body>
      <PanelSection
        ref="section"
        title="Requests"
        scroll
        :fill="!isPending && !requests.length"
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

        <UTable
          v-if="isPending || requests.length"
          :data="requests"
          :columns="columns"
          :virtualize="virtualize"
          :loading="isPending"
          :ui="{ base: 'w-full table-fixed', td: 'truncate' }"
          @select="(_, row) => openRequest(row.original)"
        >
          <template #loading>
            Loading change requests…
          </template>

          <template #change-cell="{ row }">
            <ChangeRequestTitle
              :title="changeRequestTitle(row.original, environments ?? [])"
              class="font-semibold text-highlighted"
            />
          </template>

          <template #environment-cell="{ row }">
            <span :class="row.original.environment_id === null ? 'text-muted' : 'text-highlighted'">{{ environmentName(row.original) }}</span>
          </template>

          <template #author-cell="{ row }">
            <UUser
              :name="row.original.created_by.name"
              :description="row.original.created_by.email"
              :avatar="{ src: row.original.created_by.image, alt: row.original.created_by.name }"
              :ui="{ root: 'min-w-0', wrapper: 'min-w-0', name: 'truncate', description: 'truncate' }"
            />
          </template>

          <template #requested-cell="{ row }">
            <NuxtTime
              :datetime="row.original.created_at"
              date-style="medium"
              time-style="short"
              class="text-muted"
            />
          </template>

          <template #resolver-cell="{ row }">
            <UUser
              v-if="row.original.updated_by"
              :name="row.original.updated_by.name"
              :description="row.original.updated_by.email"
              :avatar="{ src: row.original.updated_by.image, alt: row.original.updated_by.name }"
              :ui="{ root: 'min-w-0', wrapper: 'min-w-0', name: 'truncate', description: 'truncate' }"
            />
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>

          <template #resolved-cell="{ row }">
            <NuxtTime
              v-if="row.original.updated_at"
              :datetime="row.original.updated_at"
              date-style="medium"
              time-style="short"
              class="text-muted"
            />
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>
        </UTable>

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

      <USlideover
        :open="requestedId !== undefined"
        title="Change request"
        :ui="{ content: 'sm:max-w-2xl', body: 'p-0 sm:p-0' }"
        @update:open="setOpen"
      >
        <template #body>
          <ChangeRequestDetail
            v-if="shownId"
            :key="shownId"
            :project="project"
            :environments="environments ?? []"
            :request-id="shownId"
            :initial="shownRequest"
            class="text-sm"
          />
        </template>
      </USlideover>
    </template>
  </UDashboardPanel>
</template>
