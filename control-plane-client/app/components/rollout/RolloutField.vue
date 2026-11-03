<script setup lang="ts">
const { projectKey, type, name = '', start = false, disabled = false, eagerValidation = false } = defineProps<{
  projectKey: string
  type: RolloutType
  name?: string
  start?: boolean
  disabled?: boolean
  eagerValidation?: boolean
}>()

const rollout = defineModel<RolloutState>({ required: true })

const { attributesQuery } = useAttributes()
const { data: attributes } = useQuery(attributesQuery(projectKey))

const identifiers = computed(() => (attributes.value ?? []).filter(attribute => attribute.identifier).map(attribute => attribute.path))

const attributeItems = computed(() => {
  const current = rollout.value.attribute
  const items = identifiers.value.map(path => ({ label: path, value: path }))
  return current && !identifiers.value.includes(current)
    ? [...items, { label: attributes.value ? `${current} (not an identifier)` : current, value: current }]
    : items
})

const meter = computed(() => Math.min(100, Math.max(0, rollout.value.percentage ?? 0)))
const rest = computed(() => Math.round((100 - meter.value) * 100) / 100)

const startsAt = computed(() => rollout.value.starts_at ? Date.parse(rollout.value.starts_at) : Date.now())

const progress = computed(() => {
  const steps = rollout.value.steps
  if (!start || !steps.every(step => step.amount !== undefined && step.percentage !== undefined)) {
    return undefined
  }
  const { current, next } = rolloutProgress(startsAt.value, steps.map(step => ({ after_minutes: rolloutStepMinutes(step), percentage: step.percentage ?? 0 })))
  return current || next ? { current, next } : undefined
})

function field(path: string) {
  return name ? `${name}.${path}` : path
}

function stepTime(step: RolloutStepState) {
  return new Date(startsAt.value + rolloutStepMinutes(step) * 60_000)
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="grid gap-4 sm:grid-cols-2">
      <UFormField
        label="Split by"
        :name="field('attribute')"
        required
        :eager-validation="eagerValidation"
      >
        <USelect
          v-model="rollout.attribute"
          :items="attributeItems"
          placeholder="Choose an identifier"
          :disabled="disabled"
          class="w-full"
          :ui="{ base: 'font-mono', item: 'font-mono' }"
        />

        <template #help>
          <template v-if="attributes && !identifiers.length">
            No identifier attributes yet.
            <ULink
              :to="`/projects/${projectKey}/attributes`"
              class="text-primary hover:underline"
            >
              Mark one in Attributes
            </ULink>
          </template>
          <template v-else>
            A subject always lands in the same group.
          </template>
        </template>
      </UFormField>

      <UFormField
        v-if="type === 'PERCENTAGE'"
        label="Percentage"
        :name="field('percentage')"
        required
        :eager-validation="eagerValidation"
      >
        <UInput
          v-model.optional="rollout.percentage"
          type="number"
          min="0"
          max="100"
          step="0.01"
          :disabled="disabled"
          class="w-full"
          :ui="{ base: 'font-mono' }"
        >
          <template #trailing>
            <span class="text-xs text-muted">%</span>
          </template>
        </UInput>
      </UFormField>

      <UFormField
        v-else-if="start"
        label="Starts"
        :name="field('starts_at')"
        hint="Optional"
        help="Blank means when you save. Steps count from here."
        :eager-validation="eagerValidation"
      >
        <DateTimeInput
          v-model="rollout.starts_at"
          :disabled="disabled"
          class="w-full"
        />
      </UFormField>
    </div>

    <div
      v-if="type === 'PERCENTAGE'"
      class="flex flex-col gap-1.5"
    >
      <div class="h-1.5 overflow-hidden bg-elevated">
        <div
          class="h-full bg-inverted transition-[width]"
          :style="{ width: `${meter}%` }"
        />
      </div>
      <p class="text-xs text-muted">
        <span class="font-mono">{{ meter }}%</span> go through the rules ·
        <span class="font-mono">{{ rest }}%</span> get the service's default
      </p>
    </div>

    <div
      v-else
      class="flex flex-col gap-2"
    >
      <div class="overflow-hidden rounded-md border border-default">
        <p class="border-b border-default bg-muted/40 px-4 py-2.5 text-xs font-medium text-muted">
          Steps
        </p>

        <ol class="divide-y divide-default">
          <li
            v-for="(step, index) in rollout.steps"
            :key="step.uid"
            class="flex flex-wrap items-start gap-x-3 gap-y-2 px-4 py-3"
          >
            <span class="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-md border border-inverted font-mono text-xs text-highlighted">
              {{ index + 1 }}
            </span>

            <div class="flex flex-wrap items-start gap-2">
              <span class="mt-1 text-sm text-muted">After</span>
              <UFormField
                :name="field(`steps.${index}.amount`)"
                :eager-validation="eagerValidation"
                class="w-24"
              >
                <UInput
                  v-model.optional="step.amount"
                  type="number"
                  min="0"
                  step="1"
                  :aria-label="`Time of step ${index + 1}`"
                  :disabled="disabled"
                  class="w-full"
                  :ui="{ base: 'font-mono' }"
                />
              </UFormField>
              <USelect
                v-model="step.unit"
                :items="rolloutUnitItems"
                :aria-label="`Unit of step ${index + 1}`"
                :disabled="disabled"
                class="w-24"
              />
            </div>

            <div class="flex flex-wrap items-start gap-2">
              <span class="mt-1 text-sm text-muted">serve</span>
              <UFormField
                :name="field(`steps.${index}.percentage`)"
                :eager-validation="eagerValidation"
                class="w-24"
              >
                <UInput
                  v-model.optional="step.percentage"
                  type="number"
                  min="0"
                  max="100"
                  step="0.01"
                  :aria-label="`Percentage of step ${index + 1}`"
                  :disabled="disabled"
                  class="w-full"
                  :ui="{ base: 'font-mono' }"
                >
                  <template #trailing>
                    <span class="text-xs text-muted">%</span>
                  </template>
                </UInput>
              </UFormField>
            </div>

            <NuxtTime
              v-if="start && step.amount !== undefined"
              :datetime="stepTime(step)"
              date-style="medium"
              time-style="short"
              class="mt-1 text-xs text-muted"
            />

            <UButton
              v-if="!disabled && rollout.steps.length > 1"
              icon="i-lucide-trash"
              :aria-label="`Remove step ${index + 1}`"
              color="neutral"
              variant="ghost"
              size="sm"
              class="ms-auto"
              @click="rollout.steps.splice(index, 1)"
            />
          </li>
        </ol>

        <div
          v-if="!disabled"
          class="border-t border-default px-4 py-2.5"
        >
          <UButton
            label="Add step"
            icon="i-lucide-plus"
            color="neutral"
            variant="subtle"
            :disabled="!canAddRolloutStep(rollout.steps)"
            @click="addRolloutStep(rollout.steps)"
          />
        </div>
      </div>

      <p
        v-if="progress"
        class="text-xs text-muted"
      >
        <template v-if="progress.current && progress.next">
          Serving <span class="font-mono text-default">{{ progress.current.percentage }}%</span> now ·
          <span class="font-mono text-default">{{ progress.next.percentage }}%</span> from
          <NuxtTime
            :datetime="progress.next.at"
            date-style="medium"
            time-style="short"
          />
        </template>
        <template v-else-if="progress.current">
          Serving <span class="font-mono text-default">{{ progress.current.percentage }}%</span> since
          <NuxtTime
            :datetime="progress.current.at"
            date-style="medium"
            time-style="short"
          />
        </template>
        <template v-else-if="progress.next">
          Starts at <span class="font-mono text-default">{{ progress.next.percentage }}%</span> on
          <NuxtTime
            :datetime="progress.next.at"
            date-style="medium"
            time-style="short"
          />
        </template>
      </p>
    </div>
  </div>
</template>
