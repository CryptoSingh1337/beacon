<script setup lang="ts">
import type { TabsItem } from '@nuxt/ui'

const milestones = [
  { label: 'Rule language, compiler and evaluator', done: true },
  { label: 'HTTP server with POST /evaluate', done: true },
  { label: 'Flag and rule management API', done: false },
  { label: 'SSE update stream', done: false },
  { label: 'Service SDK', done: false }
]

const goExample = `import evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"

engine := evalengine.NewEngine()

ok, err := engine.Evaluate(
\t\`Rider.city == "Bangalore" and Rider.age > 20\`,
\tmap[string]any{
\t\t"Rider": map[string]any{"city": "Bangalore", "age": 40},
\t},
)`

const curlExample = `curl -X POST localhost:8080/evaluate \\
  -H 'Content-Type: application/json' \\
  -d '{
    "rule": "Rider.city == \\"Bangalore\\" and Rider.age > 20",
    "data": {"Rider": {"city": "Bangalore", "age": 40}}
  }'`

const snippets = [{
  value: 'http',
  label: 'HTTP API',
  icon: 'i-lucide-terminal',
  language: 'shell' as const,
  code: `$ cd server && go run ./cmd

$ ${curlExample}

{"data": {"result": true}, "error": null}`,
  copy: curlExample
}, {
  value: 'go',
  label: 'Go library',
  icon: 'i-simple-icons-go',
  language: 'go' as const,
  code: goExample,
  copy: goExample
}]

const tabs: TabsItem[] = snippets.map(({ value, label, icon }) => ({ value, label, icon }))

const selected = ref(snippets[0]!.value)
const snippet = computed(() => snippets.find(candidate => candidate.value === selected.value) ?? snippets[0]!)
const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  await navigator.clipboard.writeText(snippet.value.copy)
  copied.value = true
  clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copied.value = false
  }, 2000)
}

onBeforeUnmount(() => clearTimeout(copiedTimer))
</script>

<template>
  <UPageSection
    id="roadmap"
    orientation="horizontal"
    headline="Roadmap"
    title="Building in the open."
    description="The rule engine and the HTTP server work today, so you can try the rule language right now. Flag management, the live update stream and the SDK are next."
    :ui="{ container: 'lg:items-start lg:gap-x-20' }"
  >
    <template #body>
      <ol class="relative space-y-5 before:absolute before:top-2 before:bottom-2 before:left-[9px] before:w-px before:bg-(--ui-border-accented)">
        <li
          v-for="milestone in milestones"
          :key="milestone.label"
          class="relative flex items-center gap-4"
        >
          <span
            class="relative flex size-5 shrink-0 items-center justify-center rounded-full"
            :class="milestone.done ? 'bg-primary text-inverted' : 'border border-dashed border-(--ui-border-accented) bg-default'"
          >
            <UIcon
              v-if="milestone.done"
              name="i-lucide-check"
              class="size-3"
            />
          </span>

          <span
            class="flex-1 text-sm"
            :class="milestone.done ? 'font-medium text-highlighted' : 'text-muted'"
          >
            {{ milestone.label }}
          </span>

          <UBadge
            :label="milestone.done ? 'Done' : 'Planned'"
            :color="milestone.done ? 'primary' : 'neutral'"
            variant="subtle"
            size="sm"
          />
        </li>
      </ol>
    </template>

    <template #links>
      <UButton
        :to="repoLinks.issues"
        target="_blank"
        label="Follow progress on GitHub"
        icon="i-simple-icons-github"
        color="neutral"
        variant="outline"
      />
    </template>

    <div class="overflow-hidden rounded-2xl border border-default bg-default shadow-xl shadow-neutral-900/5 dark:shadow-black/40">
      <div class="flex items-center justify-between gap-3 border-b border-default bg-muted/60 py-2 ps-2 pe-3">
        <UTabs
          v-model="selected"
          :items="tabs"
          :content="false"
          variant="link"
          size="sm"
          color="primary"
          aria-label="Choose how to try the rule engine"
        />

        <UButton
          :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
          :aria-label="copied ? 'Copied' : 'Copy code'"
          color="neutral"
          variant="ghost"
          size="sm"
          @click="copy"
        />
      </div>

      <pre class="min-h-72 overflow-x-auto p-5 font-mono text-[13px]/6 [tab-size:4] [scrollbar-color:var(--ui-border-accented)_transparent] [scrollbar-width:thin]"><HighlightedCode
        :key="snippet.value"
        :code="snippet.code"
        :language="snippet.language"
      /></pre>

      <p class="flex items-center gap-2 border-t border-default px-5 py-3 font-mono text-xs text-muted">
        <UIcon
          name="i-lucide-corner-down-right"
          class="size-3.5 text-primary"
        />
        <template v-if="snippet.value === 'http'">
          Start the server, then send the request from a second terminal.
        </template>
        <template v-else>
          ok == true, err == nil
        </template>
      </p>
    </div>
  </UPageSection>
</template>
