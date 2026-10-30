<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  project: Project
  environment: Environment
  flag?: Flag
  readonly?: boolean
}>()

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { createFlag, updateFlag } = useFlags()
const queryCache = useQueryCache()

const state = reactive(flagFormState())
const snapshot = ref('')
const version = ref(0)
const submitted = ref(false)
const keyEdited = ref(!!props.flag)
const schema = computed(() => flagFormSchema(state.type))
const dirty = computed(() => JSON.stringify(state) !== snapshot.value)
const maxRules = computed(() => state.fallback.serve === 'value' ? maxFlagRules - 1 : maxFlagRules)
const listLocation = computed(() => ({ path: `/projects/${props.project.key}/flags`, query: { environment: props.environment.key } }))

const fallbackItems = [
  { label: 'The default in the service\'s code', value: 'default', description: 'The service gets the default it passes when it checks the flag.' },
  { label: 'A value', value: 'value' }
]

function reset(flag?: Flag) {
  Object.assign(state, flagFormState(flag))
  snapshot.value = JSON.stringify(state)
  version.value = flag?.version ?? 0
  submitted.value = false
}

reset(props.flag)

watch(() => state.name, (name) => {
  if (!keyEdited.value) {
    state.key = flagKeyFromName(name ?? '')
  }
})

watch(() => state.type, (type) => {
  state.rules.forEach((rule) => {
    rule.value = defaultFlagValues[type]
  })
  state.fallback.value = defaultFlagValues[type]
})

const { mutate: save, isLoading } = useMutation({
  mutation: (body: FlagInput) => {
    const { project, environment, flag } = props
    return flag
      ? updateFlag(project.key, environment.id, flag.id, { ...body, starts_at: body.starts_at ?? new Date().toISOString(), version: version.value })
      : createFlag(project.key, environment.id, body)
  },
  onSuccess: async (saved) => {
    const { project, environment, flag } = props
    if (flag) {
      notifySuccess('Flag updated')
      reset(saved)
      await queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
    } else {
      notifySuccess('Flag created')
      await queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
      await navigateTo({ path: `/projects/${project.key}/flags/${saved.id}`, query: { environment: environment.key } }, { replace: true })
    }
  },
  onError: async (error) => {
    if (isVersionConflict(error)) {
      notifyError('This flag changed since you opened it. The page now shows the latest version.')
      await queryCache.invalidateQueries({ key: flagsKey(props.project.key, props.environment.id) })
      await nextTick()
      reset(props.flag)
    } else {
      notifyFailure(error)
    }
  }
})

function onSubmit(event: FormSubmitEvent<FlagFormInput>) {
  save(flagInput(event.data))
}
</script>

<template>
  <UForm
    :schema="schema"
    :state="state"
    :disabled="readonly"
    class="flex flex-col gap-6"
    @submit="onSubmit"
    @error="submitted = true"
  >
    <section class="border border-default">
      <div class="border-b border-default bg-muted/40 px-4 py-2.5">
        <h2 class="font-mono text-[11px] text-muted">
          Details
        </h2>
      </div>

      <div class="flex flex-col gap-4 p-4">
        <div
          class="grid gap-4"
          :class="{ 'sm:grid-cols-2': !flag }"
        >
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
            v-if="!flag"
            label="Key"
            name="key"
            required
            help="Services read the flag by its key."
            :eager-validation="submitted"
          >
            <UInput
              v-model="state.key"
              placeholder="new_checkout"
              class="w-full"
              :ui="{ base: 'font-mono' }"
              @update:model-value="keyEdited = true"
            />
          </UFormField>
        </div>

        <UFormField
          v-if="!flag"
          label="Type"
          name="type"
          required
        >
          <USelect
            v-model="state.type"
            :items="flagTypeItems"
            class="w-full sm:w-48"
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
      </div>
    </section>

    <section class="border border-default">
      <div class="border-b border-default bg-muted/40 px-4 py-2.5">
        <h2 class="font-mono text-[11px] text-muted">
          Schedule
        </h2>
      </div>

      <div class="grid gap-4 p-4 sm:grid-cols-2">
        <UFormField
          label="Starts"
          name="starts_at"
          hint="Optional"
          help="Blank means now."
          :eager-validation="submitted"
        >
          <DateTimeInput
            v-model="state.starts_at"
            :disabled="readonly"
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
          <DateTimeInput
            v-model="state.ends_at"
            :disabled="readonly"
            class="w-full"
          />
        </UFormField>
      </div>
    </section>

    <section class="border border-default">
      <div class="border-b border-default bg-muted/40 px-4 py-2.5">
        <h2 class="font-mono text-[11px] text-muted">
          Rules, checked in order. The first match decides.
        </h2>
      </div>

      <FlagRulesField
        v-model="state.rules"
        :type="state.type"
        :max="maxRules"
        :disabled="readonly"
        :eager-validation="submitted"
      />
    </section>

    <section class="border border-default">
      <div class="border-b border-default bg-muted/40 px-4 py-2.5">
        <h2 class="font-mono text-[11px] text-muted">
          Everyone else
        </h2>
      </div>

      <div class="flex flex-col gap-4 p-4">
        <p class="text-sm text-muted">
          What a request gets when no rule matches it.
        </p>

        <URadioGroup
          v-model="state.fallback.serve"
          :items="fallbackItems"
          aria-label="What everyone else gets"
        />

        <div
          v-if="state.fallback.serve === 'value'"
          class="flex items-start gap-3"
        >
          <span class="mt-1.5 text-sm text-muted">Serve</span>
          <UFormField
            name="fallback.value"
            :eager-validation="submitted"
            class="min-w-0 flex-1"
          >
            <FlagValueInput
              v-model="state.fallback.value"
              :type="state.type"
              aria-label="Value for everyone else"
            />
          </UFormField>
        </div>
      </div>
    </section>

    <div
      v-if="!readonly"
      class="flex flex-wrap items-center justify-end gap-3 border border-default bg-muted/40 px-4 py-3.5"
    >
      <template v-if="flag">
        <UButton
          label="Discard changes"
          color="neutral"
          variant="subtle"
          :disabled="!dirty || isLoading"
          @click="reset(flag)"
        />
        <UButton
          type="submit"
          label="Save changes"
          :disabled="!dirty"
          :loading="isLoading"
        />
      </template>

      <template v-else>
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          :to="listLocation"
        />
        <UButton
          type="submit"
          label="Create flag"
          :loading="isLoading"
        />
      </template>
    </div>
  </UForm>
</template>
