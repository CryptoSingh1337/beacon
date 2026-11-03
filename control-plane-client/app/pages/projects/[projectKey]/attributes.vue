<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyAttributeDeleteModal, LazyAttributeDetailsModal, LazyAttributeImportModal, LazyAttributeModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Attributes · ${project.name}` })

const { notifySuccess, notifyFailure } = useNotify()
const { attributesQuery, deleteAttribute } = useAttributes()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const attributeModal = overlay.create(LazyAttributeModal)
const attributeImportModal = overlay.create(LazyAttributeImportModal)
const attributeDetailsModal = overlay.create(LazyAttributeDetailsModal)
const attributeDeleteModal = overlay.create(LazyAttributeDeleteModal)

const { data: attributes, isPending, refresh } = useQuery(attributesQuery(project.key))
if (isPending.value) {
  const { error } = await refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the attributes', fatal: true })
  }
}

const { mutate: remove } = useMutation({
  mutation: (attribute: ContextAttribute) => deleteAttribute(project.key, attribute.id),
  onSuccess: () => {
    notifySuccess('Attribute deleted')
    return queryCache.invalidateQueries({ key: attributesKey(project.key) })
  },
  onError: notifyFailure
})

const canManage = computed(() => access.can(project, 'attribute:manage'))

const columns = computed<TableColumn<ContextAttribute>[]>(() => [
  { accessorKey: 'path', header: 'Path' },
  { accessorKey: 'type', header: 'Type' },
  { accessorKey: 'allowed_values', header: 'Allowed values', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(canManage.value ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

function attributeActions(attribute: ContextAttribute): DropdownMenuItem[] {
  return [
    { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openAttributeModal(attribute) },
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteAttribute(attribute) }
  ]
}

function openAttributeModal(attribute?: ContextAttribute) {
  attributeModal.open({ projectKey: project.key, attribute })
}

function openImportModal() {
  attributeImportModal.open({ projectKey: project.key })
}

async function openDetails(attribute: ContextAttribute) {
  const action = await attributeDetailsModal.open({ projectKey: project.key, attribute, canEdit: canManage.value })
  if (action === 'edit') {
    openAttributeModal(attribute)
  }
}

async function confirmDeleteAttribute(attribute: ContextAttribute) {
  const confirmed = await attributeDeleteModal.open({ projectKey: project.key, attribute })
  if (confirmed) {
    remove(attribute)
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Attributes"
        description="The data your services send when they check a flag, which rules compare."
      >
        <template #links>
          <template v-if="canManage && attributes?.length">
            <UButton
              label="Import"
              icon="i-lucide-file-json"
              color="neutral"
              variant="outline"
              @click="openImportModal"
            />
            <UButton
              label="New attribute"
              icon="i-lucide-plus"
              @click="openAttributeModal()"
            />
          </template>
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <PanelSection
        v-if="attributes?.length"
        flush
        scroll
      >
        <UTable
          :data="attributes"
          :columns="columns"
          @select="(_, row) => openDetails(row.original)"
        >
          <template #path-cell="{ row }">
            <span class="font-mono font-semibold text-highlighted">{{ row.original.path }}</span>
          </template>

          <template #type-cell="{ row }">
            <div class="flex items-center gap-1">
              <UBadge
                :label="attributeTypeLabel(row.original.type)"
                variant="outline"
              />
              <UBadge
                v-if="row.original.identifier"
                label="Identifier"
                variant="outline"
              />
            </div>
          </template>

          <template #allowed_values-cell="{ row }">
            <BadgeSummary
              v-if="row.original.allowed_values?.length"
              :items="row.original.allowed_values.map(value => ({ key: value, label: value }))"
              mono
            />
            <span
              v-else
              class="text-muted"
            >—</span>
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

          <template #actions-cell="{ row }">
            <UDropdownMenu
              :items="attributeActions(row.original)"
              :content="{ align: 'end' }"
            >
              <UButton
                icon="i-lucide-ellipsis"
                :aria-label="`Actions for ${row.original.path}`"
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
        title="No attributes yet"
        :description="canManage ? 'Declare what your services send, or import it from a sample, so rules that use it can be checked.' : 'Someone who can manage attributes needs to add the first one.'"
        :actions="canManage ? [
          { label: 'Import sample data', variant: 'link', onClick: openImportModal },
          { label: 'New attribute', variant: 'link', color: 'neutral', onClick: () => openAttributeModal() }
        ] : []"
      />
    </template>
  </UDashboardPanel>
</template>
