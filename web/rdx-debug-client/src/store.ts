import { configureStore } from '@reduxjs/toolkit'

import counterReducer from './counterSlice'
import { healthApi } from './healthApi'
import wsReducer from './wsSlice'
import { wsMiddleware } from './wsMiddleware'

export const store = configureStore({
  reducer: {
    counter: counterReducer,
    ws: wsReducer,
    [healthApi.reducerPath]: healthApi.reducer,
  },
  middleware: (getDefaultMiddleware) =>
    getDefaultMiddleware().concat(wsMiddleware, healthApi.middleware),
})

export type RootState = ReturnType<typeof store.getState>
export type AppDispatch = typeof store.dispatch
