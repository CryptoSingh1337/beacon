<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  attribute?: ContextAttribute
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createAttribute, updateAttribute } = useAttributes()
const queryCache = useQueryCache()

const state = reactive<Partial<AttributeInput>>({
  path: props.attribute?.path,
  type: props.attribute?.type ?? 'STRING',
  description: props.attribute?.description ?? undefined,
  allowed_values: [...props.attribute?.allowed_values ?? []],
  identifier: props.attribute?.identifier ?? false
})
const submitted = ref(false)

watch(() => state.type, (type) => {
  if (type && !canHaveAllowedValues(type)) {
    state.allowed_values = []
  }
  if (type && !canBeIdentifier(type)) {
    state.identifier = false
  }
})

const { mutate: save, isLoading } = useMutation({
  mutation: (body: AttributeInput) => {
    const { projectKey, attribute } = props
    return attribute
      ? updateAttribute(projectKey, attribute.id, { ...body, version: attribute.version })
      : createAttribute(projectKey, body)
  },
  onSuccess: async () => {
    notifySuccess(props.attribute ? 'Attribute updated' : 'Attribute created')
    await queryCache.invalidateQueries({ key: attributesKey(props.projectKey) })
    emit('close')
  },
  onError: async (error) => {
    if (isVersionConflict(error)) {
      notifyError('This attribute changed since you opened it. Open it again to edit the latest version.')
      await queryCache.invalidateQueries({ key: attributesKey(props.projectKey) })
      emit('close')
    } else {
      notifyFailure(error)
    }
  }
})

function onSubmit(event: FormSubmitEvent<AttributeInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    :title="attribute ? 'Edit attribute' : 'New attribute'"
    :description="attribute ? 'Rules are checked against the new settings as soon as you save.' : 'Declare a value your services send, so rules that use it can be checked.'"
  >
    <template #body>
      <UForm
        id="attribute-form"
        :schema="attributeSchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          v-if="!attribute"
          label="Path"
          name="path"
          required
          help="How rules name it, such as Rider.city. It can't be changed later."
          :eager-validation="submitted"
        >
          <UInput
            v-model="state.path"
            placeholder="Rider.city"
            class="w-full"
            spellcheck="false"
            :ui="{ base: 'font-mono' }"
          />
        </UFormField>

        <UFormField
          v-else
          label="Path"
          orientation="horizontal"
        >
          <CopyableKey :value="attribute.path" />
        </UFormField>

        <UFormField
          label="Type"
          name="type"
          required
        >
          <USelect
            v-model="state.type"
            :items="attributeTypeItems"
            class="w-full sm:w-48"
          />
        </UFormField>

        <UFormField
          v-if="state.type && canHaveAllowedValues(state.type)"
          label="Allowed values"
          name="allowed_values"
          hint="Optional"
          :help="`Up to ${maxAllowedValues}. Rules comparing it with any other value get a warning. Press Enter after each value.`"
          :eager-validation="submitted"
        >
          <UInputTags
            v-model="state.allowed_values"
            :max="maxAllowedValues"
            placeholder="Add a value"
            add-on-paste
            add-on-blur
            class="w-full"
            spellcheck="false"
            :ui="{ itemText: 'font-mono', input: 'font-mono' }"
          />
        </UFormField>

        <UFormField
          v-if="state.type && canBeIdentifier(state.type)"
          name="identifier"
        >
          <UCheckbox
            v-model="state.identifier"
            label="Identifier"
            description="It identifies a subject, such as a user or rider ID."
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
        form="attribute-form"
        :label="attribute ? 'Save changes' : 'Create attribute'"
        :loading="isLoading"
      />
    </template>
  </UModal>
</template>
