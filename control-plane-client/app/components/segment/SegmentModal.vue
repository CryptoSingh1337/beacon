<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'
import { refDebounced } from '@vueuse/core'

const props = defineProps<{
  projectKey: string
  segment?: Segment
  readonly?: boolean
}>()

const emit = defineEmits<{
  close: [leaving?: boolean]
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createSegment, updateSegment, segmentFlagsQuery } = useSegments()
const { changeRequestRaised } = useChangeRequests()
const { ruleChecksQuery } = useAttributes()
const queryCache = useQueryCache()

const state = reactive<{ key?: string, name?: string, description?: string, expression: string }>({
  key: props.segment?.key,
  name: props.segment?.name,
  description: props.segment?.description ?? undefined,
  expression: props.segment?.expression ?? ''
})
const submitted = ref(false)
const keyEdited = ref(!!props.segment)
const flagsQuery = props.segment && segmentFlagsQuery(props.projectKey, props.segment.id)

watch(() => state.name, (name) => {
  if (!keyEdited.value) {
    state.key = slugFromText(name ?? '')
  }
})

const description = computed(() => {
  if (props.readonly) {
    return props.segment?.description ?? undefined
  }
  return props.segment ? 'Every flag that uses it picks up the change on its next evaluation.' : 'An audience that flag rules in any environment can target.'
})

const expressions = computed(() => state.expression.trim() ? [state.expression.trim()] : [])
const checkedExpressions = refDebounced(expressions, 400)
const { data: checks } = useQuery(() => ({
  ...ruleChecksQuery(props.projectKey, checkedExpressions.value),
  placeholderData: previous => previous
}))

const { mutate: save, isLoading } = useMutation({
  mutation: (body: SegmentInput) => {
    const { projectKey, segment } = props
    return segment
      ? updateSegment(projectKey, segment.id, { ...body, version: segment.version })
      : createSegment(projectKey, body)
  },
  onSuccess: async (result) => {
    if (isChangeRequest(result)) {
      await changeRequestRaised(props.projectKey, result)
    } else {
      notifySuccess(props.segment ? 'Segment updated' : 'Segment created')
      await queryCache.invalidateQueries({ key: segmentsKey(props.projectKey) })
    }
    emit('close')
  },
  onError: async (error) => {
    if (isVersionConflict(error)) {
      notifyError('This segment changed since you opened it. Open it again to edit the latest version.')
      await queryCache.invalidateQueries({ key: segmentsKey(props.projectKey) })
      emit('close')
    } else if (pendingChangeRequestId(error)) {
      notifyFailure(error)
      emit('close')
    } else {
      notifyFailure(error)
    }
  }
})

function onSubmit(event: FormSubmitEvent<SegmentInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    :title="readonly ? segment?.name : segment ? 'Edit segment' : 'New segment'"
    :description="description"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <div class="flex flex-col gap-4">
        <UForm
          id="segment-form"
          :schema="segmentSchema"
          :state="state"
          :disabled="readonly"
          class="flex flex-col gap-4"
          @submit="onSubmit"
          @error="submitted = true"
        >
          <UFormField
            v-if="!readonly"
            label="Name"
            name="name"
            required
            :eager-validation="submitted"
          >
            <UInput
              v-model="state.name"
              placeholder="Beta riders"
              class="w-full"
            />
          </UFormField>

          <UFormField
            v-if="!segment"
            label="Key"
            name="key"
            required
            help="How rules refer to it, as in segment &quot;beta-riders&quot;. It can't be changed later."
            :eager-validation="submitted"
          >
            <UInput
              v-model="state.key"
              placeholder="beta-riders"
              class="w-full"
              spellcheck="false"
              :ui="{ base: 'font-mono' }"
              @update:model-value="keyEdited = true"
            />
          </UFormField>

          <UFormField
            v-else
            label="Key"
            orientation="horizontal"
          >
            <CopyableKey :value="segment.key" />
          </UFormField>

          <UFormField
            label="Rule"
            name="expression"
            :required="!readonly"
            description="Who's in the segment. It can use attributes, but not another segment."
            :eager-validation="submitted"
          >
            <div class="flex flex-col gap-1.5">
              <RuleInput
                v-model="state.expression"
                :project-key="projectKey"
                label="Rule"
                placeholder="Rider.beta == true and Rider.city == &quot;Pune&quot;"
                :disabled="readonly"
              />
              <RuleChecks
                :expression="state.expression"
                :checks="checks"
              />
            </div>
          </UFormField>

          <UFormField
            v-if="!readonly"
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
        </UForm>

        <dl
          v-if="flagsQuery"
          class="text-sm"
        >
          <dt class="font-medium text-default">
            Used by
          </dt>
          <dd class="mt-1">
            <FlagUsage
              :project-key="projectKey"
              :query="flagsQuery"
              @open="emit('close', true)"
            />
          </dd>
        </dl>
      </div>
    </template>

    <template #footer>
      <template v-if="readonly">
        <p class="me-auto flex items-center gap-1.5 text-sm text-muted">
          <UIcon
            name="i-lucide-lock"
            class="size-4"
          />
          Only people who can manage segments can change it.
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
          form="segment-form"
          :label="segment ? 'Save changes' : 'Create segment'"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
