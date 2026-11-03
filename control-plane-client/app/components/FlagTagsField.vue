<script setup lang="ts">
const { project, environment } = defineProps<{
  project: Project
  environment: Environment
}>()

const tags = defineModel<string[]>({ required: true })

const { flagTagsQuery } = useFlags()
const { data: used, isPending } = useQuery(flagTagsQuery(project.key, environment.id))

const items = computed(() => [...new Set([...(used.value ?? []), ...tags.value])].sort())

function addTag(text: string) {
  const tag = flagTagFromText(text)
  if (tag && !tags.value.includes(tag)) {
    tags.value = [...tags.value, tag]
  }
}
</script>

<template>
  <UInputMenu
    v-model="tags"
    :items="items"
    multiple
    open-on-click
    create-item="always"
    placeholder="Add tags"
    :loading="isPending"
    spellcheck="false"
    class="w-full"
    @create="addTag"
  />
</template>
