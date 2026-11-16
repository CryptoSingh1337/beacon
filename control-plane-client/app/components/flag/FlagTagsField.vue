<script setup lang="ts">
const { project, environment } = defineProps<{
  project: Project
  environment: Environment
}>()

const tags = defineModel<string[]>({ required: true })

const { flagTagsQuery } = useFlags()
const { data: used, isPending } = useQuery(flagTagsQuery(project.key, environment.id))

const full = computed(() => tags.value.length >= maxFlagTags)

const items = computed(() => [...new Set([...(used.value ?? []), ...tags.value])].sort().map(tag => ({
  label: tag,
  value: tag,
  disabled: full.value && !tags.value.includes(tag)
})))

function addTag(text: string) {
  const tag = slugFromText(text)
  if (tag && !full.value && !tags.value.includes(tag)) {
    tags.value = [...tags.value, tag]
  }
}
</script>

<template>
  <UInputMenu
    v-model="tags"
    :items="items"
    value-key="value"
    multiple
    open-on-click
    :create-item="full ? false : 'always'"
    placeholder="Add tags"
    :loading="isPending"
    spellcheck="false"
    class="w-full"
    @create="addTag"
  />
</template>
