<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  strategy?: RolloutStrategy
  readonly?: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createRolloutStrategy, updateRolloutStrategy } = useRolloutStrategies()
const queryCache = useQueryCache()

const state = reactive<{ name?: string, description?: string, type: RolloutType } & RolloutState>({
  name: props.strategy?.name,
  description: props.strategy?.description ?? undefined,
  type: props.strategy?.type ?? 'PERCENTAGE',
  ...rolloutState(props.strategy)
})
const submitted = ref(false)

const typeItems = [
  { label: 'Percentage', value: 'PERCENTAGE', description: 'Serve the flag to a fixed share of subjects.' },
  { label: 'Gradual', value: 'GRADUAL', description: 'Raise the share step by step, counted from when a flag starts it.' }
]

const { mutate: save, isLoading } = useMutation({
  mutation: (body: RolloutStrategyInput) => {
    const { projectKey, strategy } = props
    return strategy
      ? updateRolloutStrategy(projectKey, strategy.id, { ...body, version: strategy.version })
      : createRolloutStrategy(projectKey, body)
  },
  onSuccess: async () => {
    notifySuccess(props.strategy ? 'Strategy updated' : 'Strategy created')
    await queryCache.invalidateQueries({ key: rolloutStrategiesKey(props.projectKey) })
    emit('close')
  },
  onError: async (error) => {
    if (isVersionConflict(error)) {
      notifyError('This strategy changed since you opened it. Open it again to edit the latest version.')
      await queryCache.invalidateQueries({ key: rolloutStrategiesKey(props.projectKey) })
      emit('close')
    } else {
      notifyFailure(error)
    }
  }
})

function onSubmit(event: FormSubmitEvent<RolloutStrategyFormInput>) {
  save(rolloutStrategyInput(event.data))
}
</script>

<template>
  <UModal
    :title="readonly ? strategy?.name : strategy ? 'Edit strategy' : 'New strategy'"
    :description="readonly ? strategy?.description ?? undefined : 'A percentage or a ramp that flags copy into their own rollout. Changing it later never touches those flags.'"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <UForm
        id="rollout-strategy-form"
        :schema="rolloutStrategyFormSchema"
        :state="state"
        :disabled="readonly"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <template v-if="!readonly">
          <UFormField
            label="Name"
            name="name"
            required
            :eager-validation="submitted"
          >
            <UInput
              v-model="state.name"
              placeholder="Weekly ramp"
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
              :rows="2"
              class="w-full"
            />
          </UFormField>
        </template>

        <UFormField
          label="Type"
          name="type"
          required
        >
          <URadioGroup
            v-model="state.type"
            :items="typeItems"
          />
        </UFormField>

        <RolloutField
          v-model="state"
          :project-key="projectKey"
          :type="state.type"
          :disabled="readonly"
          :eager-validation="submitted"
        />
      </UForm>
    </template>

    <template #footer>
      <template v-if="readonly">
        <p class="me-auto flex items-center gap-1.5 text-sm text-muted">
          <UIcon
            name="i-lucide-lock"
            class="size-4"
          />
          Only people who can manage rollout strategies can change it.
        </p>

        <UButton
          label="Close"
          @click="emit('close')"
        />
      </template>

      <template v-else>
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          @click="emit('close')"
        />

        <UButton
          type="submit"
          form="rollout-strategy-form"
          :label="strategy ? 'Save changes' : 'Create strategy'"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
