import { useMemo, useState } from 'react'

import './App.css'
import { decrement, increment, incrementByAmount, reset } from './counterSlice'
import { useGetHealthQuery } from './healthApi'
import { useAppDispatch, useAppSelector } from './hooks'
import { useWsStatus } from './useWsStatus'

const wsURL = import.meta.env.VITE_WS_URL?.trim() || 'ws://localhost:8787/ws'
const httpURL =
  import.meta.env.VITE_HTTP_URL?.trim() || 'http://localhost:8787'

const formatStatus = (value: string) => value.replace('-', ' ')

const statusTone = (value: string) => {
  switch (value) {
    case 'connected':
      return 'good'
    case 'connecting':
      return 'warn'
    case 'error':
      return 'bad'
    default:
      return 'neutral'
  }
}

type StatusPillProps = {
  label: string
  value: string
  tone: 'good' | 'warn' | 'bad' | 'neutral'
}

const StatusPill = ({ label, value, tone }: StatusPillProps) => (
  <div className={`status-pill status-pill--${tone}`}>
    <span className="status-pill__label">{label}</span>
    <span className="status-pill__value">{value}</span>
  </div>
)

function App() {
  const dispatch = useAppDispatch()
  const counter = useAppSelector((state) => state.counter.value)
  const wsState = useWsStatus()
  const [amount, setAmount] = useState(5)

  const {
    data: health,
    isLoading: healthLoading,
    isFetching: healthFetching,
    isError: healthError,
    refetch: refetchHealth,
  } = useGetHealthQuery(undefined, { pollingInterval: 5000 })

  const healthStatus = useMemo(() => {
    if (healthLoading) return 'loading'
    if (healthError) return 'error'
    if (health?.ok) return 'ok'
    return 'unknown'
  }, [healthError, healthLoading, health])

  const onIncrementByAmount = () => {
    dispatch(incrementByAmount(Number(amount) || 0))
  }

  return (
    <div className="app-shell">
      <div className="container py-5">
        <header className="d-flex flex-column flex-lg-row gap-3 justify-content-between align-items-start align-items-lg-center">
          <div>
            <p className="eyebrow">RDX Debug Harness</p>
            <h1 className="display-title">RTK WebSocket Signal Check</h1>
            <p className="subtitle">
              Every counter action is sent over WS. Check the server logs to
              confirm payloads.
            </p>
          </div>
          <div className="status-stack">
            <StatusPill
              label="WS"
              value={formatStatus(wsState.status)}
              tone={statusTone(wsState.status)}
            />
            <StatusPill
              label="Health"
              value={healthStatus}
              tone={healthStatus === 'ok' ? 'good' : healthStatus === 'error' ? 'bad' : 'warn'}
            />
          </div>
        </header>

        <section className="mt-4 grid-layout">
          <div className="card shadow-sm border-0">
            <div className="card-body p-4">
              <div className="counter-value">{counter}</div>
              <div className="btn-group flex-wrap gap-2" role="group">
                <button className="btn btn-dark" onClick={() => dispatch(increment())}>
                  Increment
                </button>
                <button className="btn btn-outline-dark" onClick={() => dispatch(decrement())}>
                  Decrement
                </button>
                <button className="btn btn-outline-danger" onClick={() => dispatch(reset())}>
                  Reset
                </button>
              </div>
              <div className="input-group mt-3">
                <span className="input-group-text">Amount</span>
                <input
                  className="form-control"
                  type="number"
                  value={amount}
                  onChange={(event) => setAmount(Number(event.target.value))}
                />
                <button className="btn btn-primary" onClick={onIncrementByAmount}>
                  Add
                </button>
              </div>
            </div>
          </div>

          <div className="card shadow-sm border-0">
            <div className="card-body p-4">
              <h2 className="section-title">Connection details</h2>
              <div className="details-list">
                <div>
                  <span className="details-label">WS URL</span>
                  <span className="details-value">{wsURL}</span>
                </div>
                <div>
                  <span className="details-label">HTTP URL</span>
                  <span className="details-value">{httpURL}</span>
                </div>
                <div>
                  <span className="details-label">Server health</span>
                  <span className="details-value">
                    {health?.ts ? `ok @ ${health.ts}` : 'unknown'}
                    {healthFetching ? ' (refreshing...)' : ''}
                  </span>
                </div>
              </div>
              <button className="btn btn-link px-0" onClick={() => refetchHealth()}>
                Refresh health status
              </button>
            </div>
          </div>

          <div className="card shadow-sm border-0 grid-span">
            <div className="card-body p-4">
              <h2 className="section-title">Last WS payload sent</h2>
              <pre className="payload-box">
                {wsState.lastSent || 'No payload sent yet.'}
              </pre>
              {wsState.lastSentAt ? (
                <p className="timestamp">Sent at {wsState.lastSentAt}</p>
              ) : null}
              {wsState.lastError ? (
                <p className="error-text">{wsState.lastError}</p>
              ) : null}
            </div>
          </div>
        </section>
      </div>
    </div>
  )
}

export default App
