<script setup lang="ts">
const { projectKey, member, canEdit } = defineProps<{
  projectKey: string
  member: Member
  canEdit: boolean
}>()

const emit = defineEmits<{
  close: [action?: 'roles' | 'policy']
}>()

const statements = computed(() => member.policy?.statements ?? [])
const isOwner = computed(() => member.roles.some(role => role.name === 'OWNER'))
</script>

<template>
  <UModal
    :title="member.name"
    :description="member.email"
    :ui="{ content: 'sm:max-w-2xl', footer: 'flex-wrap' }"
  >
    <template #body>
      <div class="flex flex-col gap-5">
        <dl class="divide-y divide-default border-y border-default text-sm">
          <div class="flex min-h-10 items-start justify-between gap-4 py-2">
            <dt class="pt-px text-muted">
              Roles
            </dt>
            <dd class="flex flex-wrap justify-end gap-1">
              <UBadge
                v-for="role in member.roles"
                :key="role.id"
                :label="roleLabel(role.name)"
              />
            </dd>
          </div>

          <div class="flex min-h-10 items-center justify-between gap-4 py-2">
            <dt class="text-muted">
              Joined
            </dt>
            <dd class="font-medium text-highlighted">
              <NuxtTime
                :datetime="member.joined_at"
                date-style="medium"
              />
            </dd>
          </div>
        </dl>

        <section class="flex flex-col gap-2">
          <h3 class="text-xs font-medium text-muted">
            Inline policy
          </h3>

          <template v-if="statements.length">
            <p
              v-if="isOwner"
              class="flex items-center gap-1.5 text-sm text-muted"
            >
              <UIcon
                name="i-lucide-info"
                class="size-4 shrink-0"
              />
              Owners ignore Deny. It applies once {{ member.name }} is no longer an owner.
            </p>

            <PolicyStatementsField
              :model-value="statements"
              :project-key="projectKey"
              disabled
            />
          </template>

          <p
            v-else
            class="text-sm text-muted"
          >
            None. {{ member.name }} can do only what their roles allow.
          </p>
        </section>
      </div>
    </template>

    <template #footer>
      <template v-if="canEdit">
        <UButton
          label="Change roles"
          icon="i-lucide-user-cog"
          color="neutral"
          variant="outline"
          @click="emit('close', 'roles')"
        />
        <UButton
          :label="member.policy ? 'Edit inline policy' : 'Add inline policy'"
          icon="i-lucide-shield"
          color="neutral"
          variant="outline"
          @click="emit('close', 'policy')"
        />
      </template>

      <UButton
        label="Close"
        @click="emit('close')"
      />
    </template>
  </UModal>
</template>
