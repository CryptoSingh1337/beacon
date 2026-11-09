<script setup lang="ts">
const { comparison, beforeLabel = '', afterLabel = '', absent = { before: 'Not in this version', after: 'Not in this version' }, single } = defineProps<{
  comparison: FlagComparison
  beforeLabel?: string
  afterLabel?: string
  absent?: { before: string, after: string }
  single?: boolean
}>()

const sides = computed(() => single ? ['after' as const] : ['before' as const, 'after' as const])

function caption(side: 'before' | 'after') {
  return side === 'before' ? beforeLabel : afterLabel
}

function ruleOf(side: 'before' | 'after') {
  return comparison.kind === 'rule' ? comparison[side] : null
}

function valueCode(rule: FlagRule) {
  return JSON.stringify(rule.value, null, 2)
}
</script>

<template>
  <div class="flex flex-col gap-2">
    <div class="flex flex-wrap items-center gap-2">
      <p class="text-sm font-semibold text-highlighted">
        {{ comparison.label }}
      </p>
      <template v-if="!single">
        <UBadge
          v-if="comparison.status === 'added'"
          label="Added"
          color="success"
          icon="i-lucide-plus"
        />
        <UBadge
          v-else-if="comparison.status === 'removed'"
          label="Removed"
          color="error"
          icon="i-lucide-minus"
        />
        <UBadge
          v-else-if="comparison.status === 'changed'"
          label="Changed"
        />
        <UBadge
          v-if="comparison.kind === 'rule' && comparison.from"
          :label="`Moved from ${comparison.from} to ${comparison.to}`"
          variant="outline"
        />
      </template>
    </div>

    <div
      class="grid gap-3"
      :class="{ 'sm:grid-cols-2': !single }"
    >
      <div
        v-for="side in sides"
        :key="side"
        class="flex min-w-0 flex-col gap-1"
      >
        <p
          v-if="!single"
          class="text-xs font-medium text-muted"
        >
          {{ caption(side) }}
        </p>

        <template v-if="comparison.kind === 'text'">
          <p
            v-if="comparison[side]"
            class="rounded-md border border-default px-3 py-2 text-sm break-words text-highlighted"
          >
            {{ comparison[side] }}
          </p>
          <p
            v-else
            class="rounded-md border border-dashed border-default px-3 py-2 text-sm text-muted"
          >
            None
          </p>
        </template>

        <template v-else-if="comparison.kind === 'expression'">
          <code class="rounded-md border border-default bg-muted/40 px-3 py-2 font-mono text-xs break-words whitespace-pre-wrap"><HighlightedCode
            :code="comparison[side] ?? ''"
            language="rule"
          /></code>
        </template>

        <template v-else-if="comparison.kind === 'time'">
          <p class="rounded-md border border-default px-3 py-2 text-sm text-highlighted">
            <NuxtTime
              v-if="comparison[side]"
              :datetime="comparison[side]!"
              date-style="medium"
              time-style="short"
            />
            <template v-else>
              Never
            </template>
          </p>
        </template>

        <template v-else-if="comparison.kind === 'rollout'">
          <div
            v-if="comparison[side]"
            class="flex flex-col gap-1.5 rounded-md border border-default bg-muted/40 px-3 py-2 text-xs"
          >
            <p class="text-sm text-highlighted">
              {{ rolloutTypeLabel(comparison[side]!.type) }}
              <template v-if="comparison[side]!.type === 'PERCENTAGE'">
                · <span class="font-mono">{{ comparison[side]!.config.percentage }}%</span>
              </template>
            </p>
            <p class="text-muted">
              Split by <span class="font-mono text-default">{{ comparison[side]!.config.attribute }}</span>
            </p>
            <template v-if="comparison[side]!.type === 'GRADUAL'">
              <p
                v-if="comparison[side]!.starts_at"
                class="text-muted"
              >
                Starts
                <NuxtTime
                  :datetime="comparison[side]!.starts_at!"
                  date-style="medium"
                  time-style="short"
                  class="text-default"
                />
              </p>
              <ol class="flex flex-col gap-0.5">
                <li
                  v-for="(step, index) in comparison[side]!.config.steps"
                  :key="index"
                  class="flex gap-1"
                >
                  <span class="font-mono text-highlighted">{{ step.percentage }}%</span>
                  <span class="text-muted">
                    {{ step.after_minutes ? `after ${rolloutOffsetLabel(step.after_minutes)}` : 'at the start' }}
                  </span>
                </li>
              </ol>
            </template>
          </div>
          <p
            v-else
            class="rounded-md border border-default px-3 py-2 text-sm text-highlighted"
          >
            Everyone
          </p>
        </template>

        <template v-else>
          <div
            v-if="ruleOf(side)"
            class="flex flex-col gap-2 rounded-md border border-default bg-muted/40 px-3 py-2"
          >
            <code
              v-if="ruleOf(side)!.expression"
              class="font-mono text-xs break-words whitespace-pre-wrap"
            ><HighlightedCode
              :code="ruleOf(side)!.expression!"
              language="rule"
            /></code>
            <div class="flex items-start gap-2">
              <span class="text-xs text-muted">Serves</span>
              <pre class="min-w-0 overflow-x-auto font-mono text-xs"><HighlightedCode
                :code="valueCode(ruleOf(side)!)"
                language="json"
              /></pre>
            </div>
          </div>
          <p
            v-else-if="comparison.key === 'everyone-else'"
            class="rounded-md border border-default px-3 py-2 text-sm text-highlighted"
          >
            The default in the service's code
          </p>
          <p
            v-else
            class="rounded-md border border-dashed border-default px-3 py-2 text-sm text-muted"
          >
            {{ absent[side] }}
          </p>
        </template>
      </div>
    </div>
  </div>
</template>
