<script setup lang="ts">
import type { UseInfiniteQueryOptions } from '@pinia/colada'
import type { NuxtError } from '#app'

const { projectKey, query } = defineProps<{
  projectKey: string
  query: UseInfiniteQueryOptions<Page<FlagRef>, NuxtError<{ message?: string }>, number, undefined>
}>()

const emit = defineEmits<{
  open: []
}>()

const { environmentsQuery } = useEnvironments()
const { data: environments } = useQuery(environmentsQuery(projectKey))
const { data, error, isLoading, hasNextPage, loadNextPage, refetch } = useInfiniteQuery(query)
const flags = computed(() => data.value?.pages.flatMap(page => page.items) ?? [])

function environmentName(flag: FlagRef) {
  return environments.value?.find(environment => environment.id === flag.environment_id)?.name ?? flag.environment_key
}
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <ul
      v-if="flags.length"
      class="divide-y divide-default overflow-hidden rounded-md border border-default"
    >
      <li
        v-for="flag in flags"
        :key="flag.id"
        class="flex items-center justify-between gap-3 px-3 py-2"
      >
        <ULink
          :to="{ path: `/projects/${projectKey}/flags/${flag.id}`, query: { environment: flag.environment_key } }"
          class="truncate font-medium text-highlighted hover:underline"
          @click="emit('open')"
        >
          {{ flag.name }}
        </ULink>
        <UBadge
          :label="environmentName(flag)"
          icon="i-lucide-layers"
          variant="outline"
          class="shrink-0"
        />
      </li>
    </ul>

    <UAlert
      v-else-if="error && !data"
      title="Couldn't load the flags that use it"
      color="error"
      variant="subtle"
      :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
    />

    <div
      v-else-if="!data"
      class="flex justify-center py-4"
    >
      <UIcon
        name="i-lucide-loader-circle"
        class="size-5 animate-spin text-muted"
      />
    </div>

    <p
      v-else-if="!hasNextPage"
      class="text-highlighted"
    >
      No flag rules use it.
    </p>

    <ListMore
      :has-next-page="hasNextPage"
      :loading="isLoading"
      @load="loadNextPage()"
    />

    <p class="text-xs text-muted">
      Only environments you can see are listed.
    </p>
  </div>
</template>
