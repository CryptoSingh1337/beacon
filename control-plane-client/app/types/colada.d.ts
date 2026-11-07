import type { NuxtError } from '#app'

export type ApiError = NuxtError<{ message?: string }>

declare module '@pinia/colada' {
  interface TypesConfig {
    defaultError: ApiError
  }
}
