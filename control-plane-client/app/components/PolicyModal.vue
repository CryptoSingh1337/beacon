<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  policy?: Policy
  roles?: Role[]
  readonly?: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createPolicy, updatePolicy } = usePolicies()
const queryCache = useQueryCache()

const state = reactive({
  name: props.policy?.name,
  description: props.policy?.description ?? undefined,
  document: {
    schema: 'v1' as const,
    statements: props.policy ? copyStatements(props.policy.document.statements) : [newStatement()]
  }
})
const submitted = ref(false)

const { mutate: save, isLoading } = useMutation({
  mutation: (body: PolicyInput) => {
    const { projectKey, policy } = props
    return policy ? updatePolicy(projectKey, policy.id, { ...body, version: policy.version }) : createPolicy(projectKey, body)
  },
  onSuccess: async () => {
    notifySuccess(props.policy ? 'Policy updated' : 'Policy created')
    await Promise.all([
      queryCache.invalidateQueries({ key: policiesKey(props.projectKey) }),
      queryCache.invalidateQueries({ key: rolesKey(props.projectKey) })
    ])
    emit('close')
  },
  onError: (error) => {
    if (isVersionConflict(error)) {
      notifyError('This policy changed since you opened it. Open it again to edit the latest version.')
      emit('close')
    } else {
      notifyFailure(error)
    }
    return queryCache.invalidateQueries({ key: policiesKey(props.projectKey) })
  }
})

function onSubmit(event: FormSubmitEvent<PolicyInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    :title="readonly ? policy?.name : policy ? 'Edit policy' : 'New policy'"
    :description="readonly ? policy?.description ?? undefined : 'Each statement allows or denies actions on resources. Deny beats every Allow.'"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <div
        v-if="readonly"
        class="flex flex-col gap-5"
      >
        <dl class="divide-y divide-default border-y border-default text-sm">
          <div class="flex min-h-10 items-start justify-between gap-4 py-2">
            <dt class="pt-px text-muted">
              Used by
            </dt>
            <dd
              v-if="roles?.length"
              class="flex flex-wrap justify-end gap-1"
            >
              <UBadge
                v-for="role in roles"
                :key="role.id"
                :label="roleLabel(role.name)"
              />
            </dd>
            <dd
              v-else
              class="text-muted"
            >
              —
            </dd>
          </div>
        </dl>

        <PolicyStatementsField
          v-model="state.document.statements"
          :project-key="projectKey"
          disabled
        />
      </div>

      <UForm
        v-else
        id="policy-form"
        :schema="policySchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          v-if="policy"
          label="Used by"
          orientation="horizontal"
        >
          <div
            v-if="roles?.length"
            class="flex flex-wrap justify-end gap-1"
          >
            <UBadge
              v-for="role in roles"
              :key="role.id"
              :label="roleLabel(role.name)"
            />
          </div>
          <span
            v-else
            class="text-muted"
          >—</span>
        </UFormField>

        <UFormField
          label="Name"
          name="name"
          required
          :eager-validation="submitted"
        >
          <UInput
            v-model="state.name"
            placeholder="Release managers"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Description"
          name="description"
          hint="Optional"
          :eager-validation="submitted"
        >
          <UTextarea
            v-model="state.description"
            class="w-full"
          />
        </UFormField>

        <PolicyStatementsField
          v-model="state.document.statements"
          :project-key="projectKey"
        />
      </UForm>
    </template>

    <template #footer>
      <UButton
        v-if="readonly"
        label="Close"
        @click="emit('close')"
      />

      <template v-else>
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          @click="emit('close')"
        />

        <UButton
          type="submit"
          form="policy-form"
          :label="policy ? 'Save changes' : 'Create policy'"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
