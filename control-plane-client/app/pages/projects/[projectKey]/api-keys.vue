<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyApiKeyDetailsModal, LazyApiKeyModal, LazyConfirmModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `API keys · ${project.name}` })

const { notifySuccess, notifyFailure } = useNotify()
const { apiKeysQuery, revokeApiKey } = useApiKeys()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const apiKeyModal = overlay.create(LazyApiKeyModal)
const apiKeyDetailsModal = overlay.create(LazyApiKeyDetailsModal)
const confirmModal = overlay.create(LazyConfirmModal)

const canRead = computed(() => access.can(project, 'api_key:read'))
const canCreate = computed(() => access.can(project, 'api_key:create'))
const canRevoke = computed(() => access.can(project, 'api_key:revoke'))

const { data, isPending, isLoading, refresh, hasNextPage, loadNextPage } = useInfiniteQuery({ ...apiKeysQuery(project.key), enabled: canRead })
const apiKeys = computed(() => data.value?.pages.flatMap(page => page.items))
if (canRead.value && isPending.value) {
  const { error } = await refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the API keys', fatal: true })
  }
}

const { mutate: revoke } = useMutation({
  mutation: (apiKey: ApiKey) => revokeApiKey(project.key, apiKey.id),
  onSuccess: () => {
    notifySuccess('API key revoked')
    return queryCache.invalidateQueries({ key: apiKeysKey(project.key) })
  },
  onError: notifyFailure
})

const columns = computed<TableColumn<ApiKey>[]>(() => [
  { accessorKey: 'name', header: 'Name', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'scopes', header: 'Actions', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'created_at', header: 'Created', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'last_used_at', header: 'Last used', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'expires_at', header: 'Expires' },
  ...(canRevoke.value ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

function apiKeyActions(apiKey: ApiKey): DropdownMenuItem[] {
  return [
    { label: 'Revoke', icon: 'i-lucide-ban', color: 'error', onSelect: () => confirmRevokeApiKey(apiKey) }
  ]
}

function openApiKeyModal() {
  apiKeyModal.open({ project })
}

async function confirmRevokeApiKey(apiKey: ApiKey) {
  const confirmed = await confirmModal.open({
    title: `Revoke ${apiKey.name}?`,
    description: 'Anything using this key stops working. This can\'t be undone.',
    confirmLabel: 'Revoke key'
  })
  if (confirmed) {
    revoke(apiKey)
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="API keys"
        description="Keys for your services, each limited to the actions it's given."
      >
        <template #links>
          <UButton
            v-if="canCreate && apiKeys?.length && apiKeys?.length > 0"
            label="New API key"
            icon="i-lucide-plus"
            @click="openApiKeyModal"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <PanelSection
        v-if="apiKeys?.length"
        flush
      >
        <UTable
          :data="apiKeys"
          :columns="columns"
          @select="(_, row) => apiKeyDetailsModal.open({ apiKey: row.original })"
        >
          <template #name-cell="{ row }">
            <p class="font-semibold text-highlighted">
              {{ row.original.name }}
            </p>
            <p class="font-mono text-xs text-muted">
              {{ row.original.key_prefix }}…
            </p>
          </template>

          <template #scopes-cell="{ row }">
            <BadgeSummary
              :items="row.original.scopes.map(scope => ({ key: scope.action_id, label: scope.action }))"
              mono
            />
          </template>

          <template #created_at-cell="{ row }">
            <NuxtTime
              :datetime="row.original.created_at"
              date-style="medium"
              class="text-muted"
            />
            <p class="text-muted">
              by {{ row.original.created_by }}
            </p>
          </template>

          <template #last_used_at-cell="{ row }">
            <NuxtTime
              v-if="row.original.last_used_at"
              :datetime="row.original.last_used_at"
              date-style="medium"
              class="text-muted"
            />
            <span
              v-else
              class="text-muted"
            >Never</span>
          </template>

          <template #expires_at-cell="{ row }">
            <span
              v-if="!row.original.expires_at"
              class="text-muted"
            >Never</span>
            <UBadge
              v-else-if="isExpired(row.original.expires_at)"
              label="Expired"
              color="error"
              class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
            />
            <NuxtTime
              v-else
              :datetime="row.original.expires_at"
              relative
              class="text-muted"
            />
          </template>

          <template #actions-cell="{ row }">
            <UDropdownMenu
              :items="apiKeyActions(row.original)"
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

        <ListMore
          :has-next-page="hasNextPage"
          :loading="isLoading"
          @load="loadNextPage()"
        />
      </PanelSection>

      <UEmpty
        v-else-if="canRead"
        icon="i-lucide-key-round"
        title="No API keys yet"
        :description="canCreate ? 'Create a key for each service, with only the actions it needs.' : 'Someone who can create API keys needs to add the first one.'"
        :actions="canCreate ? [{ label: 'New API key', icon: 'i-lucide-plus', onClick: openApiKeyModal }] : []"
      />

      <UEmpty
        v-else
        icon="i-lucide-lock"
        title="You can't see this project's API keys"
        description="Ask a project owner if you need access."
      />
    </template>
  </UDashboardPanel>
</template>
