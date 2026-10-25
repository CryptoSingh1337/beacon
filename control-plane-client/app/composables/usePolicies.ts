export function usePolicies() {
  const requestFetch = useRequestFetch()

  function policiesQuery(projectKey: string) {
    return { key: policiesKey(projectKey), query: () => requestFetch(`/api/projects/${projectKey}/policies`) }
  }

  function createPolicy(projectKey: string, body: PolicyInput) {
    return requestFetch(`/api/projects/${projectKey}/policies`, { method: 'POST', body })
  }

  function updatePolicy(projectKey: string, policyId: number, body: PolicyUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/policies/${policyId}`, { method: 'PUT', body })
  }

  function deletePolicy(projectKey: string, policyId: number) {
    return requestFetch(`/api/projects/${projectKey}/policies/${policyId}`, { method: 'DELETE' })
  }

  return { policiesQuery, createPolicy, updatePolicy, deletePolicy }
}
