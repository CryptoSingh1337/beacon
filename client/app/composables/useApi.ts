type ApiOptions = NonNullable<Parameters<typeof $fetch>[1]> & {
  successMessage?: string
}

export function useApi() {
  const toast = useToast()

  function notifyError(message: string) {
    toast.add({ title: message, color: 'error', icon: 'i-lucide-circle-alert' })
  }

  async function request<T>(url: string, { successMessage, ...options }: ApiOptions = {}) {
    try {
      const data = await $fetch<T>(url, options)
      if (successMessage) {
        toast.add({ title: successMessage, color: 'success', icon: 'i-lucide-circle-check' })
      }
      return { ok: true as const, data }
    } catch (error) {
      notifyError((error as { data?: { message?: string } }).data?.message ?? 'Something went wrong. Please try again.')
      return { ok: false as const }
    }
  }

  return { request, notifyError }
}
