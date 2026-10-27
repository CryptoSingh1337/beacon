import { LazyProjectModal } from '#components'

export function useCreateProject() {
  const projectModal = useOverlay().create(LazyProjectModal)

  return async function createProject(organization: Organization) {
    const project = await projectModal.open({ organization })
    if (project) {
      await navigateTo(`/projects/${project.key}`)
    }
  }
}
