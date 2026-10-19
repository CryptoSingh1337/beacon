import type { H3Event } from 'h3'

interface BeaconTokens {
  access_token: string
  refresh_token: string
}

interface BeaconUser {
  id: number
  name: string
  email: string
  image: string
}

interface BeaconError {
  error?: { message: string }
  message?: string
}

interface BeaconFetchOptions {
  method?: 'GET' | 'POST'
  body?: Record<string, unknown>
  accessToken?: string
}

export async function beaconFetch<T>(path: string, { method = 'POST', body, accessToken }: BeaconFetchOptions = {}) {
  const { beacon } = useRuntimeConfig()

  try {
    const response = await $fetch<{ data: T }>(path, {
      baseURL: beacon.apiUrl,
      method,
      body,
      headers: {
        'X-API-Version': beacon.apiVersion,
        ...(accessToken && { Authorization: `Bearer ${accessToken}` })
      }
    })
    return response.data
  } catch (error) {
    const { statusCode, data } = error as { statusCode?: number, data?: BeaconError }
    if (!statusCode) {
      throw createError({ statusCode: 502, message: 'Beacon server is unreachable' })
    }
    throw createError({ statusCode, message: data?.error?.message ?? data?.message })
  }
}

export async function startBeaconSession(event: H3Event, signInPath: string, body: Record<string, unknown>) {
  const tokens = await beaconFetch<BeaconTokens>(signInPath, { body })
  const user = await beaconFetch<BeaconUser>('/me', { method: 'GET', accessToken: tokens.access_token })

  await replaceUserSession(event, {
    user: {
      id: user.id,
      name: user.name,
      email: user.email,
      image: user.image || undefined
    },
    secure: {
      accessToken: tokens.access_token,
      refreshToken: tokens.refresh_token
    }
  })
}
