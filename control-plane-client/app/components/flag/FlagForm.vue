<script setup lang="ts">
import type { DropdownMenuItem, FormSubmitEvent } from '@nuxt/ui'

const { project, environment, flag, readonly } = defineProps<{
  project: Project
  environment: Environment
  flag?: Flag
  readonly?: boolean
}>()

const testing = defineModel<boolean>('testing', { default: false })

const testTitle = 'Test'
const testDescription = 'Run the saved flag against sample data.'

const { notifySuccess, notifyError, notifyFailure, notifyChangeRequest } = useNotify()
const { createFlag, updateFlag } = useFlags()
const { rolloutStrategiesQuery } = useRolloutStrategies()
const { attributesQuery } = useAttributes()
const queryCache = useQueryCache()
const { data: strategies } = useQuery(() => ({ ...rolloutStrategiesQuery(project.key), enabled: !readonly }))
const { data: attributes } = useQuery(attributesQuery(project.key))

const state = reactive(flagFormState())
const snapshot = ref('')
const version = ref(0)
const submitted = ref(false)
const keyEdited = ref(!!flag)
const schema = computed(() => flagFormSchema(state.type))
const dirty = computed(() => JSON.stringify(state) !== snapshot.value)
const maxRules = computed(() => state.fallback.serve === 'value' ? maxFlagRules - 1 : maxFlagRules)
const listLocation = { path: `/projects/${project.key}/flags`, query: { environment: environment.key } }

const noIdentifiers = computed(() => !flag?.rollout && !!attributes.value && !attributes.value.some(attribute => attribute.identifier))

const rolloutItems = computed(() => [
  { label: 'Everyone', value: 'everyone', description: 'Every subject goes through the rules.' },
  { label: 'A percentage', value: 'PERCENTAGE', disabled: noIdentifiers.value },
  { label: 'A percentage that ramps up', value: 'GRADUAL', disabled: noIdentifiers.value }
])

const strategyItems = computed<DropdownMenuItem[][]>(() => [
  (strategies.value ?? []).map(strategy => ({
    label: strategy.name,
    description: rolloutSummary(strategy),
    onSelect: () => Object.assign(state.rollout, { serve: strategy.type, ...rolloutState(strategy) })
  })),
  [{ label: 'Manage strategies', icon: 'i-lucide-arrow-right', to: `/projects/${project.key}/rollout-strategies` }]
])

const fallbackItems = [
  { label: 'The default in the service\'s code', value: 'default', description: 'The service gets the default it passes when it checks the flag.' },
  { label: 'A value', value: 'value' }
]

function reset(loaded?: Flag) {
  Object.assign(state, flagFormState(loaded))
  snapshot.value = JSON.stringify(state)
  version.value = loaded?.version ?? 0
  submitted.value = false
}

reset(flag)

watch(() => flag?.version, () => {
  if (flag && !dirty.value) {
    reset(flag)
  }
})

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
  mutation: (body: FlagInput) => flag
    ? updateFlag(project.key, environment.id, flag.id, {
        name: body.name,
        description: body.description,
        rules: body.rules,
        rollout: body.rollout ?? null,
        starts_at: body.starts_at ?? new Date().toISOString(),
        ends_at: body.ends_at,
        version: version.value
      })
    : createFlag(project.key, environment.id, body),
  onSuccess: async (saved) => {
    if (isChangeRequest(saved)) {
      notifyChangeRequest(project.key, saved)
      await queryCache.invalidateQueries({ key: changeRequestsKey(project.key) })
      if (flag) {
        reset(flag)
      } else {
        await navigateTo({ path: `/projects/${project.key}/change-requests`, query: { request: String(saved.id) } }, { replace: true })
      }
    } else if (flag) {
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
    if (flag && isVersionConflict(error)) {
      notifyError('This flag changed since you opened it. The page now shows the latest version.')
      await queryCache.invalidateQueries({ key: flagsKey(project.key, environment.id) })
      reset(queryCache.getQueryData<Flag>(flagKey(project.key, environment.id, flag.id)))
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
  <div class="flex min-h-0 flex-1 flex-col xl:flex-row">
    <UForm
      :schema="schema"
      :state="state"
      :disabled="readonly"
      class="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto xl:max-h-full xl:self-start"
      :class="{ 'xl:flex-[3]': flag }"
      @submit="onSubmit"
      @error="submitted = true"
    >
      <PanelSection title="Details">
        <div class="flex flex-col gap-4">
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
                spellcheck="false"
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

          <UFormField
            v-if="!flag"
            label="Tags"
            name="tags"
            hint="Optional"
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
            v-if="!flag"
            label="Lifetime"
            name="temporary"
          >
            <URadioGroup
              v-model="state.temporary"
              :items="flagLifetimeItems"
            />
          </UFormField>
        </div>
      </PanelSection>

      <PanelSection
        title="Schedule"
        description="In your time zone."
      >
        <div class="grid gap-4 sm:grid-cols-2">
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
      </PanelSection>

      <PanelSection
        title="Rollout"
        description="Who gets the flag at all. Everyone outside it gets the service's default."
      >
        <template
          v-if="!readonly && strategies?.length"
          #actions
        >
          <UDropdownMenu
            :items="strategyItems"
            :content="{ align: 'end' }"
          >
            <UButton
              label="Start from strategy"
              trailing-icon="i-lucide-chevron-down"
              color="neutral"
              variant="outline"
              size="sm"
            />
          </UDropdownMenu>
        </template>

        <div class="flex flex-col gap-4">
          <URadioGroup
            v-model="state.rollout.serve"
            :items="rolloutItems"
            aria-label="Who gets the flag"
          />

          <p
            v-if="noIdentifiers && state.rollout.serve === 'everyone'"
            class="text-xs text-muted"
          >
            Rollouts split subjects by an identifier attribute, such as Rider.id.
            <ULink
              :to="`/projects/${project.key}/attributes`"
              class="text-primary hover:underline"
            >
              Mark one in Attributes
            </ULink>
          </p>

          <RolloutField
            v-if="state.rollout.serve !== 'everyone'"
            v-model="state.rollout"
            :project-key="project.key"
            :type="state.rollout.serve"
            name="rollout"
            start
            :disabled="readonly"
            :eager-validation="submitted"
          />
        </div>
      </PanelSection>

      <PanelSection
        title="Rules"
        description="Checked in order. The first match decides."
        flush
      >
        <FlagRulesField
          v-model="state.rules"
          :project-key="project.key"
          :type="state.type"
          :max="maxRules"
          :disabled="readonly"
          :eager-validation="submitted"
        />
      </PanelSection>

      <PanelSection
        title="Everyone else"
        description="What a request gets when no rule matches it."
      >
        <div class="flex flex-col gap-4">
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
      </PanelSection>

      <div
        v-if="!readonly"
        class="sticky bottom-0 z-10 -mt-px border-y border-default bg-default px-4 py-3 sm:px-6"
      >
        <div class="flex flex-wrap items-center justify-end gap-2">
          <p
            v-if="environment.protected"
            class="me-auto flex items-center gap-1.5 text-xs text-muted"
          >
            <UIcon
              name="i-lucide-lock"
              class="size-3.5 shrink-0"
            />
            {{ environment.name }} is protected, so changes wait for approval.
          </p>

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
              :label="environment.protected ? 'Request approval' : 'Save changes'"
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
              :label="environment.protected ? 'Request approval' : 'Create flag'"
              :loading="isLoading"
            />
          </template>
        </div>
      </div>
    </UForm>

    <template v-if="flag">
      <PanelSection
        :title="testTitle"
        :description="testDescription"
        class="max-xl:hidden xl:max-h-full xl:min-w-96 xl:flex-[2] xl:self-start xl:overflow-y-auto xl:border-s xl:border-default"
      >
        <FlagTestPanel
          :project="project"
          :environment="environment"
          :flag="flag"
          :stale="dirty"
        />
      </PanelSection>

      <USlideover
        v-model:open="testing"
        :title="testTitle"
        :description="testDescription"
        :unmount-on-hide="false"
      >
        <template #body>
          <FlagTestPanel
            :project="project"
            :environment="environment"
            :flag="flag"
            :stale="dirty"
          />
        </template>
      </USlideover>
    </template>
  </div>
</template>
