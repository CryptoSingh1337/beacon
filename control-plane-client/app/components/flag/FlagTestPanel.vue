<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const { project, environment, flag } = defineProps<{
  project: Project
  environment: Environment
  flag: Flag
  stale?: boolean
}>()

const { notifyFailure } = useNotify()
const { testFlag } = useFlags()
const { attributesQuery } = useAttributes()
const { data: attributes } = useQuery(attributesQuery(project.key))

const state = reactive({ data: '{}' })
const sample = computed(() => sampleData(attributes.value ?? [], [
  ...flag.rules.flatMap(rule => rule.expression ?? []),
  ...flag.rollout ? [flag.rollout.config.attribute] : []
]))

function fillSample() {
  state.data = JSON.stringify(sample.value, null, 2)
}

const { mutate: run, data: result, isLoading, reset } = useMutation({
  mutation: (body: FlagTestInput) => testFlag(project.key, environment.id, flag.id, body),
  onError: notifyFailure
})

watch(() => flag.version, () => reset())

const rules = computed(() => {
  const results = new Map(result.value?.rules.map(rule => [rule.id, rule]))
  return flag.rules.map((rule, index) => ({ ...rule, label: flagRuleLabel(rule, index), result: results.get(rule.id) }))
})

const summary = computed(() => {
  if (!result.value) {
    return ''
  }
  const matched = rules.value.find(rule => rule.id === result.value?.rule_id)?.label
  if (result.value.reason === 'MATCHED') {
    return `${matched} matched.`
  }
  const why = flagDefaultReasons[result.value.reason]
  return matched ? `${why} ${matched} would match.` : why
})

function onSubmit(event: FormSubmitEvent<FlagTestFormInput>) {
  run(event.data)
}
</script>

<template>
  <div class="flex flex-col gap-4 text-sm">
    <p
      v-if="stale"
      class="flex items-center gap-1.5 text-xs text-muted"
    >
      <UIcon
        name="i-lucide-info"
        class="size-3.5 shrink-0"
      />
      Tests the saved flag. Save to include your changes.
    </p>

    <UForm
      :schema="flagTestFormSchema"
      :state="state"
      class="flex flex-col items-start gap-3"
      @submit="onSubmit"
    >
      <UFormField
        label="Data"
        name="data"
        help="A JSON object of the attributes your service sends."
        class="w-full"
      >
        <template
          v-if="Object.keys(sample).length"
          #hint
        >
          <UButton
            label="Fill from attributes"
            color="neutral"
            variant="link"
            size="xs"
            class="p-0"
            @click="fillSample"
          />
        </template>

        <UTextarea
          v-model="state.data"
          :rows="6"
          placeholder="{&quot;Rider&quot;: {&quot;age&quot;: 40}}"
          class="w-full"
          spellcheck="false"
          :ui="{ base: 'font-mono' }"
        />
      </UFormField>

      <UButton
        type="submit"
        label="Run test"
        icon="i-lucide-play"
        color="neutral"
        variant="outline"
        size="sm"
        :loading="isLoading"
      />
    </UForm>

    <div
      v-if="result"
      class="flex flex-col gap-4 border-t border-default pt-4"
      aria-live="polite"
    >
      <div>
        <p class="text-xs font-medium text-muted">
          Serves
        </p>
        <pre
          v-if="result.reason === 'MATCHED'"
          class="mt-1 overflow-x-auto font-mono text-sm"
        ><HighlightedCode
          :code="JSON.stringify(result.value, null, 2)"
          language="json"
        /></pre>
        <p
          v-else
          class="mt-1 font-semibold text-highlighted"
        >
          The service's default
        </p>
        <p class="mt-1 text-muted">
          {{ summary }}
        </p>
      </div>

      <div
        v-if="result.rollout"
        class="overflow-hidden rounded-md border border-default"
      >
        <p class="border-b border-default bg-muted/40 px-3 py-2 text-xs font-medium text-muted">
          Rollout
        </p>
        <div class="flex flex-col gap-1 px-3 py-2">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs text-default">
              Serving <span class="font-mono">{{ result.rollout.percentage }}%</span>
              <template v-if="result.rollout.bucket !== null">
                · bucket <span class="font-mono">{{ result.rollout.bucket }}</span>
              </template>
            </span>
            <UBadge
              v-if="result.rollout.error"
              label="Failed"
              color="error"
              class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
            />
            <UBadge
              v-else-if="result.rollout.included"
              label="Included"
              color="success"
              class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
            />
            <UBadge
              v-else
              label="Not included"
            />
          </div>
          <p
            v-if="result.rollout.error"
            class="text-xs break-words text-muted"
          >
            {{ result.rollout.error }}
          </p>
        </div>
      </div>

      <div
        v-if="rules.length"
        class="overflow-hidden rounded-md border border-default"
      >
        <p class="border-b border-default bg-muted/40 px-3 py-2 text-xs font-medium text-muted">
          Rules
        </p>
        <ol class="divide-y divide-default">
          <li
            v-for="rule in rules"
            :key="rule.id"
            class="flex flex-col gap-1 px-3 py-2"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium text-default">{{ rule.label }}</span>
              <UBadge
                v-if="rule.result?.error"
                label="Failed"
                color="error"
                class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
              />
              <UBadge
                v-else-if="rule.result?.matched"
                label="Matched"
                color="success"
                class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
              />
              <UBadge
                v-else-if="rule.result"
                label="No match"
              />
              <span
                v-else
                class="text-xs text-dimmed"
              >Not reached</span>
            </div>
            <code
              v-if="rule.expression"
              :title="rule.expression"
              class="truncate font-mono text-xs"
            ><HighlightedCode
              :code="rule.expression"
              language="rule"
            /></code>
            <p
              v-if="rule.result?.error"
              class="text-xs break-words text-muted"
            >
              {{ rule.result.error }}
            </p>
          </li>
        </ol>
      </div>
    </div>
  </div>
</template>
