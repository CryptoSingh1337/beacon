export interface Section {
  label: string
  icon: string
  to?: string
  exact?: boolean
  onSelect?: () => void
  kbds: string[]
}

export function organizationSections(organizationKey: string, openSettings: () => void): Section[] {
  const base = `/organizations/${organizationKey}`
  return [
    { label: 'Projects', icon: 'i-lucide-folders', to: base, exact: true, kbds: ['g', 'p'] },
    { label: 'Members & invitations', icon: 'i-lucide-users', to: `${base}/members`, kbds: ['g', 'm'] },
    { label: 'Audit log', icon: 'i-lucide-scroll-text', to: `${base}/audit-log`, kbds: ['g', 'u'] },
    { label: 'Settings', icon: 'i-lucide-settings', onSelect: openSettings, kbds: ['g', 's'] }
  ]
}

export function projectSectionGroups(projectKey: string, openSettings: () => void): { label?: string, sections: Section[] }[] {
  const base = `/projects/${projectKey}`
  return [
    {
      label: 'Release',
      sections: [
        { label: 'Overview', icon: 'i-lucide-activity', to: base, exact: true, kbds: ['g', 'o'] },
        { label: 'Flags', icon: 'i-lucide-flag', to: `${base}/flags`, kbds: ['g', 'f'] },
        { label: 'Change requests', icon: 'i-lucide-git-pull-request-arrow', to: `${base}/change-requests`, kbds: ['g', 'c'] },
        { label: 'Environments', icon: 'i-lucide-layers', to: `${base}/environments`, kbds: ['g', 'e'] },
        { label: 'Attributes', icon: 'i-lucide-braces', to: `${base}/attributes`, kbds: ['g', 't'] },
        { label: 'Segments', icon: 'i-lucide-target', to: `${base}/segments`, kbds: ['g', 'n'] },
        { label: 'Rollout strategies', icon: 'i-lucide-trending-up', to: `${base}/rollout-strategies`, kbds: ['g', 'l'] }
      ]
    },
    {
      label: 'Team',
      sections: [
        { label: 'Members & invitations', icon: 'i-lucide-users', to: `${base}/members`, kbds: ['g', 'm'] },
        { label: 'Access', icon: 'i-lucide-shield-check', to: `${base}/access`, kbds: ['g', 'r'] },
        { label: 'Audit log', icon: 'i-lucide-scroll-text', to: `${base}/audit-log`, kbds: ['g', 'u'] }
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
        { label: 'Settings', icon: 'i-lucide-settings', onSelect: openSettings, kbds: ['g', 's'] }
      ]
    }
  ]
}

export function projectSections(projectKey: string, openSettings: () => void): Section[] {
  return projectSectionGroups(projectKey, openSettings).flatMap(group => group.sections)
}
