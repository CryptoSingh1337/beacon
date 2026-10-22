<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectId: number
}>()

const emit = defineEmits<{
  close: [sent: boolean]
}>()

const { call, notifySuccess, notifyError } = useApi()
const { createInvitation } = useInvitations()

const state = reactive<Partial<InvitationInput>>({
  role: 'VIEWER'
})

async function onSubmit(event: FormSubmitEvent<InvitationInput>) {
  const { ok, data } = await call(() => createInvitation(props.projectId, event.data))
  if (!ok) {
    return
  }
  if (data.email_sent) {
    notifySuccess('Invitation sent')
  } else {
    notifyError('The invitation was saved but the email could not be sent. Invite them again to retry.')
  }
  emit('close', true)
}
</script>

<template>
  <UModal
    title="Invite member"
    description="They get an email with a link to join. It expires in 7 days."
  >
    <template #body>
      <UForm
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
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Role"
          name="role"
          required
        >
          <USelect
            v-model="state.role"
            :items="roles"
            class="w-full"
          />
        </UFormField>

        <UButton
          type="submit"
          label="Send invitation"
          class="self-end"
          loading-auto
        />
      </UForm>
    </template>
  </UModal>
</template>
