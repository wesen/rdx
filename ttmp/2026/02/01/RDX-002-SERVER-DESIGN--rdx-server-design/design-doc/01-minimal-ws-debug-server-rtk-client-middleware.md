---
Title: Minimal WS debug server + RTK client middleware
Ticket: RDX-002-SERVER-DESIGN
Status: active
Topics:
    - server-design
    - analysis
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: rdx/cmd/rdx-ws-debug/main.go
      Note: Minimal WS debug server implementation
    - Path: rdx/web/rdx-debug-client/README.md
      Note: Run instructions for the client app
    - Path: rdx/web/rdx-debug-client/src/App.tsx
      Note: Counter UI and status display
    - Path: rdx/web/rdx-debug-client/src/healthApi.ts
      Note: RTK Query health endpoint client
    - Path: rdx/web/rdx-debug-client/src/wsMiddleware.ts
      Note: Client middleware emitting WS payloads
ExternalSources: []
Summary: |
    A minimal, end-to-end test harness: a Go WebSocket server that prints events, and a Vite+React app with Redux Toolkit middleware that sends counter actions over WS.
LastUpdated: 2026-02-01T16:58:40-05:00
WhatFor: ""
WhenToUse: ""
---


# Minimal WS debug server + RTK client middleware

## Executive Summary

We need an end-to-end sanity check before designing a full local server + middleware stack. This document proposes a **very small** system: a Go WebSocket server that accepts connections and prints whatever it receives, plus a Vite/React counter app with a Redux Toolkit middleware that sends actions and state snapshots over WS. The result lets us verify connectivity, action emission, and payload shape with minimal moving parts.

## Problem Statement

The current codebase is a SocketCluster client and GraphQL report fetcher. That is the wrong substrate for a local server + custom middleware design. Before we build a full server, we need to validate the basic data path: **client emits events → server receives events → logs show correct payload**. This is a fast feedback loop to verify the Redux Toolkit (RTK) middleware, test WebSocket connectivity, and ensure the payload format is sensible for future ingestion.

## Proposed Solution

### Minimal server

A small Go binary provides a WebSocket endpoint and prints all received frames. It is intentionally dumb: it does not parse or store data, and it does not attempt to understand the event schema beyond printing. A small `/healthz` endpoint lets the client verify HTTP connectivity (used via RTK Query).

- Binary: `cmd/rdx-ws-debug` (Cobra + zerolog).
- HTTP server on `:8787`.
- WebSocket path: `/ws`.
- Accept all origins (dev-only).
- Log connect/disconnect events, plus each received message.
- Optional `/healthz` returns JSON `{ok: true, ts: ...}` and `Access-Control-Allow-Origin: *`.

### Minimal client

A Vite + React + TypeScript app with Redux Toolkit and a custom middleware:

- Vite app location: `rdx/web/rdx-debug-client`.
- A simple counter slice (`counter/increment`, `counter/decrement`, `counter/incrementByAmount`).
- A WS middleware that:
  - connects lazily to `ws://localhost:8787/ws` (or `VITE_WS_URL`)
  - sends an event for each action (filtered to counter actions by default)
  - includes a timestamp and the latest store state
- RTK Query `healthApi` hits `http://localhost:8787/healthz` (or `VITE_HTTP_URL`) to validate the server is running.
- Bootstrap for basic styling.

### Payload shape

We should keep the payload small and explicit. For now:

```
{
  "type": "counter/increment",
  "payload": 1,
  "timestamp": "2026-02-01T16:31:00Z",
  "state": { "counter": { "value": 3 } }
}
```

This is sufficient to verify message delivery and will later map to the server’s event model.

## Design Decisions

- **Keep the server dumb.** This is a connectivity test, not a full ingestion pipeline.
- **Filter to counter actions by default.** RTK emits internal actions; filtering reduces noise during early testing.
- **Use RTK Query for `/healthz`.** It exercises the Redux Toolkit data path and confirms the server is reachable.
- **Avoid complex reconnection logic.** The middleware is minimal and can be hardened later.

## Alternatives Considered

- **Use SocketCluster or a legacy protocol adapter.** Rejected: the goal is to avoid protocol coupling and test a clean WS path.
- **Use a mock server in Node.** Rejected: we want a Go baseline consistent with the intended backend.
- **Send only actions (no state).** Rejected: early validation benefits from seeing state snapshots in logs.

## Implementation Plan

1. Add Go WS debug server (Cobra + zerolog), with `/ws` and `/healthz`.
2. Add Vite React app with Redux Toolkit store and WS middleware.
3. Wire RTK Query `healthApi` to show server status.
4. Document run instructions and expected log output.

## Run Instructions (Dev)

Server:

```
cd rdx
go run ./cmd/rdx-ws-debug --addr :8787
```

Client:

```
cd rdx/web/rdx-debug-client
bun install
bun dev
```

Optional environment overrides:

- `VITE_WS_URL=ws://localhost:8787/ws`
- `VITE_HTTP_URL=http://localhost:8787`

Expected server log shape (example):

```
ws connected remote=127.0.0.1:54321
ws message remote=127.0.0.1:54321 size=128 message=\"{...}\"
```

## Open Questions

- Should the middleware include action `meta` and `error` fields for completeness?
- Do we want a minimal reconnect/backoff policy or leave that for later?

## References

- Ticket: `RDX-002-SERVER-DESIGN`
- Related analysis doc: `analysis/01-misguided-protocol-interface-keep-remove-analysis.md`
