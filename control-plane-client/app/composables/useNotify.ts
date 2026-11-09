export function useNotify() {
  const toast = useToast()
  const router = useRouter()

  function notifySuccess(title: string, description?: string) {
    toast.add({ title, description, color: 'success', icon: 'i-lucide-circle-check' })
  }

  function notifyError(message: string) {
    toast.add({ id: message, title: message, color: 'error', icon: 'i-lucide-circle-alert' })
  }

  function notifyFailure(error: unknown) {
    notifyError((error as { data?: { message?: string } }).data?.message ?? 'Something went wrong. Please try again.')
  }

  function notifyChangeRequest(projectKey: string, request: ChangeRequest) {
    toast.add({
      title: 'Approval requested',
      description: `Nothing changes until someone approves the request for ${request.target_name}.`,
      color: 'success',
      icon: 'i-lucide-git-pull-request-arrow',
      actions: [{
        label: 'View request',
        color: 'neutral',
        variant: 'outline',
        onClick: () => router.push({ path: `/projects/${projectKey}/change-requests`, query: { request: String(request.id) } })
      }]
    })
  }

  return { notifySuccess, notifyError, notifyFailure, notifyChangeRequest }
}
