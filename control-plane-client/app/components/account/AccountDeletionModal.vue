<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { accountDeletionQuery, deleteAccount } = useAuth()
const { totpQuery } = useTotp()
const { user, clear } = useUserSession()
const { data: deletion, error, refetch } = useQuery(accountDeletionQuery())
const { data: totp } = useQuery(totpQuery())

const state = reactive<Partial<TotpCode>>({})
const typed = ref('')
const submitted = ref(false)
const confirmable = computed(() => deletion.value && totp.value && typed.value === user.value?.email)

const { mutate: remove, isLoading } = useMutation({
  mutation: deleteAccount,
  onSuccess: async () => {
    notifySuccess('Account deleted')
    await clear()
    emit('close')
    await navigateTo('/')
  },
  onError: notifyFailure
})

function counts(organization: SoleOwnedOrganization) {
  const members = `${organization.member_count} ${organization.member_count === 1 ? 'member' : 'members'}`
  const projects = `${organization.project_count} ${organization.project_count === 1 ? 'project' : 'projects'}`
  return `${members} · ${projects}`
}

function onSubmit(event: FormSubmitEvent<Partial<TotpCode>>) {
  if (confirmable.value) {
    remove({ code: event.data.code })
  }
}
</script>

<template>
  <UModal
    title="Delete your account?"
    description="You'll be signed out everywhere, your personal API keys stop working, and you leave every organization you're in. This can't be undone."
  >
    <template #body>
      <div class="flex flex-col gap-5">
        <UAlert
          v-if="error"
          title="Couldn't load what's deleted with your account"
          :description="error.message"
          color="error"
          variant="subtle"
          :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
        />
        <div
          v-else-if="deletion?.organizations.length"
          class="overflow-hidden rounded-md border border-default"
        >
          <p class="border-b border-default bg-muted/40 px-4 py-2.5 text-xs font-medium text-muted">
            Deleted with their projects, as you're their only owner
          </p>
          <ul class="divide-y divide-default">
            <li
              v-for="organization in deletion.organizations"
              :key="organization.id"
              class="px-4 py-2.5"
            >
              <UUser
                :name="organization.name"
                :description="counts(organization)"
                :avatar="tileAvatar(organization)"
              />
            </li>
          </ul>
        </div>
        <p
          v-else-if="deletion"
          class="text-sm text-muted"
        >
          No organization is deleted: each one you own has another owner.
        </p>

        <UForm
          id="account-deletion-form"
          :schema="totp?.enabled ? totpCodeSchema : undefined"
          :state="state"
          class="flex flex-col gap-4"
          @submit="onSubmit"
          @error="submitted = true"
        >
          <UFormField :label="`Type ${user?.email} to confirm`">
            <UInput
              v-model="typed"
              autocomplete="off"
              spellcheck="false"
              :ui="{ base: 'font-mono' }"
              class="w-full"
            />
          </UFormField>

          <UFormField
            v-if="totp?.enabled"
            label="Code"
            name="code"
            description="The 6-digit code from your authenticator app, or one of your recovery codes."
            required
            :eager-validation="submitted"
          >
            <UInput
              v-model="state.code"
              placeholder="123456"
              autocomplete="one-time-code"
              spellcheck="false"
              :ui="{ base: 'font-mono' }"
              class="w-full"
            />
          </UFormField>
        </UForm>
      </div>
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
        form="account-deletion-form"
        label="Delete account"
        color="error"
        :disabled="!confirmable"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
