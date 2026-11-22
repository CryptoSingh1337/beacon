<script setup lang="ts">
const events = [
  { person: 'Meera Iyer', title: 'Meera Iyer requested a change', detail: 'enabled: false → true · +1 rule', time: 'Nov 3 16:20', step: 'done', approved: false },
  { person: 'Asha Rao', title: 'Asha Rao approved it', detail: 'applied as version 15', time: 'Nov 3 17:05', step: 'done', approved: true },
  { person: null, title: 'Rollout at 10%', detail: 'step 1 of 3', time: 'Nov 4 09:00', step: 'done', approved: false },
  { person: null, title: 'Rollout at 50%', detail: 'step 2 of 3', time: 'Nov 6 09:00', step: 'now', approved: false },
  { person: null, title: 'Rollout at 100%', detail: 'step 3 of 3', time: 'Nov 8 09:00', step: 'next', approved: false }
]

const gridlines = [
  { label: '100%', y: 16 },
  { label: '50%', y: 82 },
  { label: '10%', y: 135 }
]

const days = [
  { label: 'Nov 3', x: 36, anchor: 'start' },
  { label: 'Nov 5', x: 128, anchor: 'middle' },
  { label: 'Nov 7', x: 220, anchor: 'middle' },
  { label: 'Nov 9', x: 312, anchor: 'end' }
]

const capabilities = [{
  icon: 'i-lucide-git-pull-request',
  title: 'Change requests',
  description: 'Protect an environment, and every flag change in it waits for someone allowed to approve it.'
}, {
  icon: 'i-lucide-trending-up',
  title: 'Gradual rollouts',
  description: 'Serve a share of subjects, split by an identifier such as Rider.id, and widen it step by step from a project\'s strategy.'
}, {
  icon: 'i-lucide-history',
  title: 'Version history',
  description: 'Every save is a version. See what each one changed and restore an earlier one.'
}, {
  icon: 'i-lucide-scroll-text',
  title: 'Audit trail',
  description: 'Who changed what and when, in every project and organization, kept for good.'
}]
</script>

<template>
  <UPageSection
    id="releases"
    headline="Releases"
    title="Roll out with a safety net."
    description="Protected environments need an approval, rollouts widen on a schedule, and every version of a flag can be restored."
  >
    <div>
      <div
        aria-hidden="true"
        class="overflow-hidden rounded-2xl border border-default bg-default shadow-xl shadow-neutral-900/5 dark:shadow-black/40"
      >
        <div class="flex items-center justify-between gap-3 border-b border-default bg-muted/60 px-4 py-2.5 sm:px-5">
          <div class="flex min-w-0 items-center gap-2.5">
            <span class="truncate font-mono text-sm font-medium text-highlighted">new-checkout</span>
            <UBadge
              label="production"
              icon="i-lucide-lock"
              color="neutral"
              variant="outline"
              size="sm"
              class="font-mono"
            />
          </div>
          <span class="flex shrink-0 items-center gap-3">
            <span class="font-mono text-xs text-muted">v15</span>
            <LandingToggleGlyph on />
          </span>
        </div>

        <div class="grid lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <div class="flex flex-col">
            <ol class="flex-1 px-4 py-5 sm:px-5">
              <li
                v-for="(event, index) in events"
                :key="event.title"
                class="relative flex gap-3 pb-5 last:pb-0"
              >
                <span
                  v-if="index < events.length - 1"
                  class="absolute top-7 bottom-1 left-3 w-px -translate-x-1/2 bg-(--ui-border)"
                />

                <span class="relative flex size-6 shrink-0 items-center justify-center">
                  <UAvatar
                    v-if="event.person"
                    :alt="event.person"
                    size="2xs"
                  />
                  <span
                    v-else
                    class="size-2.5 rounded-full"
                    :class="{
                      'bg-primary': event.step === 'done',
                      'bg-primary ring-4 ring-primary/20': event.step === 'now',
                      'border-2 border-accented bg-default': event.step === 'next'
                    }"
                  />
                </span>

                <div class="flex min-w-0 flex-1 flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5">
                  <div class="min-w-0">
                    <p
                      class="flex items-center gap-2 text-sm"
                      :class="event.step === 'next' ? 'text-muted' : 'text-highlighted'"
                    >
                      <span class="truncate">{{ event.title }}</span>
                      <UBadge
                        v-if="event.approved"
                        label="Approved"
                        color="success"
                        variant="subtle"
                        size="sm"
                        class="shrink-0 before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
                      />
                      <span
                        v-if="event.step === 'now'"
                        class="shrink-0 font-mono text-[11px] font-medium text-primary"
                      >Now</span>
                    </p>
                    <p class="mt-0.5 truncate font-mono text-[11px] text-muted">
                      {{ event.detail }}
                    </p>
                  </div>
                  <span class="shrink-0 font-mono text-[11px] text-dimmed">{{ event.time }}</span>
                </div>
              </li>
            </ol>

            <div class="flex items-center justify-between gap-3 border-t border-default bg-muted/40 px-4 py-3 sm:px-5">
              <span class="flex min-w-0 items-center gap-2 text-sm text-muted">
                <UIcon
                  name="i-lucide-history"
                  class="size-4 shrink-0"
                />
                <span class="truncate">
                  <span class="font-mono text-xs text-highlighted">v14</span> · Nov 2 · Meera Iyer
                </span>
              </span>
              <span class="inline-flex shrink-0 items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium text-default ring ring-accented ring-inset">
                <UIcon
                  name="i-lucide-rotate-ccw"
                  class="size-3.5"
                />
                Restore
              </span>
            </div>
          </div>

          <div class="flex flex-col border-t border-default px-4 py-5 sm:px-5 lg:border-t-0 lg:border-s">
            <p class="text-sm font-medium text-highlighted">
              Share of riders served
            </p>
            <p class="mt-0.5 font-mono text-[11px] text-muted">
              gradual · split by Rider.id
            </p>

            <svg
              class="mt-5 h-auto w-full max-w-md lg:my-auto"
              viewBox="0 0 320 176"
              fill="none"
            >
              <g
                v-for="gridline in gridlines"
                :key="gridline.label"
              >
                <line
                  x1="36"
                  :y1="gridline.y"
                  x2="312"
                  :y2="gridline.y"
                  class="stroke-(--ui-border)"
                  stroke-dasharray="2 3"
                />
                <text
                  x="28"
                  :y="gridline.y"
                  text-anchor="end"
                  dominant-baseline="middle"
                  class="fill-(--ui-text-dimmed) font-mono text-[9px]"
                >{{ gridline.label }}</text>
              </g>

              <line
                x1="36"
                y1="148"
                x2="312"
                y2="148"
                class="stroke-(--ui-border-accented)"
              />

              <path
                d="M36 148 H99 V135 H191 V82 H231 V148 Z"
                class="fill-primary/10"
              />
              <path
                d="M36 148 H99 V135 H191 V82 H231"
                class="stroke-primary"
                stroke-width="2"
                stroke-linejoin="round"
              />
              <path
                d="M231 82 H283 V16 H312"
                class="stroke-(--ui-border-accented)"
                stroke-width="2"
                stroke-dasharray="4 4"
                stroke-linejoin="round"
              />

              <line
                x1="231"
                y1="4"
                x2="231"
                y2="148"
                class="stroke-primary/60"
              />
              <text
                x="235"
                y="8"
                dominant-baseline="middle"
                class="fill-primary font-mono text-[9px] font-medium"
              >now</text>

              <circle
                cx="99"
                cy="135"
                r="3"
                class="fill-primary"
              />
              <circle
                cx="191"
                cy="82"
                r="3"
                class="fill-primary"
              />
              <circle
                cx="283"
                cy="16"
                r="3"
                stroke-width="1.5"
                class="fill-(--ui-bg) stroke-(--ui-border-accented)"
              />

              <text
                v-for="day in days"
                :key="day.label"
                :x="day.x"
                y="168"
                :text-anchor="day.anchor"
                class="fill-(--ui-text-dimmed) font-mono text-[9px]"
              >{{ day.label }}</text>
            </svg>
          </div>
        </div>
      </div>

      <ul class="mt-10 grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
        <li
          v-for="capability in capabilities"
          :key="capability.title"
        >
          <h3 class="flex items-center gap-2 font-semibold text-highlighted">
            <UIcon
              :name="capability.icon"
              class="size-4.5 shrink-0 text-primary"
            />
            {{ capability.title }}
          </h3>
          <p class="mt-2 text-sm/6 text-pretty text-muted">
            {{ capability.description }}
          </p>
        </li>
      </ul>

      <p class="mt-10 border-t border-default pt-6 text-sm text-muted">
        Also: segments that flags share, promotion between environments, and flag tests against sample data.
      </p>
    </div>
  </UPageSection>
</template>
