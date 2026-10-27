<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: [organization?: Organization]
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { createOrganization } = useOrganizations()
const queryCache = useQueryCache()

const state = reactive<Partial<OrganizationInput>>({})
const submitted = ref(false)

const { mutate: create, isLoading } = useMutation({
  mutation: createOrganization,
  onSuccess: async (organization) => {
    notifySuccess('Organization created')
    await queryCache.invalidateQueries({ key: organizationsKey })
    emit('close', organization)
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<OrganizationInput>) {
  create(event.data)
}
</script>

<template>
  <UModal
    title="New organization"
    description="An organization holds projects and the people who work on them."
  >
    <template #body>
      <UForm
        id="organization-form"
        :schema="organizationSchema"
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
            placeholder="Acme"
            class="w-full"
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
        form="organization-form"
        label="Create organization"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
