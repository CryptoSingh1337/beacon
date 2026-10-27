export function useOrganizations() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function organizationsQuery() {
    return { key: organizationsKey, query: () => fetchAllPages(query => requestFetch('/api/organizations', { query })) }
  }

  function createOrganization(body: OrganizationInput) {
    return requestFetch('/api/organizations', { method: 'POST', body, headers })
  }

  function updateOrganization(organizationKey: string, body: OrganizationInput) {
    return requestFetch(`/api/organizations/${organizationKey}`, { method: 'PUT', body, headers })
  }

  function deleteOrganization(organizationKey: string) {
    return requestFetch(`/api/organizations/${organizationKey}`, { method: 'DELETE', headers })
  }

  return { organizationsQuery, createOrganization, updateOrganization, deleteOrganization }
}

export function useLastOrganizationKey() {
  return useCookie<string | null>('last-organization', { maxAge: 60 * 60 * 24 * 365, sameSite: 'lax' })
}
