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
  <UModal
    :title="`Delete ${attribute.path}?`"
    description="Rules that use it keep working, but their checks will warn that it isn't declared."
  >
    <template #body>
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
    </template>

    <template #footer>
      <UButton
        label="Cancel"
        color="neutral"
        variant="subtle"
        @click="emit('close', false)"
      />

      <UButton
        label="Delete attribute"
        color="error"
        @click="emit('close', true)"
      />
    </template>
  </UModal>
</template>
