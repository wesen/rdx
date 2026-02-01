---
Title: 'Misguided protocol interface: keep/remove analysis'
Ticket: RDX-002-SERVER-DESIGN
Status: active
Topics:
    - server-design
    - analysis
DocType: analysis
Intent: long-term
Owners: []
RelatedFiles:
    - Path: rdx/cmd/rdx/socketcluster.go
      Note: SocketCluster monitor wiring and channel subscription
    - Path: rdx/pkg/rtk/reports/client.go
      Note: GraphQL transport client for reports
    - Path: rdx/pkg/rtk/reports/replay.go
      Note: Replay event parsing for lifted-state payloads
    - Path: rdx/pkg/rtk/scclient/client.go
      Note: SocketCluster transport client and ack/read loop
    - Path: rdx/pkg/rtk/session_registry/registry.go
      Note: Session registry data model and observation logic
    - Path: rdx/pkg/rtk/session_registry/selector.go
      Note: Selector grammar for instance/label matching
    - Path: rdx/pkg/rtk/socketcluster.go
      Note: Relay message type and payload/action decode helpers
ExternalSources: []
Summary: The current code is a SocketCluster/Redux DevTools client plus report tooling; keep the protocol-agnostic parsing/selection logic, remove SocketCluster/GraphQL transport coupling, and pivot to a local-server event pipeline with first-class middleware.
LastUpdated: 2026-02-01T16:30:33.511159251-05:00
WhatFor: Guide refactoring toward a local server + custom middleware.
WhenToUse: When deciding what to salvage vs delete from the current protocol client implementation.
---


# Misguided Protocol Interface: Keep/Remove Analysis

## Context and framing

The current RDX codebase is, in substance, a CLI client for the Redux DevTools "remotedev" protocol over SocketCluster and a separate GraphQL report endpoint. The core behaviors are: connect over WebSocket, "login" and subscribe to a channel, parse relay messages into actions/states, and print them. This is a reasonable diagnostic tool, but it is not the right substrate for the new goal: **run a local server and own the middleware layer**.

If we keep the current architecture, we implicitly accept the SocketCluster framing (handshake/ack, channel subscription, JSON-in-JSON payloads, and external report storage). For a local server design, those are incidental constraints. What we want to preserve is the logic that is *about events and sessions*, not the logic that is *about SocketCluster*. This analysis separates those two.

## What the current code actually does (fast, accurate inventory)

1. **Transport client (SocketCluster).**
   - `rdx/pkg/rtk/scclient/client.go` implements a WebSocket client with handshake (`Connect`), acked RPCs (`EmitAck`), raw message hooks (`OnRaw`), and publish subscription callbacks (`OnPublish`). It is explicitly keyed to SocketCluster message shapes, keepalive (`#1`/`#2`), and ack IDs.

2. **Relay message shape and decode helpers.**
   - `rdx/pkg/rtk/socketcluster.go` defines `SocketClusterRelayMessage`, plus `DecodePayload` and `DecodeAction` for JSON strings inside JSON. `EffectiveInstanceID` normalizes a legacy `id`/`instanceId` duality.

3. **Session registry and selection.**
   - `rdx/pkg/rtk/session_registry/registry.go` tracks `Session` metadata and time ranges, with `Registry.Observe` applying that model to a relay message. 
   - `rdx/pkg/rtk/session_registry/selector.go` provides the selector grammar (exact, prefix, regex) used by the CLI.

4. **CLI behaviors around streaming and state access.**
   - `rdx/cmd/rdx/socketcluster.go` creates a `socketClusterMonitor` that logs in, subscribes to a channel, and exposes a message channel. 
   - `rdx/cmd/rdx/tail_runtime.go` consumes that stream and produces action rows (including optional state). 
   - `rdx/cmd/rdx/socketcluster_commands.go` implements `list`, `state`, and `watch` over the streaming data. These map relay messages into rows for output.

5. **Report ingestion and replay tooling.**
   - `rdx/pkg/rtk/reports/client.go` is a GraphQL client for `reports` and `report(id)`; it assumes a remote HTTP GraphQL server. 
   - `rdx/pkg/rtk/reports/replay.go` parses report payloads into action/state events, including lifted-state payloads that match Redux DevTools.

Collectively, this is a client (not a server) and the transport assumptions are threaded throughout the command layer and the monitoring glue.

## Why this is a mismatch for a local server + custom middleware

The new design goal flips the system: we want **a server that receives events locally**, runs our middleware, and exposes a query/stream API. The SocketCluster client architecture assumes the opposite: someone else hosts the server, and we only decode what they send. As a result:

- Transport details (`#handshake`, `#subscribe`, ack IDs, channel selection) are *baked into* session observation and streaming. (`scclient.Client.readLoop`, `newSocketClusterMonitor`)
- Payloads are JSON strings embedded inside JSON, requiring repeated decode steps (`SocketClusterRelayMessage.DecodePayload`, `DecodeAction`). In a local server, we can store structured objects directly and avoid the double-decode pipeline.
- The report workflow assumes a separate GraphQL server. For a local server, reports can be handled by the same process with a more direct API and storage model.

So: we should keep the domain logic that makes sense for a local server (sessions, selection, replay), and remove or rewrite the protocol-specific machinery.

## What to keep (or keep with light refactor)

These are the pieces that encode *protocol-agnostic* semantics and are valuable regardless of transport.

### Keep with minimal changes

- **Session model and registry.**
  - `rdx/pkg/rtk/session_registry/registry.go` (`Registry.Observe`, `Session`) is effectively a small in-memory index keyed by instance ID with first/last seen timestamps. This will remain useful for a local server as the in-process session tracker; swap the input from relay messages to our internal event type.

- **Selector logic.**
  - `rdx/pkg/rtk/session_registry/selector.go` (`ParseSelector`, `SelectSessions`) is transport-neutral and valuable for CLI selection and API filters. Keep as-is; it will select from server-side sessions rather than from SocketCluster messages.

- **Report replay logic.**
  - `rdx/pkg/rtk/reports/replay.go` (`ReplayEventsFromPayload`, `replayLiftedState`) is a good parser for historical reports in lifted-state or action-list formats. If we keep the same report storage format, this logic is directly reusable; otherwise, it can be adapted to the new store shape.

### Keep but refactor to remove protocol coupling

- **Event decode helpers.**
  - `rdx/pkg/rtk/socketcluster.go` provides `DecodePayload` and `DecodeAction`, but the *type* `SocketClusterRelayMessage` is transport-specific. Keep the idea of a `DecodeAction` helper, but move it to a transport-agnostic event type (e.g., `Event{Action any, State any}`) and treat string payloads as a legacy compatibility path.

- **State path access.**
  - `rdx/pkg/rtk/path.go` (`GetByDotPath`, `RequirePath`) is a small, general utility. Keep as-is for watch/state queries. It should be used against structured state objects, not JSON strings.

## What to remove (or replace entirely)

These pieces are valuable only for SocketCluster + remote DevTools and should not survive the local-server architecture.

- **SocketCluster transport client.**
  - `rdx/pkg/rtk/scclient/client.go` is pure transport glue: handshake, ack map, socketcluster frame semantics, ping handling. It should be deleted or moved to a deprecated/legacy transport package that is *not* in the new server path.

- **SocketCluster relay message model.**
  - `rdx/pkg/rtk/socketcluster.go` should lose `SocketClusterRelayMessage` entirely. Its data model is centered around the DevTools bridge, not our server.

- **SocketCluster monitor and command runtimes.**
  - `rdx/cmd/rdx/socketcluster.go`, `rdx/cmd/rdx/socketcluster_commands.go`, and `rdx/cmd/rdx/tail_runtime.go` all assume a remote stream of relay messages. These should be replaced by local-server query endpoints or event-stream subscriptions.

- **GraphQL report client.**
  - `rdx/pkg/rtk/reports/client.go` is built for an external GraphQL server. For a local server, define the report API within the same process (HTTP/WS or in-process); keep `reports` domain types, but drop the GraphQL transport.

## A transport-agnostic server model (sketch)

We should reframe the code in terms of an internal event pipeline with a consistent event type. The middleware stack should observe (and optionally mutate) structured events, not SocketCluster frames.

Pseudocode sketch (server-side flow):

```
# Ingest events from local instruments or transport adapters.
function ingest(rawEvent):
    event = normalize(rawEvent)            # decode JSON strings, parse timestamps
    sessionRegistry.observe(event)
    for mw in middlewares:
        event = mw(event)                  # allow filter/augment
        if event == nil: return            # dropped
    store.append(event)
    stream.broadcast(event)

# Example middleware idea
function mw_filter_by_action_type(event):
    if event.action.type in ignoredTypes:
        return nil
    return event
```

This model (1) makes the transport pluggable, and (2) preserves the useful parts of the current code: session registry, selection, replay, and path querying.

## Practical mapping: old to new

- **`SocketClusterRelayMessage` -> `Event`**
  - Current: `SocketClusterRelayMessage{Type, InstanceID, Payload, Action}` in `rdx/pkg/rtk/socketcluster.go`.
  - New: `Event{Kind, InstanceID, Action any, State any, Timestamp}` with structured values.
  - Migration: replace `DecodePayload`/`DecodeAction` with a single `NormalizeEvent` function that can still handle legacy string payloads.

- **`socketClusterMonitor` -> local transport adapter**
  - Current: `newSocketClusterMonitor` logs in and subscribes to a channel (`rdx/cmd/rdx/socketcluster.go`).
  - New: a local `adapter.Listen()` that receives events from in-process hooks or a minimal local WebSocket endpoint.

- **CLI commands -> server queries**
  - Current: `list`, `tail`, `state`, `watch` are built over a passive remote stream.
  - New: these commands become clients of our local server API; the internal semantics can remain (selector, watch, tail), but the data source flips to our store/stream.

- **GraphQL reports -> local report store**
  - Current: `reports.Client` hits `/graphql` and parses JSON (`rdx/pkg/rtk/reports/client.go`).
  - New: server stores reports in-process and offers a direct REST/WS API or a small Go client. `ReplayEventsFromPayload` can remain if we keep report payload formats.

## Keep/remove summary (short form)

**Keep:**
- Session registry and selector (`rdx/pkg/rtk/session_registry/registry.go`, `rdx/pkg/rtk/session_registry/selector.go`).
- Report replay parser (`rdx/pkg/rtk/reports/replay.go`).
- Path helpers (`rdx/pkg/rtk/path.go`).

**Refactor:**
- `DecodeAction`/`DecodePayload` logic into transport-agnostic normalization.

**Remove/replace:**
- SocketCluster client + monitor glue (`rdx/pkg/rtk/scclient/client.go`, `rdx/cmd/rdx/socketcluster.go`, `rdx/cmd/rdx/socketcluster_commands.go`).
- GraphQL transport client (`rdx/pkg/rtk/reports/client.go`).

## Closing observation

The safest salvage path is to treat SocketCluster as a legacy adapter and move the semantics (events, sessions, replay, selection) into a new `server` package with a transport-agnostic `Event` type and middleware pipeline. This keeps the good work while dropping the protocol dependence that led us astray.
