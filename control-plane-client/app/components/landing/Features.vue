<script setup lang="ts">
const environments = [
  { key: 'development', rule: 'Rider.age >= 18' },
  { key: 'staging', rule: 'Rider.tags in all of ["beta"]' },
  { key: 'production', rule: 'Rider.city == "BANGALORE"' }
]

const flagTypes = [
  { type: 'boolean', value: 'true' },
  { type: 'string', value: '"variant-b"' },
  { type: 'number', value: '25' },
  { type: 'json', value: '{ "limit": 3 }' }
]

const weekdays = ['M', 'T', 'W', 'T', 'F', 'S', 'S']

const members = [
  { name: 'Asha Rao', role: 'Owner', policy: null },
  { name: 'Ravi Kumar', role: 'Viewer', policy: { label: 'Allow: flag:* in staging', color: 'success' as const } },
  { name: 'Sam Lee', role: 'Editor', policy: { label: 'Deny: flag:update in production', color: 'error' as const } }
]

const organizations = [
  { name: 'Asha Rao', personal: true, projects: 1, role: 'Owner' },
  { name: 'Rider Platform', personal: false, projects: 4, role: 'Admin' },
  { name: 'Pricing Labs', personal: false, projects: 2, role: 'Member' }
]

const invitations = [
  { email: 'ravi@example.com', role: 'Editor', expires: 'in 7 days' },
  { email: 'sam@example.com', role: 'Viewer', expires: 'in 2 days' }
]
</script>

<template>
  <UPageSection
    id="features"
    headline="Features"
    title="What works today."
    description="Organize flags into projects and environments, give them a type and a schedule, and decide who can change what. Everything here runs in the app now."
  >
    <ul class="grid gap-px overflow-hidden border border-default bg-(--ui-border) lg:grid-cols-3">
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
              <LandingToggleGlyph on />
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
        icon="i-lucide-users"
        title="Roles and policies"
        description="Give each person one or more roles, built in or your own. Policies allow or deny actions on the whole project or a single environment, and a deny beats every allow."
        class="lg:col-span-2"
      >
        <div class="w-full max-w-xl overflow-hidden rounded-lg border border-default bg-default shadow-sm">
          <div class="grid grid-cols-[1fr_auto] gap-4 border-b border-default px-3 py-2 font-mono text-[11px] text-dimmed sm:grid-cols-[1fr_5rem_1fr]">
            <span>member</span>
            <span>role</span>
            <span class="hidden sm:block">policy</span>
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
                  v-if="member.policy"
                  :label="member.policy.label"
                  :color="member.policy.color"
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
        icon="i-lucide-building-2"
        title="Organizations"
        description="Every account starts with a personal organization. Create one for each team, invite people as an owner, admin or member, and switch between them from the header."
        class="lg:col-span-2"
      >
        <div class="w-full max-w-xl overflow-hidden rounded-lg border border-default bg-default shadow-sm">
          <div class="grid grid-cols-[1fr_auto] gap-4 border-b border-default px-3 py-2 font-mono text-[11px] text-dimmed sm:grid-cols-[1fr_6rem_5rem]">
            <span>organization</span>
            <span class="hidden sm:block">projects</span>
            <span>your role</span>
          </div>
          <ul class="divide-y divide-default">
            <li
              v-for="organization in organizations"
              :key="organization.name"
              class="grid grid-cols-[1fr_auto] items-center gap-4 px-3 py-2.5 sm:grid-cols-[1fr_6rem_5rem]"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <UAvatar
                  v-bind="tileAvatar(organization)"
                  size="xs"
                />
                <span class="truncate text-sm text-highlighted">{{ organization.name }}</span>
                <UBadge
                  v-if="organization.personal"
                  label="Personal"
                  variant="outline"
                  size="sm"
                />
              </span>
              <span class="hidden font-mono text-xs text-muted sm:block">{{ organization.projects }}</span>
              <span class="text-xs text-muted">{{ organization.role }}</span>
            </li>
          </ul>
        </div>
      </LandingBentoCard>

      <LandingBentoCard
        icon="i-lucide-mail-plus"
        title="Sign-in and invitations"
        description="Sign up with an email and password or with Google. Invite teammates to a project with a role; invitations expire on their own."
      >
        <div class="w-full max-w-64 overflow-hidden rounded-lg border border-default bg-default shadow-sm">
          <p class="border-b border-default bg-muted/40 px-3 py-2 font-mono text-[11px] text-muted">
            pending invitations
          </p>
          <ul class="divide-y divide-default">
            <li
              v-for="invitation in invitations"
              :key="invitation.email"
              class="px-3 py-2.5"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="truncate text-sm text-highlighted">{{ invitation.email }}</span>
                <UBadge
                  :label="invitation.role"
                  variant="outline"
                  size="sm"
                />
              </div>
              <p class="mt-1 font-mono text-[11px] text-muted">
                expires {{ invitation.expires }}
              </p>
            </li>
          </ul>
        </div>
      </LandingBentoCard>
    </ul>
  </UPageSection>
</template>
