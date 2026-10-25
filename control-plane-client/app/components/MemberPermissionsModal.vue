<script setup lang="ts">
type Choice = Effect | 'ROLE'
type Scope = number | 'PROJECT'

const props = defineProps<{
  projectKey: string
  member: Member
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { addMemberPermissions, removeMemberPermissions, addMemberEnvironmentPermissions, removeMemberEnvironmentPermissions } = useMembers()
const { permissionsQuery } = usePermissions()
const { environmentsQuery } = useEnvironments()
const queryCache = useQueryCache()
const { data: permissions, error, refetch } = useQuery(permissionsQuery())
const { data: environments } = useQuery(environmentsQuery(props.projectKey))

const choiceItems: { label: string, value: Choice }[] = [
  { label: 'Role', value: 'ROLE' },
  { label: 'Allow', value: 'ALLOW' },
  { label: 'Deny', value: 'DENY' }
]
const choices = reactive(new Map<Scope, Map<number, Choice>>())
const filter = ref('')
const scope = ref<Scope>('PROJECT')

const scopeItems = computed<{ label: string, value: Scope }[]>(() => [
  { label: 'Project', value: 'PROJECT' },
  ...(environments.value ?? []).map(environment => ({ label: environment.name, value: environment.id }))
])

const scopeEnvironment = computed(() => environments.value?.find(environment => environment.id === scope.value))

const scopeRole = computed(() => props.member.environments.find(environment => environment.environment_id === scope.value)?.role ?? props.member.role)

const description = computed(() => {
  const where = scopeEnvironment.value ? ` in ${scopeEnvironment.value.name}` : ''
  return `Each permission follows ${props.member.name}'s ${roleDetails[scopeRole.value].label} role${where} unless you allow or deny it.`
})

const groups = computed(() => {
  const query = filter.value.trim().toLowerCase()
  const scoped = (permissions.value ?? []).filter(permission => scope.value === 'PROJECT' || permission.subject_type === 'ENVIRONMENT')
  return groupPermissions(scoped)
    .map(group => ({
      ...group,
      permissions: group.permissions.filter(permission => [group.label, permission.name].join(' ').toLowerCase().includes(query))
    }))
    .filter(group => group.permissions.length)
})

function savedOverrides(scope: Scope) {
  if (scope === 'PROJECT') {
    return props.member.overrides
  }
  return props.member.environments.find(environment => environment.environment_id === scope)?.overrides ?? []
}

function savedChoice(scope: Scope, permissionId: number): Choice {
  return savedOverrides(scope).find(override => override.permission_id === permissionId)?.effect ?? 'ROLE'
}

function choice(permissionId: number) {
  return choices.get(scope.value)?.get(permissionId) ?? savedChoice(scope.value, permissionId)
}

function setChoice(permissionId: number, choice: Choice) {
  if (!choices.has(scope.value)) {
    choices.set(scope.value, new Map())
  }
  choices.get(scope.value)!.set(permissionId, choice)
}

function choiceColor(choice: Choice) {
  return choice === 'ALLOW' ? 'success' : choice === 'DENY' ? 'error' : 'neutral'
}

async function saveScope(scope: Scope, changed: [number, Choice][]) {
  const { projectKey, member } = props
  const overrides = changed.flatMap(([permissionId, choice]) => choice === 'ROLE' ? [] : [{ permission_id: permissionId, effect: choice }])
  const removed = changed.filter(([, choice]) => choice === 'ROLE').map(([permissionId]) => permissionId)
  if (overrides.length) {
    await (scope === 'PROJECT'
      ? addMemberPermissions(projectKey, member.user_id, { overrides })
      : addMemberEnvironmentPermissions(projectKey, member.user_id, scope, { overrides }))
  }
  if (removed.length) {
    await (scope === 'PROJECT'
      ? removeMemberPermissions(projectKey, member.user_id, removed)
      : removeMemberEnvironmentPermissions(projectKey, member.user_id, scope, removed))
  }
}

const { mutate: save, isLoading } = useMutation({
  mutation: async (changed: Map<Scope, [number, Choice][]>) => {
    for (const [scope, scopeChanged] of changed) {
      await saveScope(scope, scopeChanged)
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
  const changed = new Map<Scope, [number, Choice][]>()
  for (const [scope, scopeChoices] of choices) {
    const scopeChanged = [...scopeChoices].filter(([permissionId, choice]) => choice !== savedChoice(scope, permissionId))
    if (scopeChanged.length) {
      changed.set(scope, scopeChanged)
    }
  }
  if (changed.size) {
    save(changed)
  } else {
    emit('close')
  }
}
</script>

<template>
  <UModal
    title="Edit permissions"
    :description="description"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <form
        id="member-permissions-form"
        class="flex flex-col gap-4"
        @submit.prevent="onSubmit"
      >
        <p
          v-if="scopeRole === 'OWNER'"
          class="flex items-center gap-1.5 text-sm text-muted"
        >
          <UIcon
            name="i-lucide-info"
            class="size-4 shrink-0"
          />
          Owners ignore Deny. It applies once {{ member.name }} is no longer an owner.
        </p>

        <p
          v-if="scopeEnvironment"
          class="flex items-center gap-1.5 text-sm text-muted"
        >
          <UIcon
            name="i-lucide-info"
            class="size-4 shrink-0"
          />
          Allow and Deny set on the project also apply here.
        </p>

        <UAlert
          v-if="error"
          title="Couldn't load the permissions"
          color="error"
          variant="subtle"
          :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
        />

        <template v-else>
          <div class="flex flex-col gap-2 sm:flex-row">
            <USelect
              v-if="environments?.length"
              v-model="scope"
              :items="scopeItems"
              icon="i-lucide-layers"
              aria-label="Where the overrides apply"
              class="sm:w-48"
            />
            <UInput
              v-model="filter"
              icon="i-lucide-search"
              placeholder="Filter permissions"
              aria-label="Filter permissions"
              class="w-full"
              @keydown.enter.prevent
            />
          </div>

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
                    @update:model-value="setChoice(permission.id, $event)"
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
