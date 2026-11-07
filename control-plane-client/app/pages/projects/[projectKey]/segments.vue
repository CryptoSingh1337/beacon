<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazySegmentDeleteModal, LazySegmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Segments · ${project.name}` })

const route = useRoute()
const router = useRouter()
const { notifySuccess, notifyFailure } = useNotify()
const { segmentsQuery, deleteSegment } = useSegments()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const segmentModal = overlay.create(LazySegmentModal)
const segmentDeleteModal = overlay.create(LazySegmentDeleteModal)

const { data: segments, isPending, refresh } = useQuery(segmentsQuery(project.key))
if (isPending.value) {
  const { error } = await refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the segments', fatal: true })
  }
}

const { mutate: remove } = useMutation({
  mutation: (segment: Segment) => deleteSegment(project.key, segment.id),
  onSuccess: () => {
    notifySuccess('Segment deleted')
    return queryCache.invalidateQueries({ key: segmentsKey(project.key) })
  },
  onError: notifyFailure
})

const canManage = computed(() => access.can(project, 'segment:manage'))

const columns = computed<TableColumn<Segment>[]>(() => [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'key', header: 'Key' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'updated', header: 'Updated', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(canManage.value ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

function segmentActions(segment: Segment): DropdownMenuItem[] {
  return [
    { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openSegment(segment) },
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteSegment(segment) }
  ]
}

function openSegment(segment: Segment) {
  router.replace({ query: { ...route.query, segment: segment.key } })
}

function openNewSegment() {
  segmentModal.open({ projectKey: project.key })
}

let openKey: string | undefined

onMounted(() => {
  watch([() => route.query.segment, segments], async ([key]) => {
    const segment = segments.value?.find(segment => segment.key === key)
    if (!segment || segment.key === openKey) {
      return
    }
    openKey = segment.key
    const leaving = await segmentModal.open({ projectKey: project.key, segment, readonly: !canManage.value })
    openKey = undefined
    if (!leaving && route.query.segment === segment.key) {
      router.replace({ query: { ...route.query, segment: undefined } })
    }
  }, { immediate: true })
})

async function confirmDeleteSegment(segment: Segment) {
  const confirmed = await segmentDeleteModal.open({ projectKey: project.key, segment })
  if (confirmed) {
    remove(segment)
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Segments"
        description="Audiences you define once and target from any flag's rules."
      >
        <template #links>
          <UButton
            v-if="canManage && segments?.length"
            label="New segment"
            icon="i-lucide-plus"
            @click="openNewSegment"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <PanelSection
        v-if="segments?.length"
        scroll
      >
        <UTable
          :data="segments"
          :columns="columns"
          @select="(_, row) => openSegment(row.original)"
        >
          <template #name-cell="{ row }">
            <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
          </template>

          <template #key-cell="{ row }">
            <CopyableKey :value="row.original.key" />
          </template>

          <template #description-cell="{ row }">
            <p
              v-if="row.original.description"
              :title="row.original.description"
              class="max-w-xs truncate text-muted"
            >
              {{ row.original.description }}
            </p>
            <span
              v-else
              class="text-muted"
            >—</span>
          </template>

          <template #updated-cell="{ row }">
            <NuxtTime
              :datetime="row.original.updated_at ?? row.original.created_at"
              date-style="medium"
              class="text-muted"
            />
          </template>

          <template #actions-cell="{ row }">
            <UDropdownMenu
              :items="segmentActions(row.original)"
              :content="{ align: 'end' }"
            >
              <UButton
                icon="i-lucide-ellipsis"
                :aria-label="`Actions for ${row.original.name}`"
                color="neutral"
                variant="ghost"
                size="sm"
              />
            </UDropdownMenu>
          </template>
        </UTable>
      </PanelSection>

      <UEmpty
        v-else
        title="No segments yet"
        :description="canManage ? 'Name an audience once, such as beta riders, and use it in any flag\'s rules.' : 'Someone who can manage segments needs to add the first one.'"
        :actions="canManage ? [{ label: 'New segment', variant: 'link', onClick: openNewSegment }] : []"
      />
    </template>
  </UDashboardPanel>
</template>
