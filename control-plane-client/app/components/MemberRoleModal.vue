<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  member: Member
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { updateMemberRole } = useMembers()
const queryCache = useQueryCache()

const state = reactive<Partial<MemberRoleInput>>({
  role: props.member.role
})

const roleItems = roles.map(role => ({ value: role, ...roleDetails[role] }))

const { mutate: save, isLoading } = useMutation({
  mutation: (body: MemberRoleInput) => updateMemberRole(props.projectKey, props.member.user_id, body),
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
  save(event.data)
}
</script>

<template>
  <UModal
    title="Change role"
    :description="`Choose what ${member.name} can do in the project.`"
  >
    <template #body>
      <UForm
        id="member-role-form"
        :schema="memberRoleSchema"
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
        form="member-role-form"
        label="Save changes"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
