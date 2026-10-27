<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  organization: OrganizationWithRole
  invitation?: OrganizationInvitation
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createOrganizationInvitation } = useOrganizationInvitations()
const queryCache = useQueryCache()

const state = reactive<Partial<OrganizationInvitationInput>>({
  email: props.invitation?.email,
  role: props.invitation?.role ?? 'MEMBER'
})
const submitted = ref(false)

const roleItems = organizationRoleItems(props.organization.role === 'OWNER')

const { mutate: send, isLoading } = useMutation({
  mutation: (body: OrganizationInvitationInput) => createOrganizationInvitation(props.organization.key, body),
  onSuccess: async (invitation) => {
    if (invitation.email_sent) {
      notifySuccess(props.invitation ? 'Invitation resent' : 'Invitation sent')
    } else {
      notifyError('The invitation was saved but the email could not be sent. Resend it to try again.')
    }
    await queryCache.invalidateQueries({ key: organizationInvitationsKey(props.organization.key) })
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<OrganizationInvitationInput>) {
  send(event.data)
}
</script>

<template>
  <UModal
    :title="invitation ? 'Resend invitation' : 'Invite member'"
    :description="invitation ? 'Sends a new link. The old one stops working.' : `They get an email with a link to join ${organization.name}. It expires in 7 days.`"
  >
    <template #body>
      <UForm
        id="organization-invitation-form"
        :schema="organizationInvitationSchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          label="Email"
          name="email"
          required
          :eager-validation="submitted"
        >
          <UInput
            v-model="state.email"
            type="email"
            placeholder="teammate@example.com"
            :disabled="!!invitation"
            class="w-full"
          />
        </UFormField>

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
        form="organization-invitation-form"
        :label="invitation ? 'Resend invitation' : 'Send invitation'"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
