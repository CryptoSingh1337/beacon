<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const { notifySuccess, notifyFailure } = useNotify()
const { oauthGrantsQuery, revokeOAuthGrant, mcpServerQuery } = useOAuth()
const queryCache = useQueryCache()
const overlay = useOverlay()
const confirmModal = overlay.create(LazyConfirmModal)
const { data: mcpServer, isPending: mcpServerPending } = useQuery(mcpServerQuery())
const { data, error, isPending, isLoading, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(oauthGrantsQuery())
const grants = computed(() => data.value?.pages.flatMap(page => page.items))

const columns: TableColumn<OAuthGrant>[] = [
  { accessorKey: 'client_name', header: 'App' },
  { accessorKey: 'redirect_uri', header: 'Returns to', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'created_at', header: 'Connected', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'last_used_at', header: 'Last used' },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

const { mutate: disconnect } = useMutation({
  mutation: (grant: OAuthGrant) => revokeOAuthGrant(grant.id),
  onSuccess: (_, grant) => {
    notifySuccess(`${grant.client_name} disconnected`)
    return queryCache.invalidateQueries({ key: oauthGrantsKey })
  },
  onError: notifyFailure
})

function grantActions(grant: OAuthGrant): DropdownMenuItem[] {
  return [{ label: 'Disconnect', icon: 'i-lucide-unplug', color: 'error', onSelect: () => confirmDisconnect(grant) }]
}

async function confirmDisconnect(grant: OAuthGrant) {
  const confirmed = await confirmModal.open({
    title: `Disconnect ${grant.client_name}?`,
    description: `${grant.client_name} loses access to Beacon at once. To use it again, connect it again from the app.`,
    confirmLabel: 'Disconnect app'
  })
  if (confirmed) {
    disconnect(grant)
  }
}
</script>

<template>
  <section class="flex flex-col gap-4">
    <p class="text-sm text-muted">
      Apps you've let use Beacon's MCP tools as you. Each acts with your current access until you disconnect it.
    </p>

    <USkeleton
      v-if="mcpServerPending"
      class="h-16"
    />
    <dl
      v-else-if="mcpServer"
      class="text-sm"
    >
      <dt class="font-medium text-default">
        Server URL
      </dt>
      <dd class="mt-1 flex flex-col gap-1">
        <CopyableKey
          :value="mcpServer.url"
          block
        />
        <span class="text-xs text-muted">Add it as a custom connector in Claude or ChatGPT.</span>
      </dd>
    </dl>

    <UAlert
      v-if="error"
      title="Couldn't load your connected apps"
      color="error"
      variant="subtle"
      :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
    />

    <div
      v-if="isPending || grants?.length"
      class="overflow-hidden rounded-md border border-default"
    >
      <UTable
        :data="grants ?? []"
        :columns="columns"
        :loading="isPending"
      >
        <template #loading>
          Loading connected apps…
        </template>

        <template #client_name-cell="{ row }">
          <span class="font-semibold text-highlighted">{{ row.original.client_name }}</span>
        </template>

        <template #redirect_uri-cell="{ row }">
          <span class="font-mono text-muted">{{ redirectHost(row.original.redirect_uri) }}</span>
        </template>

        <template #created_at-cell="{ row }">
          <NuxtTime
            :datetime="row.original.created_at"
            date-style="medium"
            class="text-muted"
          />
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

        <template #actions-cell="{ row }">
          <UDropdownMenu
            :items="grantActions(row.original)"
            :content="{ align: 'end' }"
          >
            <UButton
              icon="i-lucide-ellipsis"
              :aria-label="`Actions for ${row.original.client_name}`"
              color="neutral"
              variant="ghost"
              size="sm"
            />
          </UDropdownMenu>
        </template>
      </UTable>
    </div>

    <UEmpty
      v-else-if="!error"
      title="No connected apps"
      description="Apps such as Claude and ChatGPT show here once you connect them to the server URL above."
    />

    <ListMore
      :has-next-page="hasNextPage"
      :loading="isLoading"
      @load="loadNextPage()"
    />
  </section>
</template>
