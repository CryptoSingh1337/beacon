const versionConflictMessages = ['flag was changed since you read it', 'policy was changed since you read it']

export function isVersionConflict(error: unknown) {
  const { status, data } = error as { status?: number, data?: { message?: string } }
  return status === 409 && versionConflictMessages.includes(data?.message ?? '')
}
