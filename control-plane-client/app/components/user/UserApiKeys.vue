<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyUserApiKeyModal, LazyConfirmModal } from '#components'

const { notifySuccess, notifyFailure } = useNotify()
const { userApiKeysQuery, revokeUserApiKey } = useUserApiKeys()
const queryCache = useQueryCache()
const overlay = useOverlay()
const apiKeyModal = overlay.create(LazyUserApiKeyModal)
const confirmModal = overlay.create(LazyConfirmModal)
const { data, error, isPending, isLoading, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(userApiKeysQuery())
const apiKeys = computed(() => data.value?.pages.flatMap(page => page.items))

const columns: TableColumn<UserApiKey>[] = [
  { accessorKey: 'name', header: 'Name' },
  { accessorKey: 'key_prefix', header: 'Key', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'last_used_at', header: 'Last used', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'expires_at', header: 'Expires' },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

const { mutate: revoke } = useMutation({
  mutation: (apiKey: UserApiKey) => revokeUserApiKey(apiKey.id),
  onSuccess: () => {
    notifySuccess('Personal API key revoked')
    return queryCache.invalidateQueries({ key: userApiKeysKey })
  },
  onError: notifyFailure
})

function apiKeyActions(apiKey: UserApiKey): DropdownMenuItem[] {
  return [{ label: 'Revoke', icon: 'i-lucide-ban', color: 'error', onSelect: () => confirmRevokeApiKey(apiKey) }]
}

async function confirmRevokeApiKey(apiKey: UserApiKey) {
  const confirmed = await confirmModal.open({
    title: `Revoke ${apiKey.name}?`,
    description: 'This key will be permanently revoked. This can\'t be undone.',
    confirmLabel: 'Revoke key'
  })
  if (confirmed) {
    revoke(apiKey)
  }
}
</script>

<template>
  <section class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <p class="min-w-0 flex-1 basis-64 text-sm text-muted">
        Keys for your scripts and tools. A key acts as you, with your current permissions, everywhere except your
        account settings, project API keys and giving anyone more access.
      </p>

      <UButton
        label="New API key"
        icon="i-lucide-plus"
        @click="apiKeyModal.open()"
      />
    </div>

    <UAlert
      v-if="error"
      title="Couldn't load your personal API keys"
      color="error"
      variant="subtle"
      :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
    />

    <div
      v-if="isPending || apiKeys?.length"
      class="overflow-hidden rounded-md border border-default"
    >
      <UTable
        :data="apiKeys ?? []"
        :columns="columns"
        :loading="isPending"
      >
        <template #loading>
          Loading API keys…
        </template>

        <template #name-cell="{ row }">
          <span class="font-semibold text-highlighted">{{ row.original.name }}</span>
        </template>

        <template #key_prefix-cell="{ row }">
          <span class="font-mono text-muted">{{ row.original.key_prefix }}…</span>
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
    </div>

    <UEmpty
      v-else-if="!error"
      title="No personal API keys yet"
      description="Create a key for your scripts and tools. Only you can manage your keys."
    />

    <ListMore
      :has-next-page="hasNextPage"
      :loading="isLoading"
      @load="loadNextPage()"
    />
  </section>
</template>
