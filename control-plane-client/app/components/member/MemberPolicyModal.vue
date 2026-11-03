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
const { setMemberPolicy } = useMembers()
const queryCache = useQueryCache()

const state = reactive<MemberPolicyInput>({
  document: {
    schema: 'v1',
    statements: props.member.policy ? copyStatements(props.member.policy.statements) : [newStatement()]
  }
})

const isOwner = props.member.roles.some(role => role.name === 'OWNER')

const { mutate: save, isLoading } = useMutation({
  mutation: (body: MemberPolicyInput) => setMemberPolicy(props.projectKey, props.member.user_id, { ...body, version: props.member.version }),
  onSuccess: async () => {
    notifySuccess('Inline policy saved')
    await Promise.all([
      queryCache.invalidateQueries({ key: membersKey(props.projectKey) }),
      queryCache.invalidateQueries({ key: projectAccessKey })
    ])
    emit('close')
  },
  onError: (error) => {
    if (isVersionConflict(error)) {
      notifyError(`${props.member.name} changed since you opened this. Open it again to edit the latest inline policy.`)
      emit('close')
    } else {
      notifyFailure(error)
    }
    return queryCache.invalidateQueries({ key: membersKey(props.projectKey) })
  }
})

function onSubmit(event: FormSubmitEvent<MemberPolicyInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    :title="member.policy ? 'Edit inline policy' : 'Add inline policy'"
    :description="`Applies to ${member.name} on top of their roles. Deny beats every Allow.`"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <UForm
        id="member-policy-form"
        :schema="memberPolicySchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
      >
        <p
          v-if="isOwner"
          class="flex items-center gap-1.5 text-sm text-muted"
        >
          <UIcon
            name="i-lucide-info"
            class="size-4 shrink-0"
          />
          Owners ignore Deny. It applies once {{ member.name }} is no longer an owner.
        </p>

        <PolicyStatementsField
          v-model="state.document.statements"
          :project-key="projectKey"
        />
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
        form="member-policy-form"
        label="Save changes"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
