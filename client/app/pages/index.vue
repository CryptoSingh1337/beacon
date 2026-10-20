<script setup lang="ts">
useSeoMeta({ title: '' })
definePageMeta({
  auth: false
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
