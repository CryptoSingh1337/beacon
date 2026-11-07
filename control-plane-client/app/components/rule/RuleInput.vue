<script setup lang="ts">
import type { CommandPaletteGroup, CommandPaletteItem } from '@nuxt/ui'

const { projectKey, label, placeholder, segments, disabled = false } = defineProps<{
  projectKey: string
  label: string
  placeholder?: string
  segments?: Segment[]
  disabled?: boolean
}>()

const expression = defineModel<string>({ required: true })

const { attributesQuery } = useAttributes()
const { data: attributes } = useQuery(attributesQuery(projectKey))

const textarea = useTemplateRef<{ textareaRef: HTMLTextAreaElement | null }>('textarea')

const groups = computed<CommandPaletteGroup<CommandPaletteItem>[]>(() => {
  const attributeGroups = new Map<string, CommandPaletteItem[]>()
  for (const attribute of attributes.value ?? []) {
    const group = attribute.path.split('.')[0]!
    attributeGroups.set(group, [...attributeGroups.get(group) ?? [], { label: attribute.path, suffix: attributeTypeLabel(attribute.type), text: attribute.path }])
  }
  const all = [...attributeGroups].map(([id, items]) => ({ id, label: id, items }))
  if (segments?.length) {
    all.push({
      id: 'segments',
      label: 'Segments',
      items: segments.map(segment => ({ label: segment.key, suffix: segment.name, text: `in segment "${segment.key}"` }))
    })
  }
  return all
})

async function insert(text: string) {
  const element = textarea.value?.textareaRef
  const start = element?.selectionStart ?? expression.value.length
  const end = element?.selectionEnd ?? expression.value.length
  expression.value = expression.value.slice(0, start) + text + expression.value.slice(end)
  await nextTick()
  element?.focus()
  element?.setSelectionRange(start + text.length, start + text.length)
}
</script>

<template>
  <UTextarea
    ref="textarea"
    v-model="expression"
    :placeholder="placeholder"
    :aria-label="label"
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
          :aria-label="segments ? `Insert an attribute or segment into ${label.toLowerCase()}` : `Insert an attribute into ${label.toLowerCase()}`"
          color="neutral"
          variant="ghost"
          size="xs"
        />

        <template #content="{ close }">
          <UCommandPalette
            :groups="groups"
            :placeholder="segments ? 'Search attributes and segments' : 'Search attributes'"
            class="h-72 w-72"
            @update:model-value="item => { close(); insert(item.text ?? '') }"
          >
            <template #empty="{ searchTerm }">
              <p v-if="searchTerm">
                {{ segments ? 'No attribute or segment matches.' : 'No attribute matches.' }}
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
</template>
