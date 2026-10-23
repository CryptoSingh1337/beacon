// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: [
    '@nuxt/eslint',
    '@nuxt/ui',
    'nuxt-auth-utils',
    '@nuxt/image',
    '@nuxt/fonts',
    'nuxt-security',
    '@pinia/nuxt',
    '@pinia/colada-nuxt'
  ],

  ssr: true,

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
      maxAge: 60 * 60 * 48
    }
  },

  routeRules: {
    '/': { prerender: true }
  },

  compatibilityDate: 'latest',

  vite: {
    optimizeDeps: {
      include: ['zod']
    }
  },

  eslint: {
    config: {
      stylistic: {
        commaDangle: 'never',
        braceStyle: '1tbs'
      }
    }
  },

  icon: {
    serverBundle: {
      collections: ['lucide', 'simple-icons', 'thesvg-color']
    },
    clientBundle: {
      scan: true
    }
  },

  image: {
    domains: ['lh3.googleusercontent.com', 'api.dicebear.com']
  }
})
