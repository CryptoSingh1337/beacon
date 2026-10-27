import { LazyOrganizationModal } from '#components'

export function useCreateOrganization() {
  const organizationModal = useOverlay().create(LazyOrganizationModal)

  return async function createOrganization() {
    const organization = await organizationModal.open()
    if (organization) {
      await navigateTo(`/organizations/${organization.key}`)
    }
  }
}
