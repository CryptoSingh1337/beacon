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
      <div class="flex flex-col gap-5">
        <dl class="divide-y divide-default border-y border-default text-sm">
          <div class="flex min-h-10 items-center justify-between gap-4 py-2">
            <dt class="text-muted">
              Key
            </dt>
            <dd class="font-mono text-highlighted">
              {{ apiKey.key_prefix }}…
            </dd>
          </div>

          <div class="flex min-h-10 items-center justify-between gap-4 py-2">
            <dt class="text-muted">
              Created
            </dt>
            <dd class="text-end font-medium text-highlighted">
              <NuxtTime
                :datetime="apiKey.created_at"
                date-style="medium"
              />
              <span class="font-normal text-muted"> by {{ apiKey.created_by }}</span>
            </dd>
          </div>

          <div class="flex min-h-10 items-center justify-between gap-4 py-2">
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
          </div>

          <div class="flex min-h-10 items-center justify-between gap-4 py-2">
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
          </div>
        </dl>

        <section class="flex flex-col gap-2">
          <h3 class="text-xs font-medium text-muted">
            Actions
          </h3>

          <dl class="divide-y divide-default border-y border-default text-sm">
            <div
              v-for="group in actionGroups"
              :key="group.resource"
              class="flex min-h-10 items-start justify-between gap-4 py-2"
            >
              <dt class="pt-px text-muted">
                {{ group.label }}
              </dt>
              <dd class="flex flex-wrap justify-end gap-1">
                <UBadge
                  v-for="action in group.actions"
                  :key="action.id"
                  :label="action.name"
                  class="font-mono"
                />
              </dd>
            </div>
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
