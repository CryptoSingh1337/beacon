import type { AvatarProps } from '@nuxt/ui'

export function tileAvatar(item: { name: string }): AvatarProps {
  return {
    alt: item.name,
    ui: {
      root: 'rounded-md bg-primary/10 ring ring-inset ring-primary/25',
      fallback: 'font-mono font-semibold uppercase text-primary'
    }
  }
}
