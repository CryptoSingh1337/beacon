import type { ButtonProps } from '@nuxt/ui'

export const authProviders: ButtonProps[] = [{
  label: 'Google',
  icon: 'thesvg-color:google',
  to: '/auth/google',
  external: true,
  color: 'neutral',
  variant: 'subtle',
  size: 'lg'
}]
