declare module '#auth-utils' {
  interface User {
    id: number
    name: string
    email: string
    image?: string
  }

  interface SecureSessionData {
    accessToken: string
    refreshToken: string
  }
}

export {}
