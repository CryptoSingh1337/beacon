<script setup lang="ts">
const goExample = `import evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"

engine := evalengine.New(1000)

evaluation := engine.Evaluate(evalengine.Input{
\tRules: []evalengine.Rule{
\t\t{Id: "bangalore", Expression: \`Rider.city == "Bangalore" and Rider.age > 20\`},
\t},
\tData: map[string]any{
\t\t"Rider": map[string]any{"city": "Bangalore", "age": 40},
\t},
})`

const curlExample = `curl -X POST localhost:9090/evaluate \\
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \\
  -d '{"rule": "Rider.city == \\"Bangalore\\" and Rider.age > 20", "data": {"Rider": {"city": "Bangalore", "age": 40}}}'`

const snippets = [{
  value: 'http',
  label: 'HTTP API',
  icon: 'i-lucide-terminal',
  language: 'shell' as const,
  code: `$ cd control-plane-server
$ docker compose up -d
$ go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon?sslmode=disable'
$ GO_ENV=dev go run ./cmd

$ ${curlExample}

{"data": {"result": true}}`,
  copy: curlExample,
  note: 'Needs Go 1.27+ and Docker. Send the request from a second terminal.',
  steps: [
    { title: 'Start PostgreSQL', text: '`docker compose up -d` runs it in Docker on port 5432.' },
    { title: 'Apply the migrations', text: '`cmd/migrate` creates Beacon\'s tables.' },
    { title: 'Start the server', text: 'The API listens on `localhost:9090`.' },
    { title: 'Send a rule', text: '`POST /evaluate` checks the rule against the data and returns the result.' }
  ]
}, {
  value: 'go',
  label: 'Go library',
  icon: 'i-simple-icons-go',
  language: 'go' as const,
  code: goExample,
  copy: goExample,
  note: 'evaluation.Matched == true, evaluation.RuleId == "bangalore"',
  steps: [
    { title: 'Import the engine', text: 'The package is `evalengine`, which the import path doesn\'t end in, so import it under that name.' },
    { title: 'Create an engine', text: '`New(1000)` keeps up to 1,000 compiled rules and reuses them across calls.' },
    { title: 'Evaluate the rules', text: '`Evaluate` runs the rules in order against your data, and the first match wins. A rule that fails, such as one naming a missing field, doesn\'t match, and its error is in `evaluation.Rules`.' }
  ]
}]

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
    id="quickstart"
    :ui="{ root: 'border-y border-default bg-muted/30' }"
  >
    <div class="grid gap-10 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] lg:items-start lg:gap-x-20">
      <div>
        <h2 class="text-2xl font-semibold tracking-tight text-highlighted">
          Try the rule engine now.
        </h2>
        <p class="mt-4 max-w-md text-base/7 text-pretty text-muted">
          The rule engine and the HTTP API already work. Start the server and send it a rule, or call the engine straight from Go.
        </p>

        <ol class="mt-8 max-w-md space-y-5">
          <li
            v-for="(step, index) in snippet.steps"
            :key="step.title"
            class="flex gap-4"
          >
            <span class="flex size-7 shrink-0 items-center justify-center rounded-lg border border-default bg-default font-mono text-xs font-medium text-primary">{{ index + 1 }}</span>

            <div class="min-w-0">
              <p class="font-medium text-highlighted">
                {{ step.title }}
              </p>
              <p class="mt-1 text-sm/6 text-pretty text-muted">
                <template
                  v-for="(part, partIndex) in step.text.split('`')"
                  :key="partIndex"
                >
                  <code
                    v-if="partIndex % 2"
                    class="font-mono text-[13px] text-highlighted"
                  >{{ part }}</code>
                  <template v-else>
                    {{ part }}
                  </template>
                </template>
              </p>
            </div>
          </li>
        </ol>
      </div>

      <div class="min-w-0 overflow-hidden rounded-2xl border border-default bg-default shadow-xl shadow-neutral-900/5 dark:shadow-black/40">
        <div class="flex items-center justify-between gap-3 border-b border-default bg-muted/60 px-3 py-2">
          <UTabs
            v-model="selected"
            :items="snippets"
            :content="false"
            size="xs"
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

        <pre class="h-[29rem] overflow-y-auto p-5 font-mono text-[13px]/6 break-words whitespace-pre-wrap [tab-size:4] sm:h-[22rem]"><HighlightedCode
          :key="snippet.value"
          :code="snippet.code"
          :language="snippet.language"
        /></pre>

        <p class="flex items-center gap-2 border-t border-default px-5 py-3 font-mono text-xs text-muted">
          <UIcon
            name="i-lucide-corner-down-right"
            class="size-3.5 text-primary"
          />
          {{ snippet.note }}
        </p>
      </div>
    </div>
  </UPageSection>
</template>
