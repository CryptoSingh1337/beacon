<script setup lang="ts">
const props = defineProps<{
  code: string
  language: CodeLanguage
}>()

const tokenClasses: Record<TokenKind, string> = {
  keyword: 'text-primary',
  identifier: 'text-sky-700 dark:text-sky-300',
  property: 'text-sky-700 dark:text-sky-300',
  string: 'text-emerald-700 dark:text-emerald-300',
  number: 'text-violet-700 dark:text-violet-300',
  operator: 'font-medium text-highlighted',
  punctuation: 'text-muted',
  comment: 'text-dimmed italic',
  prompt: 'text-dimmed select-none',
  text: ''
}

const tokens = computed(() => highlight(props.code, props.language))
</script>

<template>
  <span
    v-for="(token, index) in tokens"
    :key="index"
    :class="tokenClasses[token.kind]"
  >{{ token.text }}</span>
</template>
