<script setup lang="ts">
const environments = [
  { key: 'development', on: true, rule: 'Rider.age >= 18' },
  { key: 'staging', on: true, rule: 'Rider.tags in all of ["beta"]' },
  { key: 'production', on: true, rule: 'Rider.city == "BANGALORE"' }
]

const flagTypes = [
  { type: 'boolean', value: 'true' },
  { type: 'string', value: '"variant-b"' },
  { type: 'number', value: '25' },
  { type: 'json', value: '{ "limit": 3 }' }
]

const gradualSteps = [10, 25, 50, 100]

const weekdays = ['M', 'T', 'W', 'T', 'F', 'S', 'S']

const history = [
  { version: 15, change: 'Enabled in production', author: 'Asha Rao', when: '2m ago' },
  { version: 14, change: 'Changed rule', author: 'Ravi Kumar', when: '1h ago' },
  { version: 13, change: 'Created flag', author: 'Asha Rao', when: '3d ago' }
]

const members = [
  { name: 'Asha Rao', role: 'Owner', override: null },
  { name: 'Ravi Kumar', role: 'Editor', override: { label: 'Viewer in production', color: 'neutral' as const } },
  { name: 'Sam Lee', role: 'Editor', override: { label: 'Deny: delete flags', color: 'error' as const } }
]

const extras = [{
  icon: 'i-lucide-log-in',
  title: 'Google and GitHub sign-in',
  description: 'Teammates sign in with an account they already have.'
}, {
  icon: 'i-lucide-mail-plus',
  title: 'Email invitations',
  description: 'Invite people to a project with a role. Invitations expire on their own.'
}, {
  icon: 'i-lucide-activity',
  title: 'Stale flag detection',
  description: 'SDKs report when each flag was last evaluated, so dead flags stand out.'
}, {
  icon: 'i-lucide-wifi-off',
  title: 'Keeps working offline',
  description: 'A service that loses its connection keeps serving its last known flags.'
}]
</script>

<template>
  <UPageSection
    id="features"
    headline="Features"
    title="Everything around the flag, built in."
    description="Environments, rollouts, schedules, history and access control are part of Beacon's data model from the start, so every flag gets them."
  >
    <ul class="grid gap-4 lg:grid-cols-3">
      <LandingBentoCard
        icon="i-lucide-layers"
        title="Projects and environments"
        description="Group flags by project and give each environment its own state and rule. Flag and environment keys never change after creation, so code that references them keeps working."
        class="lg:col-span-2"
      >
        <div class="grid w-full gap-3 sm:grid-cols-3">
          <div
            v-for="environment in environments"
            :key="environment.key"
            class="rounded-lg border border-default bg-default p-3 shadow-sm"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="font-mono text-xs font-medium text-highlighted">{{ environment.key }}</span>
              <ToggleGlyph :on="environment.on" />
            </div>
            <p class="mt-1 font-mono text-[11px] text-dimmed">
              new-checkout
            </p>
            <p class="mt-2 truncate font-mono text-[11px]">
              <HighlightedCode
                :code="environment.rule"
                language="rule"
              />
            </p>
          </div>
        </div>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-braces"
        title="Four flag types"
        description="Serve more than on and off: a string variant, a numeric limit or a whole JSON config."
      >
        <dl class="w-full max-w-60 divide-y divide-default overflow-hidden rounded-lg border border-default bg-default font-mono text-xs shadow-sm">
          <div
            v-for="flagType in flagTypes"
            :key="flagType.type"
            class="flex items-center justify-between gap-4 px-3 py-2"
          >
            <dt class="text-muted">
              {{ flagType.type }}
            </dt>
            <dd>
              <HighlightedCode
                :code="flagType.value"
                language="json"
              />
            </dd>
          </div>
        </dl>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-chart-no-axes-column-increasing"
        title="Percentage and gradual rollouts"
        description="Release to a share of traffic, or ramp up step by step, on top of your targeting rule."
      >
        <div class="w-full max-w-64 space-y-5">
          <div>
            <div class="mb-2 flex justify-between font-mono text-[11px] text-muted">
              <span>percentage</span>
              <span class="text-highlighted">25%</span>
            </div>
            <div class="h-2 overflow-hidden rounded-full bg-accented">
              <div class="h-full w-1/4 rounded-full bg-primary" />
            </div>
          </div>

          <div>
            <div class="mb-2 font-mono text-[11px] text-muted">
              gradual
            </div>
            <div class="flex h-16 items-end gap-2">
              <div
                v-for="(step, index) in gradualSteps"
                :key="step"
                class="flex flex-1 flex-col items-center justify-end gap-1"
              >
                <div
                  class="w-full rounded-t-sm"
                  :class="index === gradualSteps.length - 1 ? 'bg-primary' : 'bg-primary/35'"
                  :style="{ height: `${step * 0.44}px` }"
                />
                <span class="font-mono text-[10px] text-dimmed">{{ step }}%</span>
              </div>
            </div>
          </div>
        </div>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-calendar-clock"
        title="Scheduled windows"
        description="Give a flag a start and an end time, and it switches on and off by itself."
      >
        <div class="w-full max-w-64">
          <div class="grid grid-cols-7 gap-1">
            <div
              v-for="(day, index) in weekdays"
              :key="index"
              class="flex flex-col items-center gap-1.5"
            >
              <span class="font-mono text-[10px] text-dimmed">{{ day }}</span>
              <span
                class="h-8 w-full"
                :class="[
                  index < 5 ? 'bg-primary/80' : 'bg-accented',
                  index === 0 && 'rounded-s-md',
                  index === 4 && 'rounded-e-md',
                  index >= 5 && 'rounded-md'
                ]"
              />
            </div>
          </div>
          <div class="mt-3 flex justify-between font-mono text-[11px]">
            <span class="text-muted">starts <span class="text-highlighted">Mon 09:00</span></span>
            <span class="text-muted">ends <span class="text-highlighted">Fri 18:00</span></span>
          </div>
        </div>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-history"
        title="Version history"
        description="Every change saves a snapshot of the flag, so you can see who changed what, and when."
      >
        <ol class="w-full max-w-64 space-y-2">
          <li
            v-for="entry in history"
            :key="entry.version"
            class="flex items-center gap-2.5 rounded-lg border border-default bg-default px-2.5 py-2 shadow-sm"
          >
            <span class="font-mono text-[11px] font-medium text-primary">v{{ entry.version }}</span>
            <span class="min-w-0 flex-1 truncate text-xs text-highlighted">{{ entry.change }}</span>
            <UAvatar
              :alt="entry.author"
              size="3xs"
            />
            <span class="font-mono text-[10px] text-dimmed">{{ entry.when }}</span>
          </li>
        </ol>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-users"
        title="Roles and permissions"
        description="Give each person a role on a project and, where needed, a different one per environment. Deny a single permission and it beats every grant."
        class="lg:col-span-2"
      >
        <div class="w-full max-w-xl overflow-hidden rounded-lg border border-default bg-default shadow-sm">
          <div class="grid grid-cols-[1fr_auto] gap-4 border-b border-default px-3 py-2 font-mono text-[11px] text-dimmed sm:grid-cols-[1fr_5rem_1fr]">
            <span>member</span>
            <span>project</span>
            <span class="hidden sm:block">override</span>
          </div>
          <ul class="divide-y divide-default">
            <li
              v-for="member in members"
              :key="member.name"
              class="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1.5 px-3 py-2.5 sm:grid-cols-[1fr_5rem_1fr]"
            >
              <span class="flex min-w-0 items-center gap-2">
                <UAvatar
                  :alt="member.name"
                  size="2xs"
                />
                <span class="truncate text-sm text-highlighted">{{ member.name }}</span>
              </span>
              <span class="text-xs text-muted">{{ member.role }}</span>
              <span class="col-span-2 sm:col-span-1">
                <UBadge
                  v-if="member.override"
                  :label="member.override.label"
                  :color="member.override.color"
                  variant="subtle"
                  size="sm"
                />
                <span
                  v-else
                  class="text-xs text-dimmed"
                >—</span>
              </span>
            </li>
          </ul>
        </div>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-key-round"
        title="Scoped API keys"
        description="Services authenticate with per-project keys that carry only the permissions they need. Keys are stored hashed and can expire."
      >
        <div class="w-full max-w-64 rounded-lg border border-default bg-default p-3 shadow-sm">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-medium text-highlighted">checkout-api</span>
            <UBadge
              label="active"
              color="success"
              variant="subtle"
              size="sm"
            />
          </div>
          <p class="mt-2 rounded-md bg-elevated px-2 py-1.5 font-mono text-xs text-muted">
            bcn_9f2c<span class="text-dimmed">••••••••••••</span>
          </p>
          <div class="mt-2.5 flex flex-wrap gap-1">
            <UBadge
              label="read flags"
              color="neutral"
              variant="outline"
              size="sm"
            />
            <UBadge
              label="expires in 90 days"
              color="neutral"
              variant="outline"
              size="sm"
            />
          </div>
        </div>
      </LandingBentoCard>
    </ul>

    <ul class="mt-4 grid gap-px overflow-hidden rounded-2xl border border-default bg-(--ui-border) sm:grid-cols-2 lg:grid-cols-4">
      <li
        v-for="extra in extras"
        :key="extra.title"
        class="bg-default p-6"
      >
        <UIcon
          :name="extra.icon"
          class="size-5 text-primary"
        />
        <h3 class="mt-3 text-sm font-semibold text-highlighted">
          {{ extra.title }}
        </h3>
        <p class="mt-1 text-sm/6 text-muted">
          {{ extra.description }}
        </p>
      </li>
    </ul>
  </UPageSection>
</template>
