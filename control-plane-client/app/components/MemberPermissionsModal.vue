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
  { label: 'Role', value: 'ROLE' },
  { label: 'Allow', value: 'ALLOW' },
  { label: 'Deny', value: 'DENY' }
]
const choices = reactive(new Map<number, Choice>())
const filter = ref('')

const groups = computed(() => {
  const query = filter.value.trim().toLowerCase()
  return groupPermissions(permissions.value ?? [])
    .map(group => ({
      ...group,
      permissions: group.permissions.filter(permission => [group.label, permission.name].join(' ').toLowerCase().includes(query))
    }))
    .filter(group => group.permissions.length)
})

function savedChoice(permissionId: number): Choice {
  return props.member.overrides.find(override => override.permission_id === permissionId)?.effect ?? 'ROLE'
}

function choice(permissionId: number) {
  return choices.get(permissionId) ?? savedChoice(permissionId)
}

function choiceColor(choice: Choice) {
  return choice === 'ALLOW' ? 'success' : choice === 'DENY' ? 'error' : 'neutral'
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
    :description="`Each permission follows ${member.name}'s ${roleDetails[member.role].label} role unless you allow or deny it.`"
    :ui="{ content: 'sm:max-w-2xl' }"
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

        <template v-else>
          <UInput
            v-model="filter"
            icon="i-lucide-search"
            placeholder="Filter permissions"
            aria-label="Filter permissions"
            class="w-full"
            @keydown.enter.prevent
          />

          <template v-if="permissions">
            <section
              v-for="group in groups"
              :key="group.resource"
              class="border border-default"
            >
              <h3 class="border-b border-default bg-muted/40 px-4 py-2.5 font-mono text-[11px] text-muted">
                {{ group.label }}
              </h3>

              <ul class="divide-y divide-default">
                <li
                  v-for="permission in group.permissions"
                  :key="permission.id"
                  class="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:gap-4"
                >
                  <div class="min-w-0 flex-1">
                    <p class="font-mono text-sm text-highlighted">
                      {{ permission.name }}
                    </p>
                    <p class="text-sm text-muted">
                      {{ permission.description }}
                    </p>
                  </div>
                  <URadioGroup
                    :model-value="choice(permission.id)"
                    :items="choiceItems"
                    :color="choiceColor(choice(permission.id))"
                    :aria-label="`Override for ${permission.name}`"
                    variant="table"
                    orientation="horizontal"
                    indicator="hidden"
                    size="xs"
                    :ui="{ item: 'px-3 py-1.5' }"
                    class="shrink-0"
                    @update:model-value="choices.set(permission.id, $event)"
                  />
                </li>
              </ul>
            </section>

            <UEmpty
              v-if="!groups.length"
              icon="i-lucide-search-x"
              title="No matching permissions"
              description="Try part of a permission's name."
              :actions="[{ label: 'Clear filter', color: 'neutral', variant: 'subtle', onClick: () => { filter = '' } }]"
            />
          </template>

          <ul
            v-else
            class="divide-y divide-default border border-default"
          >
            <li
              v-for="index in 5"
              :key="index"
              class="flex items-center justify-between gap-4 px-4 py-3"
            >
              <USkeleton class="h-10 flex-1" />
              <USkeleton class="h-8 w-44" />
            </li>
          </ul>
        </template>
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
