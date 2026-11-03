import type { AvatarProps } from '@nuxt/ui'

export function isInitialsPicture(image: string) {
  return image.startsWith('https://api.dicebear.com/9.x/initials/')
}

export function tileAvatar(item: { name: string }): AvatarProps {
  return {
    alt: item.name,
    ui: {
      root: 'rounded-md bg-primary/10 ring ring-inset ring-primary/25',
      fallback: 'font-mono font-semibold uppercase text-primary'
    }
  }
}
