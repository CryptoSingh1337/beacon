interface JwtPayload {
  token_type?: string
  exp?: number
}

export function jwtPayload(token: string): JwtPayload {
  return JSON.parse(atob((token.split('.')[1] ?? '').replace(/-/g, '+').replace(/_/g, '/')))
}

export function isWellFormedToken(token: string, tokenType: string) {
  try {
    const { token_type: type, exp = 0 } = jwtPayload(token)
    return token.split('.').length === 3 && type === tokenType && exp * 1000 > Date.now()
  } catch {
    return false
  }
}
