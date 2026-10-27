export async function fetchAllPages<T>(fetchPage: (query: { cursor: number, limit: number }) => Promise<Page<T>>) {
  const items: T[] = []
  let cursor: number | null = 0
  while (cursor !== null) {
    const page: Page<T> = await fetchPage({ cursor, limit: 100 })
    items.push(...page.items)
    cursor = page.next_cursor
  }
  return items
}
