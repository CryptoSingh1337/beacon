export function isVersionConflict(error: unknown) {
  const { status, data } = error as { status?: number, data?: { message?: string } }
  return status === 409 && (data?.message ?? '').endsWith(' was changed since you read it')
}

export function pendingChangeRequestId(error: unknown) {
  const { status, data } = error as { status?: number, data?: { message?: string } }
  const match = status === 409 ? / a change request is already pending \(#(\d+)\)$/.exec(data?.message ?? '') : null
  return match ? Number(match[1]) : null
}
