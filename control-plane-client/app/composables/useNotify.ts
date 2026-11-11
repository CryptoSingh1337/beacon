export function useNotify() {
  const toast = useToast()
  const route = useRoute()
  const router = useRouter()

  function viewRequestAction(projectKey: string, changeRequestId: number) {
    return {
      label: 'View request',
      color: 'neutral' as const,
      variant: 'outline' as const,
      onClick: () => router.push({ path: `/projects/${projectKey}/change-requests`, query: { request: String(changeRequestId) } })
    }
  }

  function notifySuccess(title: string, description?: string) {
    toast.add({ title, description, color: 'success', icon: 'i-lucide-circle-check' })
  }

  function notifyError(message: string) {
    toast.add({ id: message, title: message, color: 'error', icon: 'i-lucide-circle-alert' })
  }

  function notifyFailure(error: unknown) {
    const message = (error as { data?: { message?: string } }).data?.message ?? 'Something went wrong. Please try again.'
    const pendingId = pendingChangeRequestId(error)
    const projectKey = route.params.projectKey
    if (pendingId && typeof projectKey === 'string') {
      toast.add({ id: message, title: message, color: 'error', icon: 'i-lucide-circle-alert', actions: [viewRequestAction(projectKey, pendingId)] })
      return
    }
    notifyError(message)
  }

  function notifyChangeRequest(projectKey: string, request: ChangeRequest) {
    toast.add({
      title: 'Approval requested',
      description: `Nothing changes until someone approves the request for ${request.target_name}.`,
      color: 'success',
      icon: 'i-lucide-git-pull-request-arrow',
      actions: [viewRequestAction(projectKey, request.id)]
    })
  }

  return { notifySuccess, notifyError, notifyFailure, notifyChangeRequest }
}
