<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

type EnvironmentChoice = EnvironmentRole | 'PROJECT'

const props = defineProps<{
  projectKey: string
  member: Member
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { updateMemberRole, setMemberEnvironmentRole, removeMemberEnvironmentRole } = useMembers()
const { environmentsQuery } = useEnvironments()
const queryCache = useQueryCache()
const { data: environments } = useQuery(environmentsQuery(props.projectKey))

const state = reactive<Partial<MemberRoleInput>>({
  role: props.member.role
})
const environmentChoices = reactive(new Map<number, EnvironmentChoice>())

const roleItems = roles.map(role => ({ value: role, ...roleDetails[role] }))
const environmentChoiceItems: { label: string, value: EnvironmentChoice }[] = [
  { label: 'Project role', value: 'PROJECT' },
  ...environmentRoles.map(role => ({ label: roleDetails[role].label, value: role }))
]

function savedEnvironmentChoice(environmentId: number): EnvironmentChoice {
  return props.member.environments.find(environment => environment.environment_id === environmentId)?.role ?? 'PROJECT'
}

function environmentChoice(environmentId: number) {
  return environmentChoices.get(environmentId) ?? savedEnvironmentChoice(environmentId)
}

const { mutate: save, isLoading } = useMutation({
  mutation: async ({ role, changed }: { role: Role, changed: [number, EnvironmentChoice][] }) => {
    const { projectKey, member } = props
    if (role !== member.role) {
      await updateMemberRole(projectKey, member.user_id, { role })
    }
    for (const [environmentId, choice] of changed) {
      if (choice === 'PROJECT') {
        await removeMemberEnvironmentRole(projectKey, member.user_id, environmentId)
      } else {
        await setMemberEnvironmentRole(projectKey, member.user_id, environmentId, { role: choice })
      }
    }
  },
  onSuccess: async () => {
    notifySuccess('Role updated')
    await Promise.all([
      queryCache.invalidateQueries({ key: membersKey(props.projectKey) }),
      queryCache.invalidateQueries({ key: projectAccessKey })
    ])
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<MemberRoleInput>) {
  const changed = [...environmentChoices].filter(([environmentId, choice]) => choice !== savedEnvironmentChoice(environmentId))
  if (event.data.role !== props.member.role || changed.length) {
    save({ role: event.data.role, changed })
  } else {
    emit('close')
  }
}
</script>

<template>
  <UModal
    title="Change role"
    :description="`Choose what ${member.name} can do in the project.`"
    :ui="environments?.length ? { content: 'sm:max-w-2xl' } : undefined"
  >
    <template #body>
      <UForm
        id="member-role-form"
        :schema="memberRoleSchema"
        :state="state"
        class="flex flex-col gap-6"
        @submit="onSubmit"
      >
        <UFormField
          label="Role"
          name="role"
          required
        >
          <URadioGroup
            v-model="state.role"
            :items="roleItems"
            variant="table"
          />
        </UFormField>

        <UFormField
          v-if="environments?.length"
          label="Environments"
          description="An environment role replaces the project role there."
        >
          <ul class="divide-y divide-default border border-default">
            <li
              v-for="environment in environments"
              :key="environment.id"
              class="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:gap-4"
            >
              <p class="min-w-0 flex-1 truncate text-sm font-medium text-highlighted">
                {{ environment.name }}
              </p>
              <URadioGroup
                :model-value="environmentChoice(environment.id)"
                :items="environmentChoiceItems"
                :aria-label="`Role in ${environment.name}`"
                variant="table"
                orientation="horizontal"
                indicator="hidden"
                size="xs"
                :ui="{ item: 'px-3 py-1.5' }"
                class="shrink-0"
                @update:model-value="environmentChoices.set(environment.id, $event)"
              />
            </li>
          </ul>
        </UFormField>
      </UForm>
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
        form="member-role-form"
        label="Save changes"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
