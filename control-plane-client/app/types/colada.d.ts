import type { NuxtError } from '#app'

declare module '@pinia/colada' {
  interface TypesConfig {
    defaultError: NuxtError<{ message?: string }>
  }
}

export {}
