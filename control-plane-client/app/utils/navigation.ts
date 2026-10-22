export function projectSections(projectId: number) {
  const base = `/projects/${projectId}`
  return [
    { label: 'Overview', icon: 'i-lucide-layout-dashboard', to: base, exact: true, kbds: ['g', 'o'] },
    { label: 'Environments', icon: 'i-lucide-layers', to: `${base}/environments`, kbds: ['g', 'e'] },
    { label: 'Members', icon: 'i-lucide-users', to: `${base}/members`, kbds: ['g', 'm'] },
    { label: 'Settings', icon: 'i-lucide-settings', to: `${base}/settings`, kbds: ['g', 's'] }
  ]
}
