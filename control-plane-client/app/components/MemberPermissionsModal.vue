<script setup lang="ts">
type Choice = Effect | 'ROLE'

const props = defineProps<{
  projectKey: string
  member: Member
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { addMemberPermissions, removeMemberPermissions } = useMembers()
const { permissionsQuery } = usePermissions()
const queryCache = useQueryCache()
const { data: permissions, error, refetch } = useQuery(permissionsQuery())

const choiceItems: { label: string, value: Choice }[] = [
  { label: 'Role default', value: 'ROLE' },
  { label: 'Allow', value: 'ALLOW' },
  { label: 'Deny', value: 'DENY' }
]
const choices = reactive(new Map<number, Choice>())

function savedChoice(permissionId: number): Choice {
  return props.member.overrides.find(override => override.permission_id === permissionId)?.effect ?? 'ROLE'
}

const { mutate: save, isLoading } = useMutation({
  mutation: async (changed: [number, Choice][]) => {
    const { projectKey, member } = props
    const overrides = changed.flatMap(([permissionId, choice]) => choice === 'ROLE' ? [] : [{ permission_id: permissionId, effect: choice }])
    const removed = changed.filter(([, choice]) => choice === 'ROLE').map(([permissionId]) => permissionId)
    if (overrides.length) {
      await addMemberPermissions(projectKey, member.user_id, { overrides })
    }
    if (removed.length) {
      await removeMemberPermissions(projectKey, member.user_id, removed)
    }
  },
  onSuccess: async () => {
    notifySuccess('Permissions updated')
    await Promise.all([
      queryCache.invalidateQueries({ key: membersKey(props.projectKey) }),
      queryCache.invalidateQueries({ key: projectAccessKey })
    ])
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit() {
  const changed = [...choices].filter(([permissionId, choice]) => choice !== savedChoice(permissionId))
  if (changed.length) {
    save(changed)
  } else {
    emit('close')
  }
}
</script>

<template>
  <UModal
    title="Edit permissions"
    :description="`Allow or deny permissions on top of ${member.name}'s role.`"
  >
    <template #body>
      <form
        id="member-permissions-form"
        class="flex flex-col gap-4"
        @submit.prevent="onSubmit"
      >
        <p
          v-if="member.role === 'OWNER'"
          class="flex items-center gap-1.5 text-sm text-muted"
        >
          <UIcon
            name="i-lucide-info"
            class="size-4 shrink-0"
          />
          Owners ignore Deny. It applies once {{ member.name }} is no longer an owner.
        </p>

        <UAlert
          v-if="error"
          title="Couldn't load the permissions"
          color="error"
          variant="subtle"
          :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
        />

        <ul
          v-else
          class="divide-y divide-default border border-default"
        >
          <template v-if="permissions">
            <li
              v-for="permission in permissions"
              :key="permission.id"
              class="flex items-center justify-between gap-4 px-4 py-3"
            >
              <div class="min-w-0">
                <p class="font-mono text-sm text-highlighted">
                  {{ permission.name }}
                </p>
                <p class="text-sm text-muted">
                  {{ permission.description }}
                </p>
              </div>
              <USelect
                :model-value="choices.get(permission.id) ?? savedChoice(permission.id)"
                :items="choiceItems"
                :aria-label="`Override for ${permission.name}`"
                class="w-36 shrink-0"
                @update:model-value="choices.set(permission.id, $event)"
              />
            </li>
          </template>
          <template v-else>
            <li
              v-for="index in 5"
              :key="index"
              class="flex items-center justify-between gap-4 px-4 py-3"
            >
              <USkeleton class="h-10 flex-1" />
              <USkeleton class="h-8 w-36" />
            </li>
          </template>
        </ul>
      </form>
    </template>

    <template #footer>
      <UButton
        label="Cancel"
        color="neutral"
        variant="subtle"
        @click="emit('close')"
      />

      <UButton
        type="submit"
        form="member-permissions-form"
        label="Save changes"
        :disabled="!permissions"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
