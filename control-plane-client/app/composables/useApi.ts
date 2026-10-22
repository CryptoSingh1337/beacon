interface CallOptions {
  successTitle?: string
  successDescription?: string
}

export function useApi() {
  const toast = useToast()

  function notifySuccess(title: string, description?: string) {
    toast.add({ title, description, color: 'success', icon: 'i-lucide-circle-check' })
  }

  function notifyError(message: string) {
    toast.add({ title: message, color: 'error', icon: 'i-lucide-circle-alert' })
  }

  async function call<T>(action: () => Promise<T>, { successTitle, successDescription }: CallOptions = {}) {
    try {
      const data = await action()
      if (successTitle) {
        notifySuccess(successTitle, successDescription)
      }
      return { ok: true as const, data }
    } catch (error) {
      notifyError((error as { data?: { message?: string } }).data?.message ?? 'Something went wrong. Please try again.')
      return { ok: false as const }
    }
  }

  return { call, notifySuccess, notifyError }
}
