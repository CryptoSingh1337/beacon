export function isVersionConflict(error: unknown) {
  const { status, data } = error as { status?: number, data?: { message?: string } }
  return status === 409 && (data?.message ?? '').endsWith(' was changed since you read it')
}
