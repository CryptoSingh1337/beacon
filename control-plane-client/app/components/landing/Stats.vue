<script setup lang="ts">
const stats = [
  { value: '~400 ns', label: 'to check a flag whose rule is a single comparison' },
  { value: '0', label: 'network calls when a service checks a flag' },
  { value: '1', label: 'rule engine, shared by the server and the SDK' },
  { value: '4', label: 'flag types: boolean, string, number and JSON' }
]
</script>

<template>
  <UContainer class="relative -mt-4 sm:-mt-8">
    <dl class="grid grid-cols-2 gap-px overflow-hidden rounded-2xl border border-default bg-(--ui-border) lg:grid-cols-4">
      <div
        v-for="stat in stats"
        :key="stat.value + stat.label"
        class="flex flex-col-reverse gap-2 bg-default p-5 sm:p-8"
      >
        <dt class="text-sm/6 text-pretty text-muted">
          {{ stat.label }}
        </dt>
        <dd class="font-mono text-3xl font-semibold tracking-tight text-highlighted sm:text-4xl">
          {{ stat.value }}
        </dd>
      </div>
    </dl>

    <p class="mt-3 text-right text-xs text-dimmed">
      Measured on an Intel Core i5-13400F with Go 1.27.
      <ULink
        :to="repoLinks.benchmarks"
        target="_blank"
        class="underline underline-offset-2 hover:text-muted"
      >
        Full benchmark report
      </ULink>
    </p>
  </UContainer>
</template>
