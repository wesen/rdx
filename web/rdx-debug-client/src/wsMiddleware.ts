import type { Middleware } from '@reduxjs/toolkit'

import { sendWS } from './wsClient'

type CounterStateShape = {
  counter: {
    value: number
  }
}

const shouldSend = (actionType: string) =>
  actionType.startsWith('counter/')

export const wsMiddleware: Middleware =
  (storeAPI) => (next) => (action) => {
    const result = next(action)

    if (typeof action === 'object' && action && 'type' in action) {
      const actionType = String(action.type)
      if (shouldSend(actionType)) {
        const state = storeAPI.getState() as CounterStateShape
        const payload = {
          type: actionType,
          payload: 'payload' in action ? action.payload : undefined,
          timestamp: new Date().toISOString(),
          state: {
            counter: state.counter,
          },
        }
        const message = JSON.stringify(payload)
        sendWS(message)
      }
    }

    return result
  }
