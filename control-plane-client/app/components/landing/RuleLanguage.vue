<script setup lang="ts">
const syntax = [{
  icon: 'i-lucide-equal',
  title: 'Compare',
  operators: ['==', '>', '<', '>=', '<='],
  description: 'Numbers, strings and booleans, reached with dotted paths like Rider.address.city.'
}, {
  icon: 'i-lucide-list-checks',
  title: 'Match lists',
  operators: ['in one of', 'in all of'],
  description: 'Check a value against a list, or require an array of tags to contain every one.'
}, {
  icon: 'i-lucide-git-merge',
  title: 'Combine',
  operators: ['and', 'or', 'not(…)', '( )'],
  description: 'Group conditions with parentheses. Evaluation stops as soon as the answer is known.'
}, {
  icon: 'i-lucide-shield-alert',
  title: 'Fail loudly',
  operators: [],
  description: 'Syntax errors, missing fields and type mismatches come back as errors you can handle.'
}]
</script>

<template>
  <UPageSection
    id="rules"
    orientation="horizontal"
    headline="Rule language"
    title="Targeting rules you can read out loud."
    description="A rule is a boolean expression over the data your service passes in. If you can say who a feature is for, you can write the rule."
    :ui="{ root: 'border-y border-default bg-muted/30', container: 'lg:items-start lg:gap-x-20' }"
  >
    <template #body>
      <ul class="space-y-6">
        <li
          v-for="item in syntax"
          :key="item.title"
          class="flex gap-4"
        >
          <span class="flex size-9 shrink-0 items-center justify-center rounded-lg border border-default bg-default">
            <UIcon
              :name="item.icon"
              class="size-4.5 text-primary"
            />
          </span>

          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5">
              <h3 class="font-semibold text-highlighted">
                {{ item.title }}
              </h3>
              <span
                v-if="item.operators.length"
                class="flex flex-wrap gap-1"
              >
                <code
                  v-for="operator in item.operators"
                  :key="operator"
                  class="rounded-md border border-default bg-default px-1.5 py-0.5 font-mono text-xs text-highlighted"
                >{{ operator }}</code>
              </span>
            </div>
            <p class="mt-1 text-sm/6 text-muted">
              {{ item.description }}
            </p>
          </div>
        </li>
      </ul>
    </template>

    <template #links>
      <UButton
        :to="repoLinks.ruleLanguage"
        target="_blank"
        label="Rule language reference"
        trailing-icon="i-lucide-arrow-right"
        color="neutral"
        variant="outline"
      />

      <UButton
        :to="repoLinks.grammar"
        target="_blank"
        label="Read the grammar"
        icon="i-lucide-file-code-2"
        color="neutral"
        variant="ghost"
      />
    </template>

    <LandingRuleExplorer />
  </UPageSection>
</template>
