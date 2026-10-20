<script setup>
useHead({
  meta: [
    { name: 'viewport', content: 'width=device-width, initial-scale=1' }
  ],
  link: [
    { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' }
  ],
  htmlAttrs: {
    lang: 'en'
  }
})

const title = 'Beacon'
const description = 'Beacon is a feature flag platform written in Go. Write targeting rules in plain expressions and push every change to your services over Server-Sent Events, with no redeploy.'

useSeoMeta({
  titleTemplate: titleChunk => titleChunk ? `${titleChunk} | ${title}` : title,
  title,
  description,
  ogTitle: title,
  ogDescription: description,
  twitterCard: 'summary'
})
</script>

<template>
  <UApp :toaster="{ expand: false }">
    <NuxtLoadingIndicator />
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </UApp>
</template>
