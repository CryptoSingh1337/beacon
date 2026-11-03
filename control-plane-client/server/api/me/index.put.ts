import type { User } from '#auth-utils'

export default defineEventHandler(async (event) => {
  const body = await readValidatedBody(event, profileSchema.parse)
  return beaconSessionFetch<User>(event, '/me', { method: 'PUT', body })
})
