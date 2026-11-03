<script setup>
useHead({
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

const route = useRoute()
const signedInProps = {
  button: { size: 'sm' },
  input: { size: 'sm' },
  inputMenu: { size: 'sm' },
  inputTags: { size: 'sm' },
  inputDate: { size: 'sm' },
  select: { size: 'sm' },
  selectMenu: { size: 'sm' },
  textarea: { size: 'sm' }
}
const themeProps = computed(() => route.meta.layout === 'dashboard' ? signedInProps : {})
</script>

<template>
  <UTheme :props="themeProps">
    <UApp :toaster="{ expand: false }">
      <NuxtLoadingIndicator
        color="var(--ui-primary)"
        :height="2"
      />
      <NuxtLayout>
        <NuxtPage />
      </NuxtLayout>
    </UApp>
  </UTheme>
</template>
