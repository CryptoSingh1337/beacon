export function useActions() {
  const requestFetch = useRequestFetch()

  function actionsQuery() {
    return { key: actionsKey, query: () => requestFetch('/api/actions') }
  }

  return { actionsQuery }
}
