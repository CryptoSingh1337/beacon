<script setup lang="ts">
const { projectKey, attribute } = defineProps<{
  projectKey: string
  attribute: ContextAttribute
}>()

const emit = defineEmits<{
  close: [confirmed: boolean]
}>()

const { attributeFlagsQuery } = useAttributes()
const flagsQuery = attributeFlagsQuery(projectKey, attribute.id)
</script>

<template>
  <ConfirmModal
    :title="`Delete ${attribute.path}?`"
    description="Rules and segments that use it keep working, but their checks will warn that it isn't declared."
    confirm-label="Delete attribute"
    @close="confirmed => emit('close', confirmed)"
  >
    <dl class="flex flex-col gap-4 text-sm">
      <div>
        <dt class="font-medium text-default">
          Used by flags
        </dt>
        <dd class="mt-1">
          <FlagUsage
            :project-key="projectKey"
            :query="flagsQuery"
            @open="emit('close', false)"
          />
        </dd>
      </div>

      <div>
        <dt class="font-medium text-default">
          Used by segments
        </dt>
        <dd class="mt-1">
          <AttributeSegments
            :project-key="projectKey"
            :attribute="attribute"
            @open="emit('close', false)"
          />
        </dd>
      </div>
    </dl>
  </ConfirmModal>
</template>
