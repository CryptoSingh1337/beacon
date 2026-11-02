<script setup lang="ts">
type Outcome = boolean | 'error'

const riders = [{
  value: 'asha',
  label: 'Asha · Bangalore',
  data: `{
  "Rider": {
    "city": "BANGALORE",
    "age": 34,
    "verified": true,
    "tags": ["vip"]
  }
}`
}, {
  value: 'vikram',
  label: 'Vikram · Delhi',
  data: `{
  "Rider": {
    "city": "DELHI",
    "age": 19,
    "verified": false,
    "tags": ["new", "vip"]
  }
}`
}]

const rules: { source: string, outcomes: Record<string, Outcome> }[] = [
  { source: 'Rider.city == "BANGALORE" and Rider.age > 20', outcomes: { asha: true, vikram: false } },
  { source: 'Rider.verified == true', outcomes: { asha: true, vikram: false } },
  { source: 'Rider.city in one of ["BANGALORE", "DELHI"]', outcomes: { asha: true, vikram: true } },
  { source: 'Rider.tags in all of ["vip", "new"]', outcomes: { asha: false, vikram: true } },
  { source: '(Rider.age < 25 or Rider.age > 60) and not(Rider.city == "MUMBAI")', outcomes: { asha: false, vikram: true } },
  { source: 'Rider.plan == "pro"', outcomes: { asha: 'error', vikram: 'error' } }
]

const selected = ref(riders[0]!.value)
const rider = computed(() => riders.find(candidate => candidate.value === selected.value) ?? riders[0]!)

function badge(outcome: Outcome | undefined) {
  if (outcome === 'error') return { label: 'unknown identifier', color: 'error' as const }
  return outcome ? { label: 'true', color: 'success' as const } : { label: 'false', color: 'neutral' as const }
}
</script>

<template>
  <div class="overflow-hidden rounded-2xl border border-default bg-default shadow-xl shadow-neutral-900/5 dark:shadow-black/40">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-default bg-muted/60 px-4 py-3">
      <span class="font-mono text-xs text-muted">Evaluate against</span>

      <UTabs
        v-model="selected"
        :items="riders"
        :content="false"
        size="xs"
        aria-label="Choose the rider data to evaluate"
      />
    </div>

    <pre
      class="overflow-x-auto border-b border-default px-4 py-3.5 font-mono text-[13px]/6"
    ><HighlightedCode
      :code="rider.data"
      language="json"
    /></pre>

    <ul
      class="divide-y divide-default"
      aria-live="polite"
    >
      <li
        v-for="rule in rules"
        :key="rule.source"
        class="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
      >
        <code class="font-mono text-[13px]/6 break-words">
          <HighlightedCode
            :code="rule.source"
            language="rule"
          />
        </code>

        <UBadge
          v-bind="badge(rule.outcomes[selected])"
          variant="subtle"
          class="shrink-0 self-start font-mono sm:self-center"
        />
      </li>
    </ul>

    <p class="flex items-start gap-2 border-t border-default bg-muted/40 px-4 py-3 text-xs/5 text-muted">
      <UIcon
        name="i-lucide-info"
        class="mt-0.5 size-3.5 shrink-0"
      />
      The server and the SDK share one engine, so a rule gives the same answer wherever it runs. A missing field is an error, never a silent false.
    </p>
  </div>
</template>
