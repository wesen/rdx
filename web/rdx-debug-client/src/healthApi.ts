import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react'

export type HealthResponse = {
  ok: boolean
  ts: string
}

const httpBase =
  import.meta.env.VITE_HTTP_URL?.trim() || 'http://localhost:8787'

export const healthApi = createApi({
  reducerPath: 'healthApi',
  baseQuery: fetchBaseQuery({ baseUrl: httpBase }),
  endpoints: (builder) => ({
    getHealth: builder.query<HealthResponse, void>({
      query: () => '/healthz',
    }),
  }),
})

export const { useGetHealthQuery } = healthApi
