import { LazyProjectModal } from '#components'

export function useCreateProject() {
  const projectModal = useOverlay().create(LazyProjectModal)

  return async function createProject() {
    const project = await projectModal.open()
    if (project) {
      await refreshNuxtData('projects')
      await navigateTo(`/projects/${project.id}`)
    }
  }
}
