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
    '@pinia/colada-nuxt',
    '@nuxtjs/turnstile'
  ],

  $production: {
    runtimeConfig: {
      turnstile: {
        secretKey: ''
      },
      public: {
        turnstile: {
          siteKey: ''
        }
      }
    }
  },

  devtools: {
    enabled: true
  },

  css: ['~/assets/css/main.css'],

  runtimeConfig: {
    beacon: {
      apiUrl: 'http://localhost:9090',
      apiVersion: '1.0',
      proxySecret: ''
    },
    session: {
      password: '',
      maxAge: 60 * 60 * 48
    }
  },

  routeRules: {
    '/api/**': { headers: { 'cache-control': 'no-store' }, security: { xssValidator: false } },
    '/api/_auth/session': { csurf: false }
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
  },

  security: {
    csrf: {
      methodsToProtect: ['POST', 'PUT', 'PATCH', 'DELETE']
    },
    headers: {
      contentSecurityPolicy: {
        'img-src': ['\'self\'', 'data:', 'https:'],
        'script-src-attr': ['\'unsafe-hashes\'', '\'sha256-bwK6T5wZVTANitXbrTsel7kl/PyCjCd/Dq5Qoz3imjM=\'']
      }
    }
  }
})
