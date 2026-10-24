export const expiryItems = [
  { label: '30 days', value: 30 },
  { label: '90 days', value: 90 },
  { label: '1 year', value: 365 },
  { label: 'No expiry', value: 0 }
]

export function expiresIn(days: number) {
  if (!days) {
    return undefined
  }
  return new Date(Date.now() + days * 24 * 60 * 60 * 1000).toISOString()
}

export function isExpired(expiresAt: string) {
  return new Date(expiresAt).getTime() < Date.now()
}
