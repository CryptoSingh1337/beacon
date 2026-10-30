<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  project: Project
  invitation?: Invitation
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { invitationRolesQuery, createInvitation } = useInvitations()
const queryCache = useQueryCache()
const { data: roles, error, refetch } = useQuery(invitationRolesQuery(props.project.key))

const state = reactive<Partial<InvitationInput>>({
  email: props.invitation?.email,
  role_id: props.invitation?.role_id
})
const submitted = ref(false)

watch(roles, (roles) => {
  if (roles && !roles.some(role => role.id === state.role_id)) {
    state.role_id = roles.find(role => role.name === 'VIEWER')?.id
  }
}, { immediate: true })

const roleItems = computed(() => (roles.value ?? [])
  .map(role => ({ value: role.id, label: roleLabel(role.name), description: role.description ?? undefined })))

const { mutate: send, isLoading } = useMutation({
  mutation: (body: InvitationInput) => createInvitation(props.project.key, body),
  onSuccess: async (invitation) => {
    if (invitation.email_sent) {
      notifySuccess(props.invitation ? 'Invitation resent' : 'Invitation sent')
    } else {
      notifyError('The invitation was saved but the email could not be sent. Resend it to try again.')
    }
    await queryCache.invalidateQueries({ key: invitationsKey(props.project.key) })
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<InvitationInput>) {
  send(event.data)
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
        :schema="invitationSchema"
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
          name="role_id"
          required
        >
          <UAlert
            v-if="error"
            title="Couldn't load the roles"
            color="error"
            variant="subtle"
            :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
          />

          <UAlert
            v-else-if="roles && !roles.length"
            title="You can't invite with any role"
            description="Each of the project's roles grants something you don't have."
            icon="i-lucide-info"
            variant="subtle"
          />

          <URadioGroup
            v-else-if="roles"
            v-model="state.role_id"
            :items="roleItems"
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
        form="invitation-form"
        :label="invitation ? 'Resend invitation' : 'Send invitation'"
        :disabled="!roleItems.length"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
