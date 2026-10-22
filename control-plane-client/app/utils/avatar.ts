import type { AvatarProps } from '@nuxt/ui'

export function projectAvatar(project: Project): AvatarProps {
  return {
    alt: project.name,
    ui: {
      root: 'rounded-none bg-primary/10 ring ring-inset ring-primary/25',
      fallback: 'font-mono font-semibold uppercase text-primary'
    }
  }
}
