import { createSlice } from '@reduxjs/toolkit'
import type { PayloadAction } from '@reduxjs/toolkit'

type WSStatus = 'disconnected' | 'connecting' | 'connected' | 'error'

type WSState = {
  status: WSStatus
  lastSent: string | null
  lastSentAt: string | null
  lastError: string | null
}

const initialState: WSState = {
  status: 'disconnected',
  lastSent: null,
  lastSentAt: null,
  lastError: null,
}

const wsSlice = createSlice({
  name: 'ws',
  initialState,
  reducers: {
    wsConnecting: (state) => {
      state.status = 'connecting'
      state.lastError = null
    },
    wsConnected: (state) => {
      state.status = 'connected'
      state.lastError = null
    },
    wsDisconnected: (state) => {
      state.status = 'disconnected'
    },
    wsError: (state, action: PayloadAction<string>) => {
      state.status = 'error'
      state.lastError = action.payload
    },
    wsSent: (state, action: PayloadAction<string>) => {
      state.lastSent = action.payload
      state.lastSentAt = new Date().toISOString()
    },
  },
})

export const { wsConnected, wsConnecting, wsDisconnected, wsError, wsSent } =
  wsSlice.actions

export default wsSlice.reducer
