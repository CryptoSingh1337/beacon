declare module '#auth-utils' {
  interface User {
    id: number
    name: string
    email: string
    image: string
    email_verified_at: string | null
    created_at: string
  }

  interface SecureSessionData {
    accessToken: string
    refreshToken: string
  }
}

export {}
