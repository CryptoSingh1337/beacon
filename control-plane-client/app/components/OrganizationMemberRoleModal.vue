<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  organization: OrganizationWithRole
  member: OrganizationMember
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { setOrganizationMemberRole } = useOrganizationMembers()
const { user } = useUserSession()
const queryCache = useQueryCache()

const state = reactive<Partial<OrganizationMemberRoleInput>>({
  role: props.member.role
})

const roleItems = organizationRoleItems(props.organization)

const { mutate: save, isLoading } = useMutation({
  mutation: (body: OrganizationMemberRoleInput) => setOrganizationMemberRole(props.organization.key, props.member.user_id, body),
  onSuccess: async () => {
    notifySuccess('Role updated')
    await Promise.all([
      queryCache.invalidateQueries({ key: organizationMembersKey(props.organization.key) }),
      ...(props.member.user_id === user.value?.id
        ? [queryCache.invalidateQueries({ key: organizationsKey }), queryCache.invalidateQueries({ key: projectsKey })]
        : [])
    ])
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<OrganizationMemberRoleInput>) {
  if (event.data.role !== props.member.role) {
    save(event.data)
  } else {
    emit('close')
  }
}
</script>

<template>
  <UModal
    title="Change role"
    :description="`What ${member.name} can do in ${organization.name}.`"
  >
    <template #body>
      <UForm
        id="organization-member-role-form"
        :schema="organizationMemberRoleSchema"
        :state="state"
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
        form="organization-member-role-form"
        label="Save changes"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
