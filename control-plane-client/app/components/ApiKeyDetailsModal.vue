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
      <dl class="grid gap-4 text-sm sm:grid-cols-2">
        <div>
          <dt class="font-medium text-default">
            Key
          </dt>
          <dd class="mt-1 font-mono text-highlighted">
            {{ apiKey.key_prefix }}…
          </dd>
        </div>

        <div>
          <dt class="font-medium text-default">
            Created
          </dt>
          <dd class="mt-1 text-highlighted">
            <NuxtTime
              :datetime="apiKey.created_at"
              date-style="medium"
            />
            <span class="text-muted"> by {{ apiKey.created_by }}</span>
          </dd>
        </div>

        <div>
          <dt class="font-medium text-default">
            Last used
          </dt>
          <dd class="mt-1 text-highlighted">
            <NuxtTime
              v-if="apiKey.last_used_at"
              :datetime="apiKey.last_used_at"
              date-style="medium"
            />
            <span v-else>Never</span>
          </dd>
        </div>

        <div>
          <dt class="font-medium text-default">
            Expires
          </dt>
          <dd class="mt-1 text-highlighted">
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
        </div>

        <div class="sm:col-span-2">
          <dt class="font-medium text-default">
            Actions
          </dt>
          <dd class="mt-1 flex flex-col gap-3">
            <div
              v-for="group in actionGroups"
              :key="group.resource"
            >
              <p class="text-xs font-medium text-muted">
                {{ group.label }}
              </p>
              <div class="mt-1.5 flex flex-wrap gap-1">
                <UBadge
                  v-for="action in group.actions"
                  :key="action.id"
                  :label="action.name"
                  class="font-mono"
                />
              </div>
            </div>
          </dd>
        </div>
      </dl>
    </template>

    <template #footer>
      <UButton
        label="Close"
        @click="emit('close')"
      />
    </template>
  </UModal>
</template>
