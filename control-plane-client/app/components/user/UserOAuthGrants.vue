<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const { notifySuccess, notifyFailure } = useNotify()
const { oauthGrantsQuery, revokeOAuthGrant, mcpServerQuery } = useOAuth()
const queryCache = useQueryCache()
const overlay = useOverlay()
const confirmModal = overlay.create(LazyConfirmModal)
const { data: mcpServer, isPending: mcpServerPending } = useQuery(mcpServerQuery())
const { data, error, isPending, isLoading, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(oauthGrantsQuery())
const grants = computed(() => data.value?.pages.flatMap(page => page.items))

const { mutate: disconnect } = useMutation({
  mutation: (grant: OAuthGrant) => revokeOAuthGrant(grant.id),
  onSuccess: (_, grant) => {
    notifySuccess(`${grant.client_name} disconnected`)
    return queryCache.invalidateQueries({ key: oauthGrantsKey })
  },
  onError: notifyFailure
})

function redirectHost(grant: OAuthGrant) {
  return new URL(grant.redirect_uri).host
}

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
      v-if="isPending"
      class="flex flex-col gap-2"
    >
      <USkeleton
        v-for="index in 3"
        :key="index"
        class="h-16"
      />
    </div>

    <ul
      v-else-if="grants?.length"
      class="divide-y divide-default overflow-hidden rounded-md border border-default"
    >
      <li
        v-for="grant in grants"
        :key="grant.id"
        class="flex items-start justify-between gap-4 p-4"
      >
        <div class="min-w-0 space-y-2">
          <p class="break-words font-semibold text-highlighted">
            {{ grant.client_name }}
          </p>
          <p class="break-all font-mono text-xs text-muted">
            {{ redirectHost(grant) }}
          </p>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-muted">
            <span>
              Connected <NuxtTime
                :datetime="grant.created_at"
                date-style="medium"
              />
            </span>
            <span v-if="grant.last_used_at">
              Last used <NuxtTime
                :datetime="grant.last_used_at"
                date-style="medium"
              />
            </span>
            <span v-else>Never used</span>
          </div>
        </div>
        <UDropdownMenu
          :items="grantActions(grant)"
          :content="{ align: 'end' }"
        >
          <UButton
            icon="i-lucide-ellipsis"
            :aria-label="`Actions for ${grant.client_name}`"
            color="neutral"
            variant="ghost"
            size="sm"
          />
        </UDropdownMenu>
      </li>
    </ul>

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
