<script setup lang="ts">
import type { CommandPaletteGroup, CommandPaletteItem } from '@nuxt/ui'
import { refDebounced } from '@vueuse/core'

const { projectKey, type, max, disabled = false, eagerValidation = false } = defineProps<{
  projectKey: string
  type: FlagType
  max: number
  disabled?: boolean
  eagerValidation?: boolean
}>()

type TextareaInstance = { textareaRef: HTMLTextAreaElement | null } | null

const rules = defineModel<FlagRuleState[]>({ required: true })

const placeholder = 'Rider.city == "BANGALORE" and Rider.age > 20'

const { attributesQuery, ruleChecksQuery } = useAttributes()
const { data: attributes } = useQuery(attributesQuery(projectKey))

const expressions = computed(() => [...new Set(rules.value.map(rule => rule.expression.trim()).filter(Boolean))].sort())
const checkedExpressions = refDebounced(expressions, 400)
const { data: checks } = useQuery(() => ({
  ...ruleChecksQuery(projectKey, checkedExpressions.value),
  placeholderData: previous => previous
}))

const attributeGroups = computed<CommandPaletteGroup<CommandPaletteItem>[]>(() => {
  const groups = new Map<string, CommandPaletteItem[]>()
  for (const attribute of attributes.value ?? []) {
    const group = attribute.path.split('.')[0]!
    groups.set(group, [...groups.get(group) ?? [], { label: attribute.path, suffix: attributeTypeLabel(attribute.type) }])
  }
  return [...groups].map(([id, items]) => ({ id, label: id, items }))
})

const textareas: Record<string, TextareaInstance> = {}

async function insertAttribute(rule: FlagRuleState, path: string) {
  const textarea = textareas[rule.uid]?.textareaRef
  const start = textarea?.selectionStart ?? rule.expression.length
  const end = textarea?.selectionEnd ?? rule.expression.length
  rule.expression = rule.expression.slice(0, start) + path + rule.expression.slice(end)
  await nextTick()
  textarea?.focus()
  textarea?.setSelectionRange(start + path.length, start + path.length)
}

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
        <div class="flex gap-3">
          <span class="mt-1.5 flex size-6 shrink-0 items-center justify-center rounded-md border border-inverted font-mono text-xs text-highlighted">
            {{ index + 1 }}
          </span>

          <div class="flex min-w-0 flex-1 flex-col gap-3">
            <div class="flex flex-col gap-1.5">
              <UFormField
                :name="`rules.${index}.expression`"
                :eager-validation="eagerValidation"
              >
                <UTextarea
                  :ref="textarea => { textareas[rule.uid] = textarea as TextareaInstance }"
                  v-model="rule.expression"
                  :placeholder="placeholder"
                  :aria-label="`Rule ${index + 1}`"
                  :rows="1"
                  autoresize
                  class="w-full"
                  spellcheck="false"
                  :ui="{ base: 'font-mono', trailing: 'inset-y-1 pe-1' }"
                >
                  <template
                    v-if="!disabled"
                    #trailing
                  >
                    <UPopover :content="{ align: 'end', onCloseAutoFocus: event => event.preventDefault() }">
                      <UButton
                        icon="i-lucide-braces"
                        :aria-label="`Insert an attribute into rule ${index + 1}`"
                        color="neutral"
                        variant="ghost"
                        size="xs"
                      />

                      <template #content="{ close }">
                        <UCommandPalette
                          :groups="attributeGroups"
                          placeholder="Search attributes"
                          class="h-72 w-72"
                          @update:model-value="item => { close(); insertAttribute(rule, item.label ?? '') }"
                        >
                          <template #empty="{ searchTerm }">
                            <p v-if="searchTerm">
                              No attribute matches.
                            </p>
                            <p v-else>
                              No attributes yet.
                              <ULink
                                :to="`/projects/${projectKey}/attributes`"
                                class="text-primary hover:underline"
                              >
                                Declare them
                              </ULink>
                            </p>
                          </template>
                        </UCommandPalette>
                      </template>
                    </UPopover>
                  </template>
                </UTextarea>
              </UFormField>

              <FlagRuleChecks
                :rule="rule"
                :checks="checks"
              />
            </div>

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
