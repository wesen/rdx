export type WSStatus = 'disconnected' | 'connecting' | 'connected' | 'error'

export type WSClientState = {
  status: WSStatus
  lastSent: string | null
  lastSentAt: string | null
  lastError: string | null
}

const wsURL = import.meta.env.VITE_WS_URL?.trim() || 'ws://localhost:8787/ws'

let socket: WebSocket | null = null
let connecting = false
const pendingMessages: string[] = []

let state: WSClientState = {
  status: 'disconnected',
  lastSent: null,
  lastSentAt: null,
  lastError: null,
}

const listeners = new Set<(next: WSClientState) => void>()

const emit = () => {
  listeners.forEach((listener) => listener(state))
}

const setState = (partial: Partial<WSClientState>) => {
  state = { ...state, ...partial }
  emit()
}

export const getWSState = () => state

export const subscribeWS = (listener: (next: WSClientState) => void) => {
  listeners.add(listener)
  listener(state)
  return () => {
    listeners.delete(listener)
  }
}

export const connectWS = () => {
  if (socket && socket.readyState === WebSocket.OPEN) {
    return
  }
  if (connecting) {
    return
  }

  connecting = true
  setState({ status: 'connecting', lastError: null })

  socket = new WebSocket(wsURL)
  socket.onopen = () => {
    connecting = false
    setState({ status: 'connected', lastError: null })
    while (pendingMessages.length > 0) {
      const message = pendingMessages.shift()
      if (message) {
        socket?.send(message)
        setState({ lastSent: message, lastSentAt: new Date().toISOString() })
      }
    }
  }
  socket.onclose = () => {
    connecting = false
    socket = null
    setState({ status: 'disconnected' })
  }
  socket.onerror = () => {
    connecting = false
    setState({ status: 'error', lastError: 'WebSocket error' })
  }
  socket.onmessage = (event) => {
    if (event?.data) {
      // eslint-disable-next-line no-console
      console.info('[ws] server message', event.data)
    }
  }
}

export const sendWS = (message: string) => {
  connectWS()
  if (socket && socket.readyState === WebSocket.OPEN) {
    socket.send(message)
    setState({ lastSent: message, lastSentAt: new Date().toISOString() })
    return
  }
  pendingMessages.push(message)
}
