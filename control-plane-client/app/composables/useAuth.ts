export function useAuth() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function signIn(body: SignIn, turnstileToken: string) {
    return requestFetch('/api/auth/sign-in', { method: 'POST', body, headers: { ...headers, 'turnstile-token': turnstileToken } })
  }

  function signInWithCode(body: TotpCode) {
    return requestFetch('/api/auth/two-factor', { method: 'POST', body, headers })
  }

  function signUp(body: SignUp, turnstileToken: string) {
    return requestFetch('/api/auth/sign-up', { method: 'POST', body, headers: { ...headers, 'turnstile-token': turnstileToken } })
  }

  function forgotPassword(body: ForgotPassword, turnstileToken: string) {
    return requestFetch('/api/auth/forgot-password', { method: 'POST', body, headers: { ...headers, 'turnstile-token': turnstileToken } })
  }

  function resetPassword(body: ResetPassword) {
    return requestFetch('/api/auth/reset-password', { method: 'POST', body, headers })
  }

  function verifyEmail(token: string) {
    return requestFetch('/api/auth/verify-email', { method: 'POST', body: { token }, headers })
  }

  function changePassword(body: ChangePassword) {
    return requestFetch('/api/auth/change-password', { method: 'POST', body, headers })
  }

  function addPassword() {
    return requestFetch('/api/auth/add-password', { method: 'POST', headers })
  }

  function signOutAll() {
    return requestFetch('/api/auth/sign-out-all', { method: 'POST', headers })
  }

  function updateProfile(body: Profile) {
    return requestFetch('/api/me', { method: 'PUT', body, headers })
  }

  function accountDeletionQuery() {
    return {
      key: accountDeletionKey,
      query: () => requestFetch('/api/me/deletion')
    }
  }

  function deleteAccount(body: AccountDeletionInput) {
    return requestFetch('/api/me', { method: 'DELETE', body, headers })
  }

  return { signIn, signInWithCode, signUp, forgotPassword, resetPassword, verifyEmail, changePassword, addPassword, signOutAll, updateProfile, accountDeletionQuery, deleteAccount }
}
