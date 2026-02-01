# RDX WS Debug Client

A minimal Vite + React + Redux Toolkit app that emits counter actions over WebSocket and displays server health.

## Quick start

```bash
bun install
bun dev
```

The app expects the WS debug server to be running (default `ws://localhost:8787/ws`).

## Environment overrides

```bash
VITE_WS_URL=ws://localhost:8787/ws
VITE_HTTP_URL=http://localhost:8787
```

## What to look for

- Each counter button click sends a WS payload.
- The server should log the incoming JSON payloads.
- The UI shows the last payload sent and health status.
