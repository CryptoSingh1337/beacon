<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectId: number
  invitation?: Invitation
}>()

const emit = defineEmits<{
  close: [sent: boolean]
}>()

const { call, notifySuccess, notifyError } = useApi()
const { createInvitation } = useInvitations()
const form = useTemplateRef('form')

const state = reactive<Partial<InvitationInput>>({
  email: props.invitation?.email,
  role: props.invitation?.role ?? 'VIEWER'
})

const roleItems = roles.map(role => ({ value: role, ...roleDetails[role] }))

async function onSubmit(event: FormSubmitEvent<InvitationInput>) {
  const { ok, data } = await call(() => createInvitation(props.projectId, event.data))
  if (!ok) {
    return
  }
  if (data.email_sent) {
    notifySuccess(props.invitation ? 'Invitation resent' : 'Invitation sent')
  } else {
    notifyError('The invitation was saved but the email could not be sent. Resend it to try again.')
  }
  emit('close', true)
}
</script>

<template>
  <UModal
    :title="invitation ? 'Resend invitation' : 'Invite member'"
    :description="invitation ? 'Sends a new link. The old one stops working.' : 'They get an email with a link to join. It expires in 7 days.'"
  >
    <template #body>
      <UForm
        id="invitation-form"
        ref="form"
        :schema="invitationSchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
      >
        <UFormField
          label="Email"
          name="email"
          required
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
        @click="emit('close', false)"
      />

      <UButton
        type="submit"
        form="invitation-form"
        :label="invitation ? 'Resend invitation' : 'Send invitation'"
        :loading="form?.loading"
      />
    </template>
  </UModal>
</template>
