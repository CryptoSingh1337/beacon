import type { PiniaColadaOptions } from '@pinia/colada'
import { getCurrentInstance } from 'vue'

export default {
  queryOptions: {
    gcTime: 0,
    ssrCatchError: true
  },
  plugins: [({ queryCache }) => {
    queryCache.$onAction((action) => {
      const instance = getCurrentInstance()
      if (action.name === 'refresh' && instance) {
        queryCache.track(action.args[0], instance)
      }
    })
  }]
} satisfies PiniaColadaOptions
