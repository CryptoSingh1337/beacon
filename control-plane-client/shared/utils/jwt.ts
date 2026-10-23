interface JwtPayload {
  token_type?: string
  exp?: number
}

export function jwtPayload(token: string): JwtPayload {
  return JSON.parse(atob((token.split('.')[1] ?? '').replace(/-/g, '+').replace(/_/g, '/')))
}

export function isTokenExpired(token: string) {
  const { exp = 0 } = jwtPayload(token)
  return exp * 1000 <= Date.now()
}

export function isWellFormedToken(token: string, tokenType: string) {
  try {
    return token.split('.').length === 3 && jwtPayload(token).token_type === tokenType && !isTokenExpired(token)
  } catch {
    return false
  }
}
