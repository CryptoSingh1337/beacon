<script setup lang="ts">
useSeoMeta({ title: '' })

definePageMeta({
  layout: 'landing'
})
</script>

<template>
  <div>
    <LandingHero />
    <LandingStats />
    <LandingHowItWorks />
    <LandingRuleLanguage />
    <LandingFeatures />
    <LandingRoadmap />
    <LandingCta />
  </div>
</template>
