<script setup lang="ts">
const { projectKey, attribute, canEdit } = defineProps<{
  projectKey: string
  attribute: ContextAttribute
  canEdit: boolean
}>()

const emit = defineEmits<{
  close: [action?: 'edit']
}>()

const { attributeFlagsQuery } = useAttributes()
const flagsQuery = attributeFlagsQuery(projectKey, attribute.id)
</script>

<template>
  <UModal
    :title="attribute.path"
    :description="attribute.description ?? undefined"
    :ui="{ content: 'sm:max-w-xl', title: 'font-mono' }"
  >
    <template #body>
      <dl class="grid gap-4 text-sm sm:grid-cols-2">
        <div>
          <dt class="font-medium text-default">
            Type
          </dt>
          <dd class="mt-1 text-highlighted">
            {{ attributeTypeLabel(attribute.type) }}
          </dd>
        </div>

        <div>
          <dt class="font-medium text-default">
            Identifier
          </dt>
          <dd class="mt-1 text-highlighted">
            {{ attribute.identifier ? 'Yes' : 'No' }}
          </dd>
        </div>

        <div
          v-if="canHaveAllowedValues(attribute.type)"
          class="sm:col-span-2"
        >
          <dt class="font-medium text-default">
            Allowed values
          </dt>
          <dd
            v-if="attribute.allowed_values?.length"
            class="mt-1 flex flex-wrap gap-1"
          >
            <UBadge
              v-for="value in attribute.allowed_values"
              :key="value"
              :label="value"
              class="font-mono"
            />
          </dd>
          <dd
            v-else
            class="mt-1 text-highlighted"
          >
            Any value
          </dd>
        </div>

        <div class="sm:col-span-2">
          <dt class="font-medium text-default">
            Used by flags
          </dt>
          <dd class="mt-1">
            <FlagUsage
              :project-key="projectKey"
              :query="flagsQuery"
              @open="emit('close')"
            />
          </dd>
        </div>

        <div class="sm:col-span-2">
          <dt class="font-medium text-default">
            Used by segments
          </dt>
          <dd class="mt-1">
            <AttributeSegments
              :project-key="projectKey"
              :attribute="attribute"
              @open="emit('close')"
            />
          </dd>
        </div>
      </dl>
    </template>

    <template #footer>
      <UButton
        v-if="canEdit"
        label="Edit"
        icon="i-lucide-pencil"
        color="neutral"
        variant="outline"
        @click="emit('close', 'edit')"
      />

      <UButton
        label="Close"
        @click="emit('close')"
      />
    </template>
  </UModal>
</template>
