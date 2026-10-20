// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: [
    '@nuxt/eslint',
    '@nuxt/ui',
    'nuxt-auth-utils',
    '@nuxt/image',
    '@nuxt/fonts',
    'nuxt-security'
  ],

  devtools: {
    enabled: true
  },

  css: ['~/assets/css/main.css'],

  runtimeConfig: {
    beacon: {
      apiUrl: 'http://localhost:8080',
      apiVersion: '1.0'
    },
    session: {
      maxAge: 60 * 60 * 3
    }
  },

  image: {
    domains: ['lh3.googleusercontent.com', 'api.dicebear.com']
  },

  routeRules: {
    '/': { prerender: true }
  },

  icon: {
    serverBundle: {
      collections: ['lucide', 'thesvg-color']
    }
  },

  compatibilityDate: '2026-06-30',

  eslint: {
    config: {
      stylistic: {
        commaDangle: 'never',
        braceStyle: '1tbs'
      }
    }
  }
})
