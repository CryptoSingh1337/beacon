<script setup lang="ts">
const draftFlags = [
  { key: 'new-checkout', on: true, rule: 'Rider.city == "BANGALORE"' },
  { key: 'surge-pricing', on: false, rule: 'Rider.age > 20' }
]

const satellites = [
  { label: 'checkout-api', position: 'top-6 left-[12%]' },
  { label: 'rider-app', position: 'top-8 right-[10%]' },
  { label: 'pricing-service', position: 'bottom-6 left-1/2 -translate-x-1/2' }
]

const cachedFlags = [
  { key: 'new-checkout', version: 15, on: true },
  { key: 'surge-pricing', version: 3, on: false },
  { key: 'dark-mode', version: 7, on: true }
]
</script>

<template>
  <UPageSection
    id="how-it-works"
    headline="How it works"
    title="Change it once. Every service hears about it."
    description="The Beacon server stores your flags and broadcasts each change. Services keep a copy in memory and evaluate rules themselves, so checking a flag never waits on the network."
  >
    <ol class="grid gap-6 lg:grid-cols-3">
      <LandingStepCard
        :step="1"
        title="Define flags and rules"
        description="Create a flag in an environment and write the rule that turns it on, such as enabling the new checkout only for riders in Bangalore."
      >
        <div class="w-full max-w-xs space-y-2.5">
          <div
            v-for="flag in draftFlags"
            :key="flag.key"
            class="rounded-lg border border-default bg-default p-3 shadow-sm"
          >
            <div class="flex items-center justify-between gap-3">
              <span class="font-mono text-xs font-medium text-highlighted">{{ flag.key }}</span>
              <LandingToggleGlyph :on="flag.on" />
            </div>
            <p class="mt-1.5 truncate font-mono text-[11px]">
              <HighlightedCode
                :code="flag.rule"
                language="rule"
              />
            </p>
          </div>
        </div>
      </LandingStepCard>

      <LandingStepCard
        :step="2"
        title="Beacon broadcasts the change"
        description="Every create and update is pushed over a Server-Sent Events stream to each connected service. No polling, no redeploy, no restart."
      >
        <div class="absolute inset-0">
          <div
            v-for="ring in 3"
            :key="ring"
            class="absolute top-1/2 left-1/2 size-80 animate-beacon-radiate rounded-full border border-primary/40 motion-reduce:hidden"
            :style="{ animationDelay: `${(ring - 1) * -3.3}s` }"
          />
          <div class="absolute top-1/2 left-1/2 size-24 -translate-1/2 rounded-full border border-dashed border-(--ui-border-accented)" />
          <div class="absolute top-1/2 left-1/2 size-40 -translate-1/2 rounded-full border border-dashed border-default" />
        </div>

        <div class="relative flex size-12 items-center justify-center rounded-full border border-primary/40 bg-default shadow-[0_0_32px_-6px_var(--ui-primary)]">
          <BeaconMark class="size-6 text-primary" />
        </div>

        <span
          v-for="satellite in satellites"
          :key="satellite.label"
          class="absolute flex items-center gap-1.5 rounded-full border border-default bg-default px-2 py-1 font-mono text-[10px] text-muted shadow-sm"
          :class="satellite.position"
        >
          <span class="size-1.5 rounded-full bg-emerald-500" />
          {{ satellite.label }}
        </span>
      </LandingStepCard>

      <LandingStepCard
        :step="3"
        title="Services evaluate locally"
        description="The SDK keeps the latest flags and compiled rules in memory. Checking a flag is a function call, and a service keeps its last known flags if the connection drops."
      >
        <div class="w-full max-w-xs overflow-hidden rounded-lg border border-default bg-default shadow-sm">
          <div class="flex items-center justify-between border-b border-default px-3 py-2">
            <span class="flex items-center gap-1.5 font-mono text-[11px] text-muted">
              <UIcon
                name="i-lucide-cpu"
                class="size-3.5"
              />
              in-memory cache
            </span>
            <span class="font-mono text-[11px] text-emerald-700 dark:text-emerald-400">0 network calls</span>
          </div>
          <ul class="divide-y divide-default">
            <li
              v-for="flag in cachedFlags"
              :key="flag.key"
              class="flex items-center justify-between gap-3 px-3 py-2 font-mono text-xs"
            >
              <span class="truncate text-highlighted">{{ flag.key }}</span>
              <span class="flex items-center gap-3">
                <span class="text-dimmed">v{{ flag.version }}</span>
                <LandingToggleGlyph :on="flag.on" />
              </span>
            </li>
          </ul>
        </div>
      </LandingStepCard>
    </ol>
  </UPageSection>
</template>
