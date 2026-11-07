<script setup lang="ts">
const { projectKey, segment } = defineProps<{
  projectKey: string
  segment: Segment
}>()

const emit = defineEmits<{
  close: [confirmed: boolean]
}>()

const { segmentFlagsQuery } = useSegments()
const query = segmentFlagsQuery(projectKey, segment.id)
const { data, error, hasNextPage } = useInfiniteQuery(query)
const used = computed(() => !!data.value?.pages.some(page => page.items.length))
const deletable = computed(() => (!!error.value && !data.value) || (!!data.value && !hasNextPage.value && !used.value))
</script>

<template>
  <ConfirmModal
    :title="`Delete ${segment.name}?`"
    :description="used ? 'Flags still use it. Remove it from their rules first.' : 'Rules can\'t refer to it once it\'s gone.'"
    confirm-label="Delete segment"
    :confirm-disabled="!deletable"
    @close="confirmed => emit('close', confirmed)"
  >
    <dl class="text-sm">
      <dt class="font-medium text-default">
        Used by
      </dt>
      <dd class="mt-1">
        <FlagUsage
          :project-key="projectKey"
          :query="query"
          @open="emit('close', false)"
        />
      </dd>
    </dl>
  </ConfirmModal>
</template>
