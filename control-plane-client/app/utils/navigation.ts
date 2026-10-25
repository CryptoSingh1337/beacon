export const appLinks = [
  { label: 'All projects', icon: 'i-lucide-folders', to: '/dashboard', exact: true, kbds: ['g', 'p'] },
  { label: 'Account', icon: 'i-lucide-user', to: '/account', kbds: ['g', 'a'] }
]

export function projectSections(projectKey: string) {
  const base = `/projects/${projectKey}`
  return [
    { label: 'Overview', icon: 'i-lucide-layout-dashboard', to: base, exact: true, kbds: ['g', 'o'] },
    { label: 'Flags', icon: 'i-lucide-flag', to: `${base}/flags`, kbds: ['g', 'f'] },
    { label: 'Environments', icon: 'i-lucide-layers', to: `${base}/environments`, kbds: ['g', 'e'] },
    { label: 'Members', icon: 'i-lucide-users', to: `${base}/members`, kbds: ['g', 'm'] },
    { label: 'Access', icon: 'i-lucide-shield-check', to: `${base}/access`, kbds: ['g', 'r'] },
    { label: 'API keys', icon: 'i-lucide-key-round', to: `${base}/api-keys`, kbds: ['g', 'k'] },
    { label: 'Settings', icon: 'i-lucide-settings', to: `${base}/settings`, kbds: ['g', 's'] }
  ]
}
