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

const rules = defineModel<FlagRuleState[]>({ required: true })

const placeholder = 'Rider.city == "BANGALORE" and Rider.age > 20'

const { attributesQuery, ruleChecksQuery } = useAttributes()
const { data: attributes } = useQuery(attributesQuery(projectKey))

const expressions = computed(() => [...new Set(rules.value.map(rule => rule.expression.trim()).filter(Boolean))])
const checkedExpressions = refDebounced(expressions, 400)
const { data: checks } = useQuery(() => ({
  ...ruleChecksQuery(projectKey, checkedExpressions.value),
  enabled: import.meta.client && checkedExpressions.value.length > 0,
  placeholderData: previous => previous
}))
const checksByExpression = computed(() => new Map(checks.value?.map(check => [check.expression, check])))

const attributeGroups = computed<CommandPaletteGroup<CommandPaletteItem>[]>(() => {
  const groups = new Map<string, CommandPaletteItem[]>()
  for (const attribute of attributes.value ?? []) {
    const group = attributeGroup(attribute.path)
    groups.set(group, [...groups.get(group) ?? [], { label: attribute.path, suffix: attributeTypeLabel(attribute.type) }])
  }
  return [...groups].map(([id, items]) => ({ id, label: id, items }))
})

const picking = ref<string>()
const textareas = new Map<string, { textareaRef: HTMLTextAreaElement | null }>()

function setTextarea(uid: string, textarea: unknown) {
  if (textarea) {
    textareas.set(uid, textarea as { textareaRef: HTMLTextAreaElement | null })
  } else {
    textareas.delete(uid)
  }
}

function ruleCheck(rule: FlagRuleState) {
  return checksByExpression.value.get(rule.expression.trim())
}

async function insertAttribute(rule: FlagRuleState, item: CommandPaletteItem) {
  const path = item.label ?? ''
  const textarea = textareas.get(rule.uid)?.textareaRef
  const start = textarea?.selectionStart ?? rule.expression.length
  const end = textarea?.selectionEnd ?? rule.expression.length
  rule.expression = rule.expression.slice(0, start) + path + rule.expression.slice(end)
  picking.value = undefined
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
        <div class="flex max-w-4xl gap-3">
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
                  :ref="textarea => setTextarea(rule.uid, textarea)"
                  v-model="rule.expression"
                  :placeholder="placeholder"
                  :aria-label="`Rule ${index + 1}`"
                  :rows="1"
                  autoresize
                  class="w-full"
                  :ui="{ base: 'font-mono', trailing: 'inset-y-1 pe-1' }"
                >
                  <template
                    v-if="!disabled"
                    #trailing
                  >
                    <UPopover
                      :open="picking === rule.uid"
                      :content="{ align: 'end', onCloseAutoFocus: event => event.preventDefault() }"
                      @update:open="open => picking = open ? rule.uid : undefined"
                    >
                      <UButton
                        icon="i-lucide-braces"
                        :aria-label="`Insert an attribute into rule ${index + 1}`"
                        color="neutral"
                        variant="ghost"
                        size="xs"
                      />

                      <template #content>
                        <UCommandPalette
                          :groups="attributeGroups"
                          placeholder="Search attributes"
                          class="h-72 w-72"
                          @update:model-value="item => insertAttribute(rule, item)"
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

              <ul
                v-if="ruleCheck(rule)?.error || ruleCheck(rule)?.warnings.length"
                class="flex flex-col gap-1 text-xs text-default"
                aria-live="polite"
              >
                <li
                  v-if="ruleCheck(rule)?.error"
                  class="flex items-start gap-1.5"
                >
                  <UIcon
                    name="i-lucide-circle-x"
                    class="mt-0.5 size-3.5 shrink-0 text-error"
                  />
                  <span class="min-w-0 break-words">{{ ruleCheck(rule)?.error }}</span>
                </li>
                <li
                  v-for="warning in ruleCheck(rule)?.warnings"
                  :key="`${warning.code} ${warning.message}`"
                  class="flex items-start gap-1.5"
                >
                  <UIcon
                    name="i-lucide-triangle-alert"
                    class="mt-0.5 size-3.5 shrink-0 text-warning"
                  />
                  <span class="min-w-0 break-words">{{ warning.message }}</span>
                </li>
              </ul>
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
