export function useFlags() {
  const requestFetch = useRequestFetch()

  function flagsQuery(projectKey: string, environmentId: number) {
    return { key: flagsKey(projectKey, environmentId), query: () => requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags`) }
  }

  function createFlag(projectKey: string, environmentId: number, body: FlagInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags`, { method: 'POST', body })
  }

  function updateFlag(projectKey: string, environmentId: number, flagId: number, body: FlagUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'PUT', body })
  }

  function toggleFlag(projectKey: string, environmentId: number, flagId: number, body: FlagToggleInput) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'PATCH', body })
  }

  function deleteFlag(projectKey: string, environmentId: number, flagId: number) {
    return requestFetch(`/api/projects/${projectKey}/environments/${environmentId}/flags/${flagId}`, { method: 'DELETE' })
  }

  return { flagsQuery, createFlag, updateFlag, toggleFlag, deleteFlag }
}
