export function useRolloutStrategies() {
  const requestFetch = useRequestFetch()
  const { csrf, headerName } = useCsrf()
  const headers = { [headerName]: csrf }

  function rolloutStrategiesQuery(projectKey: string) {
    return {
      key: rolloutStrategiesKey(projectKey),
      query: () => fetchAllPages(query => requestFetch(`/api/projects/${projectKey}/rollout-strategies`, { query }))
    }
  }

  function createRolloutStrategy(projectKey: string, body: RolloutStrategyInput) {
    return requestFetch(`/api/projects/${projectKey}/rollout-strategies`, { method: 'POST', body, headers })
  }

  function updateRolloutStrategy(projectKey: string, strategyId: number, body: RolloutStrategyUpdateInput) {
    return requestFetch(`/api/projects/${projectKey}/rollout-strategies/${strategyId}`, { method: 'PUT', body, headers })
  }

  function deleteRolloutStrategy(projectKey: string, strategyId: number) {
    return requestFetch(`/api/projects/${projectKey}/rollout-strategies/${strategyId}`, { method: 'DELETE', headers })
  }

  return { rolloutStrategiesQuery, createRolloutStrategy, updateRolloutStrategy, deleteRolloutStrategy }
}
