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
      <dl class="grid gap-4 text-sm sm:grid-cols-2">
        <div>
          <dt class="font-medium text-default">
            Roles
          </dt>
          <dd class="mt-1 flex flex-wrap gap-1">
            <UBadge
              v-for="role in member.roles"
              :key="role.id"
              :label="roleLabel(role.name)"
            />
          </dd>
        </div>

        <div>
          <dt class="font-medium text-default">
            Joined
          </dt>
          <dd class="mt-1 text-highlighted">
            <NuxtTime
              :datetime="member.joined_at"
              date-style="medium"
            />
          </dd>
        </div>

        <div class="sm:col-span-2">
          <dt class="font-medium text-default">
            Inline policy
          </dt>
          <dd
            v-if="statements.length"
            class="mt-1 flex flex-col gap-3"
          >
            <p
              v-if="isOwner"
              class="flex items-center gap-1.5 text-muted"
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
          </dd>
          <dd
            v-else
            class="mt-1 text-muted"
          >
            None. {{ member.name }} can do only what their roles allow.
          </dd>
        </div>
      </dl>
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
