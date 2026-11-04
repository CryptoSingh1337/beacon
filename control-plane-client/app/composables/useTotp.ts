export function useTotp() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function totpQuery() {
    return {
      key: totpKey,
      query: () => requestFetch('/api/me/totp')
    }
  }

  function startTotpSetup(body: TotpSetupInput) {
    return requestFetch('/api/me/totp/setup', { method: 'POST', body, headers })
  }

  function enableTotp(body: TotpCode) {
    return requestFetch('/api/me/totp/enable', { method: 'POST', body, headers })
  }

  function disableTotp(body: TotpCode) {
    return requestFetch('/api/me/totp/disable', { method: 'POST', body, headers })
  }

  return { totpQuery, startTotpSetup, enableTotp, disableTotp }
}
