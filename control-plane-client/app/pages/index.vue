<script setup lang="ts">
useSeoMeta({ title: '' })
definePageMeta({
  auth: false
})
</script>

<template>
  <div class="relative isolate bg-elevated dark:bg-default">
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 -z-10 bg-[linear-gradient(to_right,var(--ui-border)_1px,transparent_1px),linear-gradient(to_bottom,var(--ui-border)_1px,transparent_1px)] mask-[linear-gradient(to_right,black,transparent_20%,transparent_80%,black)] bg-size-[4rem_4rem] opacity-70"
    />

    <LandingHero />
    <LandingStats />
    <LandingHowItWorks />
    <LandingRuleLanguage />
    <LandingFeatures />
    <LandingReleases />
    <LandingQuickstart />
    <LandingCta />
  </div>
</template>
