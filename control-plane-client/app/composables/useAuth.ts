export function useAuth() {
  const requestFetch = useRequestFetch()

  function signIn(body: SignIn) {
    return requestFetch('/api/auth/sign-in', { method: 'POST', body })
  }

  function signUp(body: SignUp) {
    return requestFetch('/api/auth/sign-up', { method: 'POST', body })
  }

  function forgotPassword(body: ForgotPassword) {
    return requestFetch('/api/auth/forgot-password', { method: 'POST', body })
  }

  function resetPassword(body: ResetPassword) {
    return requestFetch('/api/auth/reset-password', { method: 'POST', body })
  }

  function verifyEmail(token: string) {
    return requestFetch('/api/auth/verify-email', { method: 'POST', body: { token } })
  }

  function changePassword(body: ChangePassword) {
    return requestFetch('/api/auth/change-password', { method: 'POST', body })
  }

  function signOutAll() {
    return requestFetch('/api/auth/sign-out-all', { method: 'POST' })
  }

  return { signIn, signUp, forgotPassword, resetPassword, verifyEmail, changePassword, signOutAll }
}
