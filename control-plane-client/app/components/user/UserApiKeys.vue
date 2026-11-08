<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'
import { LazyUserApiKeyModal, LazyConfirmModal } from '#components'

const { notifySuccess, notifyFailure } = useNotify()
const { userApiKeysQuery, revokeUserApiKey } = useUserApiKeys()
const queryCache = useQueryCache()
const overlay = useOverlay()
const apiKeyModal = overlay.create(LazyUserApiKeyModal)
const confirmModal = overlay.create(LazyConfirmModal)
const { data, error, isPending, isLoading, refetch, hasNextPage, loadNextPage } = useInfiniteQuery(userApiKeysQuery())
const apiKeys = computed(() => data.value?.pages.flatMap(page => page.items))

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
    <p class="text-sm text-muted">
      Keys for your scripts and tools. A key acts as you, with your current permissions, everywhere except your account
      settings, project API keys and giving anyone more access.
    </p>

    <UButton
      label="New API key"
      icon="i-lucide-plus"
      class="w-fit"
      @click="apiKeyModal.open()"
    />

    <UAlert
      v-if="error"
      title="Couldn't load your personal API keys"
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
      v-else-if="apiKeys?.length"
      class="divide-y divide-default overflow-hidden rounded-md border border-default"
    >
      <li
        v-for="apiKey in apiKeys"
        :key="apiKey.id"
        class="flex items-start justify-between gap-4 p-4"
      >
        <div class="min-w-0 space-y-2">
          <p class="break-words font-semibold text-highlighted">
            {{ apiKey.name }}
          </p>
          <p class="font-mono text-xs text-muted">
            {{ apiKey.key_prefix }}…
          </p>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-muted">
            <span>
              Created <NuxtTime
                :datetime="apiKey.created_at"
                date-style="medium"
              />
            </span>
            <span v-if="apiKey.last_used_at">
              Last used <NuxtTime
                :datetime="apiKey.last_used_at"
                date-style="medium"
              />
            </span>
            <span v-else>Never used</span>
            <span v-if="!apiKey.expires_at">Never expires</span>
            <UBadge
              v-else-if="isExpired(apiKey.expires_at)"
              label="Expired"
              color="error"
              class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
            />
            <span v-else>
              Expires <NuxtTime
                :datetime="apiKey.expires_at"
                relative
              />
            </span>
          </div>
        </div>
        <UDropdownMenu
          :items="apiKeyActions(apiKey)"
          :content="{ align: 'end' }"
        >
          <UButton
            icon="i-lucide-ellipsis"
            :aria-label="`Actions for ${apiKey.name}`"
            color="neutral"
            variant="ghost"
            size="sm"
          />
        </UDropdownMenu>
      </li>
    </ul>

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
