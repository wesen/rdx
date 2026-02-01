# Tasks

## TODO

- [x] Draft design doc for minimal WS debug server + RTK client middleware

- [x] Server: add new `cmd/rdx-ws-debug` Cobra app with `--addr`, `--ws-path`, `--health-path`, `--log-level`
- [x] Server: implement `/ws` handler (gorilla/websocket, accept all origins, log connect/disconnect)
- [x] Server: log/print every received WS message with remote address + size
- [x] Server: implement `/healthz` JSON + CORS headers
- [x] Server: document run command + expected log output

- [x] Client: scaffold Vite React + TypeScript app under `rdx/web/rdx-debug-client`
- [x] Client: add deps `@reduxjs/toolkit`, `react-redux`, `bootstrap`
- [x] Client: create `counterSlice` with increment/decrement/incrementByAmount
- [x] Client: create `store` and wire Redux Provider
- [x] Client: create WS middleware (connect to `VITE_WS_URL`, send filtered counter actions)
- [x] Client: include timestamp + counter state in WS payload
- [x] Client: add RTK Query `healthApi` hitting `VITE_HTTP_URL` `/healthz`
- [x] Client: UI shows counter value, buttons, WS status, and health status
- [x] Client: basic Bootstrap layout + custom CSS

- [x] Docs: update design doc with final port/paths/env vars
- [x] Docs: add run instructions to ticket (server + client)
- [x] Docs: relate new files in docmgr + update changelog

- [x] Git: commit server work separately
- [x] Git: commit client work separately
- [ ] Git: commit docs/diary updates separately
