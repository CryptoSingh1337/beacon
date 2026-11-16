<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  member: Member
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { setMemberRoles } = useMembers()
const { rolesQuery } = useRoles()
const queryCache = useQueryCache()
const { data: roles, error, refetch } = useQuery(rolesQuery(props.projectKey))

const savedRoleIds = props.member.roles.map(role => role.id)
const state = reactive<Partial<MemberRolesInput>>({
  role_ids: [...savedRoleIds]
})

const roleItems = computed(() => (roles.value ?? []).map(role => ({
  id: role.id,
  label: roleLabel(role.name),
  description: role.description ?? undefined
})))

const { mutate: save, isLoading } = useMutation({
  mutation: (body: MemberRolesInput) => setMemberRoles(props.projectKey, props.member.user_id, { ...body, version: props.member.version }),
  onSuccess: async () => {
    notifySuccess('Roles updated')
    await Promise.all([
      queryCache.invalidateQueries({ key: membersKey(props.projectKey) }),
      queryCache.invalidateQueries({ key: projectAccessKey })
    ])
    emit('close')
  },
  onError: (error) => {
    if (isVersionConflict(error)) {
      notifyError(`${props.member.name} changed since you opened this. Open it again to edit the latest roles.`)
      emit('close')
    } else {
      notifyFailure(error)
    }
    return queryCache.invalidateQueries({ key: membersKey(props.projectKey) })
  }
})

function onSubmit(event: FormSubmitEvent<MemberRolesInput>) {
  const { role_ids: roleIds } = event.data
  if (roleIds.length !== savedRoleIds.length || roleIds.some(roleId => !savedRoleIds.includes(roleId))) {
    save(event.data)
  } else {
    emit('close')
  }
}
</script>

<template>
  <UModal
    title="Change roles"
    :description="`${member.name} can do what any of their roles allows.`"
  >
    <template #body>
      <UForm
        id="member-roles-form"
        :schema="memberRolesSchema"
        :state="state"
        @submit="onSubmit"
      >
        <UFormField
          label="Roles"
          name="role_ids"
          :help="`A member holds up to ${maxMemberRoles} roles.`"
          required
        >
          <UAlert
            v-if="error"
            title="Couldn't load the roles"
            color="error"
            variant="subtle"
            :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
          />

          <UCheckboxGroup
            v-else-if="roles"
            v-model="state.role_ids"
            :items="roleItems"
            :max="maxMemberRoles"
            value-key="id"
            variant="table"
          />

          <div
            v-else
            class="flex flex-col gap-2"
          >
            <USkeleton
              v-for="index in 3"
              :key="index"
              class="h-12"
            />
          </div>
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
        form="member-roles-form"
        label="Save changes"
        :disabled="!roles"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
