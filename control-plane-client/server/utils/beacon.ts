import type { H3Error, H3Event, SessionConfig } from 'h3'
import { deriveSecret } from 'nuxt/server'
import type { User } from '#auth-utils'

interface BeaconTokens {
  access_token: string
  refresh_token: string
}

interface BeaconChallenge {
  mfa_token: string
}

const pendingSignInSeconds = 5 * 60

interface BeaconError {
  error?: { message: string }
  message?: string
}

interface BeaconFetchOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: Record<string, unknown>
  query?: Record<string, unknown>
  accessToken?: string
}

export async function beaconFetch<T>(event: H3Event, path: string, { method = 'POST', body, query, accessToken }: BeaconFetchOptions = {}) {
  const { beacon } = useRuntimeConfig()
  const clientIp = getRequestIP(event, { xForwardedFor: true })

  try {
    const response = await $fetch<{ data: T }>(path, {
      baseURL: beacon.apiUrl,
      method,
      body,
      query,
      headers: {
        'X-API-Version': beacon.apiVersion,
        'X-Forwarded-For': [getRequestHeader(event, 'x-forwarded-for'), getRequestIP(event)].filter(Boolean).join(', '),
        ...(beacon.proxySecret && clientIp && { 'X-Beacon-Proxy-Secret': beacon.proxySecret, 'X-Beacon-Client-Ip': clientIp }),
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

function toSessionUser(user: User): User {
  return {
    id: user.id,
    name: user.name,
    email: user.email,
    image: user.image,
    email_verified_at: user.email_verified_at,
    has_password: user.has_password,
    created_at: user.created_at
  }
}

function toSecureSession(tokens: BeaconTokens) {
  return {
    accessToken: tokens.access_token,
    refreshToken: tokens.refresh_token
  }
}

async function pendingSignIn(event: H3Event) {
  const { session } = useRuntimeConfig(event)
  const password = await deriveSecret('beacon-pending-sign-in')
  return useSession<{ mfaToken?: string }>(event, { ...session as SessionConfig, name: `${session.name}-mfa`, maxAge: pendingSignInSeconds, password })
}

export async function startBeaconSession(event: H3Event, signInPath: string, body: Record<string, unknown>) {
  const result = await beaconFetch<BeaconTokens | BeaconChallenge>(event, signInPath, { body })
  if ('mfa_token' in result) {
    const pending = await pendingSignIn(event)
    await pending.update({ mfaToken: result.mfa_token })
    return true
  }
  await replaceUserSession(event, { secure: toSecureSession(result) })
  return false
}

export async function finishBeaconSignIn(event: H3Event, code: string) {
  const pending = await pendingSignIn(event)
  if (!pending.data.mfaToken) {
    throw createError({ statusCode: 401, message: 'Log in again to continue' })
  }

  try {
    const tokens = await beaconFetch<BeaconTokens>(event, '/sign-in/mfa', { body: { mfa_token: pending.data.mfaToken, code } })
    await pending.clear()
    await replaceUserSession(event, { secure: toSecureSession(tokens) })
  } catch (error) {
    if ((error as H3Error).statusCode === 401) {
      await pending.clear()
    }
    throw error
  }
}

export async function refreshBeaconSession(event: H3Event, refreshToken: string) {
  try {
    const tokens = await beaconFetch<BeaconTokens>(event, '/refresh-token', { body: { refresh_token: refreshToken } })
    await setUserSession(event, { secure: toSecureSession(tokens) })
    return tokens.access_token
  } catch (error) {
    if ((error as H3Error).statusCode >= 500) {
      throw error
    }
    await clearUserSession(event)
    throw createError({ statusCode: 401, message: 'Your session has expired. Please log in again.' })
  }
}

export async function beaconSessionFetch<T>(event: H3Event, path: string, options: Omit<BeaconFetchOptions, 'accessToken'> = {}) {
  const { secure } = await getUserSession(event)
  if (!secure) {
    throw createError({ statusCode: 401, message: 'Log in to continue' })
  }

  try {
    return await beaconFetch<T>(event, path, { ...options, accessToken: secure.accessToken })
  } catch (error) {
    if ((error as H3Error).statusCode !== 401) {
      throw error
    }
  }

  const accessToken = await refreshBeaconSession(event, secure.refreshToken)
  return beaconFetch<T>(event, path, { ...options, accessToken })
}

export async function changeBeaconPassword(event: H3Event, body: ChangePassword) {
  const tokens = await beaconSessionFetch<BeaconTokens>(event, '/change-password', { body })
  await setUserSession(event, { secure: toSecureSession(tokens) })
}

export async function fetchSessionUser(event: H3Event) {
  return toSessionUser(await beaconSessionFetch<User>(event, '/me', { method: 'GET' }))
}
