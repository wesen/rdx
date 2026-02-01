import type { Dispatch, Middleware, UnknownAction } from '@reduxjs/toolkit'

import {
  wsConnected,
  wsConnecting,
  wsDisconnected,
  wsError,
  wsSent,
} from './wsSlice'

const wsURL = import.meta.env.VITE_WS_URL?.trim() || 'ws://localhost:8787/ws'

type CounterStateShape = {
  counter: {
    value: number
  }
}

let socket: WebSocket | null = null
let connecting = false

const ensureConnection = (dispatch: Dispatch<UnknownAction>) => {
  if (socket && socket.readyState === WebSocket.OPEN) {
    return
  }
  if (connecting) {
    return
  }

  connecting = true
  dispatch(wsConnecting())

  socket = new WebSocket(wsURL)
  socket.onopen = () => {
    connecting = false
    dispatch(wsConnected())
  }
  socket.onclose = () => {
    connecting = false
    socket = null
    dispatch(wsDisconnected())
  }
  socket.onerror = () => {
    connecting = false
    dispatch(wsError('WebSocket error'))
  }
  socket.onmessage = (event) => {
    if (event?.data) {
      // eslint-disable-next-line no-console
      console.info('[ws] server message', event.data)
    }
  }
}

const shouldSend = (actionType: string) =>
  actionType.startsWith('counter/')

export const wsMiddleware: Middleware =
  (storeAPI) => {
    ensureConnection(storeAPI.dispatch)

    return (next) => (action) => {
      const result = next(action)

    if (typeof action === 'object' && action && 'type' in action) {
      const actionType = String(action.type)
      if (!actionType.startsWith('ws/') && shouldSend(actionType)) {
        ensureConnection(storeAPI.dispatch)

        if (socket && socket.readyState === WebSocket.OPEN) {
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
          socket.send(message)
          storeAPI.dispatch(wsSent(message))
        }
      }
    }

      return result
    }
  }
