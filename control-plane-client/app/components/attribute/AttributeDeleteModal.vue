<script setup lang="ts">
const { projectKey, attribute } = defineProps<{
  projectKey: string
  attribute: ContextAttribute
}>()

const emit = defineEmits<{
  close: [confirmed: boolean]
}>()
</script>

<template>
  <ConfirmModal
    :title="`Delete ${attribute.path}?`"
    description="Rules that use it keep working, but their checks will warn that it isn't declared."
    confirm-label="Delete attribute"
    @close="confirmed => emit('close', confirmed)"
  >
    <dl class="text-sm">
      <dt class="font-medium text-default">
        Used by
      </dt>
      <dd class="mt-1">
        <AttributeFlags
          :project-key="projectKey"
          :attribute="attribute"
          @open="emit('close', false)"
        />
      </dd>
    </dl>
  </ConfirmModal>
</template>
