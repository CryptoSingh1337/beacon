<script setup lang="ts">
const { projectKey, attribute } = defineProps<{
  projectKey: string
  attribute: ContextAttribute
}>()

const emit = defineEmits<{
  open: []
}>()

const { attributeSegmentsQuery } = useAttributes()
const { data, error, isLoading, hasNextPage, loadNextPage, refetch } = useInfiniteQuery(attributeSegmentsQuery(projectKey, attribute.id))
const segments = computed(() => data.value?.pages.flatMap(page => page.items) ?? [])
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <ul
      v-if="segments.length"
      class="divide-y divide-default overflow-hidden rounded-md border border-default"
    >
      <li
        v-for="segment in segments"
        :key="segment.id"
        class="flex items-center justify-between gap-3 px-3 py-2"
      >
        <ULink
          :to="{ path: `/projects/${projectKey}/segments`, query: { segment: segment.key } }"
          class="truncate font-medium text-highlighted hover:underline"
          @click="emit('open')"
        >
          {{ segment.name }}
        </ULink>
        <span class="shrink-0 font-mono text-xs text-muted">{{ segment.key }}</span>
      </li>
    </ul>

    <UAlert
      v-else-if="error && !data"
      title="Couldn't load the segments that use it"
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
      No segments use it.
    </p>

    <ListMore
      :has-next-page="hasNextPage"
      :loading="isLoading"
      @load="loadNextPage()"
    />
  </div>
</template>
