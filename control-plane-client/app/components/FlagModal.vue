<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  projectKey: string
  environment: Environment
  flag?: Flag
  readonly?: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { createFlag, updateFlag } = useFlags()
const queryCache = useQueryCache()

const state = reactive({
  key: props.flag?.key,
  type: props.flag?.type ?? 'BOOLEAN',
  name: props.flag?.name,
  description: props.flag?.description ?? undefined,
  enabled: props.flag?.enabled ?? false,
  expression: props.flag?.expression ?? undefined,
  value: props.flag ? flagValueText(props.flag.type, props.flag.value) : defaultFlagValues.BOOLEAN,
  starts_at: props.flag?.starts_at,
  ends_at: props.flag?.ends_at ?? undefined
})
const submitted = ref(false)
const keyEdited = ref(!!props.flag)
const schema = computed(() => flagFormSchema(state.type))
const rulePlaceholder = 'Rider.city == "BANGALORE" and Rider.age > 20'

watch(() => state.name, (name) => {
  if (!keyEdited.value) {
    state.key = flagKeyFromName(name ?? '')
  }
})

watch(() => state.type, (type) => {
  state.value = defaultFlagValues[type]
})

function localDateTime(field: 'starts_at' | 'ends_at') {
  return computed({
    get: () => toLocalDateTime(state[field]),
    set: (value: string) => {
      state[field] = value ? new Date(value).toISOString() : undefined
    }
  })
}

const startsAt = localDateTime('starts_at')
const endsAt = localDateTime('ends_at')

const { mutate: save, isLoading } = useMutation({
  mutation: (body: FlagInput) => {
    const { projectKey, environment, flag } = props
    return flag
      ? updateFlag(projectKey, environment.id, flag.id, { ...body, starts_at: body.starts_at ?? new Date().toISOString(), version: flag.version })
      : createFlag(projectKey, environment.id, body)
  },
  onSuccess: async () => {
    notifySuccess(props.flag ? 'Flag updated' : 'Flag created')
    await queryCache.invalidateQueries({ key: flagsKey(props.projectKey, props.environment.id) })
    emit('close')
  },
  onError: (error) => {
    notifyFailure(error)
    return queryCache.invalidateQueries({ key: flagsKey(props.projectKey, props.environment.id) })
  }
})

function onSubmit(event: FormSubmitEvent<FlagInput>) {
  save(event.data)
}
</script>

<template>
  <UModal
    :title="readonly ? flag?.name : flag ? 'Edit flag' : 'New flag'"
    :description="flag ? `In ${environment.name}.` : `In ${environment.name}. The key and type can't be changed later.`"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <UForm
        id="flag-form"
        :schema="schema"
        :state="state"
        :disabled="readonly"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <div class="grid gap-4 sm:grid-cols-2">
          <UFormField
            label="Name"
            name="name"
            required
            :eager-validation="submitted"
          >
            <UInput
              v-model="state.name"
              placeholder="New checkout"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Key"
            name="key"
            :required="!flag"
            :help="flag ? undefined : 'Services read the flag by its key.'"
            :eager-validation="submitted"
          >
            <CopyableKey
              v-if="flag"
              :value="flag.key"
            />
            <UInput
              v-else
              v-model="state.key"
              placeholder="new_checkout"
              class="w-full"
              :ui="{ base: 'font-mono' }"
              @update:model-value="keyEdited = true"
            />
          </UFormField>
        </div>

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

        <UFormField
          label="Type"
          name="type"
          :required="!flag"
        >
          <UBadge
            v-if="flag"
            :label="flagTypeLabel(flag.type)"
            variant="outline"
          />
          <USelect
            v-else
            v-model="state.type"
            :items="flagTypeItems"
            class="w-full sm:w-48"
          />
        </UFormField>

        <UFormField
          label="Value"
          name="value"
          required
          :eager-validation="submitted"
        >
          <URadioGroup
            v-if="state.type === 'BOOLEAN'"
            v-model="state.value"
            :items="['true', 'false']"
            orientation="horizontal"
            :ui="{ label: 'font-mono' }"
          />
          <UInput
            v-else-if="state.type === 'STRING'"
            v-model="state.value"
            placeholder="blue"
            class="w-full"
          />
          <UInput
            v-else-if="state.type === 'NUMBER'"
            v-model="state.value"
            inputmode="decimal"
            placeholder="4.5"
            class="w-full"
            :ui="{ base: 'font-mono' }"
          />
          <UTextarea
            v-else
            v-model="state.value"
            :rows="4"
            autoresize
            class="w-full"
            :ui="{ base: 'font-mono' }"
          />
        </UFormField>

        <UFormField
          label="Rule"
          name="expression"
          hint="Optional"
          help="Who the flag is on for. Leave blank for everyone."
          :eager-validation="submitted"
        >
          <UTextarea
            v-model="state.expression"
            :placeholder="rulePlaceholder"
            :rows="2"
            autoresize
            class="w-full"
            :ui="{ base: 'font-mono' }"
          />
        </UFormField>

        <div class="grid gap-4 sm:grid-cols-2">
          <UFormField
            label="Starts"
            name="starts_at"
            hint="Optional"
            help="Blank means now."
            :eager-validation="submitted"
          >
            <UInput
              v-model="startsAt"
              type="datetime-local"
              class="w-full"
            />
          </UFormField>

          <UFormField
            label="Ends"
            name="ends_at"
            hint="Optional"
            help="Blank means never."
            :eager-validation="submitted"
          >
            <UInput
              v-model="endsAt"
              type="datetime-local"
              class="w-full"
            />
          </UFormField>
        </div>

        <USwitch
          v-model="state.enabled"
          label="Enabled"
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
          form="flag-form"
          :label="flag ? 'Save changes' : 'Create flag'"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
