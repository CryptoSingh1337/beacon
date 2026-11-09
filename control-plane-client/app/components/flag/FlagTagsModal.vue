<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const { project, environment, flag } = defineProps<{
  project: Project
  environment: Environment
  flag: Flag
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure, notifyChangeRequest } = useNotify()
const { patchFlag } = useFlags()
const queryCache = useQueryCache()

const state = reactive<FlagTagsInput>({
  tags: [...flag.tags],
  temporary: flag.temporary
})
const submitted = ref(false)

const { mutate: save, isLoading } = useMutation({
  mutation: (body: FlagTagsInput) => patchFlag(project.key, environment.id, flag.id, body),
  onSuccess: async (result) => {
    if (isChangeRequest(result)) {
      notifyChangeRequest(project.key, result)
      await queryCache.invalidateQueries({ key: changeRequestsKey(project.key) })
    } else {
      notifySuccess('Flag updated')
      await queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
    }
    emit('close')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<FlagTagsInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    title="Edit tags"
    :description="environment.protected
      ? `Tags and lifetime of ${flag.name} in ${environment.name}, which is protected, so changes wait for approval.`
      : `Tags and lifetime of ${flag.name} in ${environment.name}. Saving doesn't change its version.`"
  >
    <template #body>
      <UForm
        id="flag-tags-form"
        :schema="flagTagsSchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          label="Tags"
          name="tags"
          help="Lowercase letters, digits, _ and -."
          :eager-validation="submitted"
        >
          <FlagTagsField
            v-model="state.tags"
            :project="project"
            :environment="environment"
          />
        </UFormField>

        <UFormField
          label="Lifetime"
          name="temporary"
        >
          <URadioGroup
            v-model="state.temporary"
            :items="flagLifetimeItems"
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
        form="flag-tags-form"
        :label="environment.protected ? 'Request approval' : 'Save changes'"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
