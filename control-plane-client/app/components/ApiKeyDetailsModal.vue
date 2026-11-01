<script setup lang="ts">
const { apiKey } = defineProps<{
  apiKey: ApiKey
}>()

const emit = defineEmits<{
  close: []
}>()

const actionGroups = computed(() => groupActions(apiKey.scopes.map(scope => ({ id: scope.action_id, name: scope.action }))))
</script>

<template>
  <UModal
    :title="apiKey.name"
    description="Keys can't be edited. To change its actions, create a new key and revoke this one."
    :ui="{ content: 'sm:max-w-xl' }"
  >
    <template #body>
      <div class="flex flex-col gap-6">
        <dl class="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-4 gap-y-3 text-sm">
          <dt class="text-muted">
            Key
          </dt>
          <dd class="font-mono text-highlighted">
            {{ apiKey.key_prefix }}…
          </dd>

          <dt class="text-muted">
            Created
          </dt>
          <dd class="font-medium text-highlighted">
            <NuxtTime
              :datetime="apiKey.created_at"
              date-style="medium"
            />
            <span class="font-normal text-muted"> by {{ apiKey.created_by }}</span>
          </dd>

          <dt class="text-muted">
            Last used
          </dt>
          <dd class="font-medium text-highlighted">
            <NuxtTime
              v-if="apiKey.last_used_at"
              :datetime="apiKey.last_used_at"
              date-style="medium"
            />
            <span v-else>Never</span>
          </dd>

          <dt class="text-muted">
            Expires
          </dt>
          <dd class="font-medium text-highlighted">
            <span v-if="!apiKey.expires_at">Never</span>
            <UBadge
              v-else-if="isExpired(apiKey.expires_at)"
              label="Expired"
              color="error"
              class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
            />
            <NuxtTime
              v-else
              :datetime="apiKey.expires_at"
              relative
            />
          </dd>
        </dl>

        <section class="flex flex-col gap-3">
          <h3 class="text-sm font-semibold text-highlighted">
            Actions
          </h3>

          <dl class="grid grid-cols-[7rem_minmax(0,1fr)] gap-x-4 gap-y-3 text-sm">
            <template
              v-for="group in actionGroups"
              :key="group.resource"
            >
              <dt class="text-muted">
                {{ group.label }}
              </dt>
              <dd class="flex flex-wrap gap-1">
                <UBadge
                  v-for="action in group.actions"
                  :key="action.id"
                  :label="action.name"
                  class="font-mono"
                />
              </dd>
            </template>
          </dl>
        </section>
      </div>
    </template>

    <template #footer>
      <UButton
        label="Close"
        @click="emit('close')"
      />
    </template>
  </UModal>
</template>
