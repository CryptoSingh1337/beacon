type ApiOptions = NonNullable<Parameters<typeof $fetch>[1]> & {
  successTitle?: string
  successDescription?: string
}

export function useApi() {
  const toast = useToast()

  function notifyError(message: string) {
    toast.add({ title: message, color: 'error', icon: 'i-lucide-circle-alert' })
  }

  async function request<T>(url: string, { successTitle, successDescription, ...options }: ApiOptions = {}) {
    try {
      const data = await $fetch<T>(url, options)
      if (successTitle) {
        if (successDescription) {
          toast.add({ title: successTitle, description: successDescription, color: 'success', icon: 'i-lucide-circle-check' })
        } else {
          toast.add({ title: successTitle, color: 'success', icon: 'i-lucide-circle-check' })
        }
      }
      return { ok: true as const, data }
    } catch (error) {
      notifyError((error as { data?: { message?: string } }).data?.message ?? 'Something went wrong. Please try again.')
      return { ok: false as const }
    }
  }

  return { request, notifyError }
}
