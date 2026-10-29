interface Section {
  label: string
  icon: string
  to: string
  exact?: boolean
  kbds: string[]
}

export const appLinks = [
  { label: 'Account', icon: 'i-lucide-user', to: '/account', kbds: ['g', 'a'] }
]

export function organizationSections(organizationKey: string) {
  const base = `/organizations/${organizationKey}`
  return [
    { label: 'Projects', icon: 'i-lucide-folders', to: base, exact: true, kbds: ['g', 'p'] },
    { label: 'Members', icon: 'i-lucide-users', to: `${base}/members`, kbds: ['g', 'm'] },
    { label: 'Settings', icon: 'i-lucide-settings', to: `${base}/settings`, kbds: ['g', 's'] }
  ]
}

export function projectSectionGroups(projectKey: string) {
  const base = `/projects/${projectKey}`
  return [
    {
      label: 'Release',
      sections: [
        { label: 'Overview', icon: 'i-lucide-layout-dashboard', to: base, exact: true, kbds: ['g', 'o'] },
        { label: 'Flags', icon: 'i-lucide-flag', to: `${base}/flags`, kbds: ['g', 'f'] },
        { label: 'Environments', icon: 'i-lucide-layers', to: `${base}/environments`, kbds: ['g', 'e'] }
      ]
    },
    {
      label: 'Team',
      sections: [
        { label: 'Members', icon: 'i-lucide-users', to: `${base}/members`, kbds: ['g', 'm'] },
        { label: 'Access', icon: 'i-lucide-shield-check', to: `${base}/access`, kbds: ['g', 'r'] }
      ]
    },
    {
      label: 'Connect',
      sections: [
        { label: 'API keys', icon: 'i-lucide-key-round', to: `${base}/api-keys`, kbds: ['g', 'k'] }
      ]
    },
    {
      sections: [
        { label: 'Settings', icon: 'i-lucide-settings', to: `${base}/settings`, kbds: ['g', 's'] }
      ]
    }
  ]
}

export function projectSections(projectKey: string): Section[] {
  return projectSectionGroups(projectKey).flatMap(group => group.sections)
}
