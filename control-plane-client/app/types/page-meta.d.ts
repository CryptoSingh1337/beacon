import type { EntryKey } from '@pinia/colada'

declare module '#app' {
  interface PageMeta {
    refreshKey?: EntryKey
  }
}

export {}
