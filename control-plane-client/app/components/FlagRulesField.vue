<script setup lang="ts">
const { type, max, disabled = false, eagerValidation = false } = defineProps<{
  type: FlagType
  max: number
  disabled?: boolean
  eagerValidation?: boolean
}>()

const rules = defineModel<FlagRuleState[]>({ required: true })

const placeholder = 'Rider.city == "BANGALORE" and Rider.age > 20'

function move(index: number, offset: number) {
  const [rule] = rules.value.splice(index, 1)
  if (rule) {
    rules.value.splice(index + offset, 0, rule)
  }
}
</script>

<template>
  <div>
    <p
      v-if="!rules.length"
      class="px-4 pb-4 text-sm text-muted sm:px-6"
    >
      No rules yet, so everyone gets what Everyone else serves.
    </p>

    <ol
      v-else
      class="divide-y divide-default border-t border-default"
    >
      <li
        v-for="(rule, index) in rules"
        :key="rule.uid"
        class="px-4 py-3.5 sm:px-6"
      >
        <div class="flex max-w-4xl gap-3">
          <span class="mt-1.5 flex size-6 shrink-0 items-center justify-center rounded-md border border-inverted font-mono text-xs text-highlighted">
            {{ index + 1 }}
          </span>

          <div class="flex min-w-0 flex-1 flex-col gap-3">
            <UFormField
              :name="`rules.${index}.expression`"
              :eager-validation="eagerValidation"
            >
              <UTextarea
                v-model="rule.expression"
                :placeholder="placeholder"
                :aria-label="`Rule ${index + 1}`"
                :rows="1"
                autoresize
                class="w-full"
                :ui="{ base: 'font-mono' }"
              />
            </UFormField>

            <div class="flex items-start gap-3">
              <span class="mt-1.5 text-sm text-muted">Serve</span>
              <UFormField
                :name="`rules.${index}.value`"
                :eager-validation="eagerValidation"
                class="min-w-0 flex-1"
              >
                <FlagValueInput
                  v-model="rule.value"
                  :type="type"
                  :aria-label="`Value of rule ${index + 1}`"
                />
              </UFormField>
            </div>
          </div>

          <div
            v-if="!disabled"
            class="flex flex-col gap-1"
          >
            <UButton
              v-if="index > 0"
              icon="i-lucide-arrow-up"
              :aria-label="`Move rule ${index + 1} up`"
              color="neutral"
              variant="ghost"
              size="sm"
              @click="move(index, -1)"
            />
            <UButton
              v-if="index < rules.length - 1"
              icon="i-lucide-arrow-down"
              :aria-label="`Move rule ${index + 1} down`"
              color="neutral"
              variant="ghost"
              size="sm"
              @click="move(index, 1)"
            />
            <UButton
              icon="i-lucide-trash"
              :aria-label="`Remove rule ${index + 1}`"
              color="neutral"
              variant="ghost"
              size="sm"
              @click="rules.splice(index, 1)"
            />
          </div>
        </div>
      </li>
    </ol>

    <div
      v-if="!disabled && rules.length < max"
      class="border-t border-default px-4 py-3 sm:px-6"
    >
      <UButton
        label="Add rule"
        icon="i-lucide-plus"
        color="neutral"
        variant="subtle"
        @click="rules.push(newFlagRule(type))"
      />
    </div>
  </div>
</template>
