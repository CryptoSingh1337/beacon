export default definePayloadPlugin(() => {
  definePayloadReducer('FetchError', (error) => {
    if (!(error instanceof Error) || isNuxtError(error)) {
      return false
    }
    const { status, data } = error as { status?: number, data?: unknown }
    return { status, message: error.message, data }
  })
  definePayloadReviver('FetchError', ({ status, message, data }) => createError({ status, message, data }))
})
