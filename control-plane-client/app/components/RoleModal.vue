<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  policies: Policy[]
  role?: Role
  readonly?: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createRole, updateRole } = useRoles()
const queryCache = useQueryCache()

const state = reactive<Partial<RoleInput>>({
  name: props.role?.name,
  description: props.role?.description ?? undefined,
  policy_ids: props.role?.policies.map(policy => policy.id) ?? []
})
const submitted = ref(false)

const policyItems = props.policies.map(policy => ({ id: policy.id, label: policy.name, description: policy.description ?? undefined }))

const { mutate: save, isLoading } = useMutation({
  mutation: (body: RoleInput) => {
    const { projectKey, role } = props
    return role ? updateRole(projectKey, role.id, { ...body, version: role.version }) : createRole(projectKey, body)
  },
  onSuccess: async () => {
    notifySuccess(props.role ? 'Role updated' : 'Role created')
    await queryCache.invalidateQueries({ key: rolesKey(props.projectKey) })
    emit('close')
  },
  onError: (error) => {
    if (isVersionConflict(error)) {
      notifyError('This role changed since you opened it. Open it again to edit the latest version.')
      emit('close')
    } else {
      notifyFailure(error)
    }
    return queryCache.invalidateQueries({ key: rolesKey(props.projectKey) })
  }
})

function onSubmit(event: FormSubmitEvent<RoleInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    :title="readonly && role ? roleLabel(role.name) : role ? 'Edit role' : 'New role'"
    :description="readonly ? role?.description ?? undefined : 'Members with this role can do what its policies allow.'"
  >
    <template #body>
      <dl
        v-if="readonly"
        class="divide-y divide-default border-y border-default text-sm"
      >
        <div class="flex min-h-10 items-start justify-between gap-4 py-2">
          <dt class="pt-px text-muted">
            Policies
          </dt>
          <dd
            v-if="role?.policies.length"
            class="flex flex-wrap justify-end gap-1"
          >
            <UBadge
              v-for="policy in role.policies"
              :key="policy.id"
              :label="policy.name"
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

      <UForm
        v-else
        id="role-form"
        :schema="roleSchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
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

        <UFormField
          label="Policies"
          name="policy_ids"
        >
          <UCheckboxGroup
            v-model="state.policy_ids"
            :items="policyItems"
            value-key="id"
            variant="table"
          />
        </UFormField>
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
          form="role-form"
          :label="role ? 'Save changes' : 'Create role'"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
