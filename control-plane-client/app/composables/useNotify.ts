export function useNotify() {
  const toast = useToast()

  function notifySuccess(title: string, description?: string) {
    toast.add({ title, description, color: 'success', icon: 'i-lucide-circle-check' })
  }

  function notifyError(message: string) {
    toast.add({ id: message, title: message, color: 'error', icon: 'i-lucide-circle-alert' })
  }

  function notifyFailure(error: unknown) {
    notifyError((error as { data?: { message?: string } }).data?.message ?? 'Something went wrong. Please try again.')
  }

  return { notifySuccess, notifyError, notifyFailure }
}
