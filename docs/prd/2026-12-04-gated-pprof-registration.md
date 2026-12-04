---
id: 2026-12-04-gated-pprof-registration
title: Gated Pprof Registration
status: Implemented
created: 2026-12-04
authors: ["@bborbe"]
tags: [prd, pprof, profiling, security, gorilla]
related_issues: []
implemented_pr: ""
superseded_by: ""
---

# PRD: Gated Pprof Registration

**Status**: Implemented ✅
**Created**: 2026-12-04
**Target**: github.com/bborbe/http library

## Summary

Add loopback- and token-gated pprof registration helpers so a gorilla service
can expose the profiling endpoints with one safe call instead of hand-rolling a
gate in every binary.

## Problem Statement

`RegisterPprof` mounts the pprof endpoints with no gate at all. A service that
adopts it publishes `/debug/pprof/cmdline` — its own argv, which routinely
carries tokens and DSNs — to every interface it binds. The loopback gate that
solves this exists twice, hand-rolled and drifting, in attention-controller and
claude-wrapper; a third service, agent-task-executor, gates the same surface
behind an auth secret. The library should provide the safe shapes once.

## Goals

- Expose the pprof endpoints only when the server's listen address is loopback.
- Treat an empty host, a malformed address and an unresolvable name as "not
  loopback", so the failure direction withholds the debug surface.
- Resolve `localhost` rather than trusting the name, so a hosts entry cannot
  make a public bind read as local.
- Offer a bearer-token gate for a service that binds a non-loopback interface.
- Declare the five endpoint paths once, shared with the existing ungated
  registration.
- Log every mount and every refusal, so a silently disabled profile surface is
  diagnosable.

### Non-Goals

- A stdlib `*http.ServeMux` variant. `claude-wrapper` registers on a
  `*http.ServeMux`, but this helper is deliberately gorilla-only; a stdlib
  variant is out of scope for this change.
- Changing `RegisterPprof`. It keeps its exact signature and behaviour — it
  still mounts unconditionally with no gate and no log line, because its
  existing callers gate the router themselves.
- Per-request authorization, rate limiting or IP filtering beyond the three
  gates above.

## Technical Specification

New file `http_pprof-gated.go`, package `http`.

```go
func IsLoopbackListen(addr string) bool
func IsLoopbackAddr(addr string) bool
func RegisterPprofIfLoopback(router *mux.Router, listen string) bool
func RegisterPprofIfLoopbackRequest(router *mux.Router) bool
func RegisterPprofWithAuth(router *mux.Router, token string) bool
func NewPprofLoopbackHandler(next http.Handler) http.Handler
func NewPprofAuthHandler(next http.Handler, token string) http.Handler
```

`IsLoopbackListen` splits the host and port, refuses an empty host, parses a
literal IP, and otherwise resolves the name. A parse or resolution failure
returns `false`.

`RegisterPprofIfLoopback` checks the router for nil first, then the listen
address. It mounts the endpoints and logs one `Infof` on success, or logs one
`Warningf` naming the listen address and returns `false` without mounting.

`RegisterPprofWithAuth` checks the router for nil, refuses an empty token, and
otherwise mounts every endpoint wrapped by `NewPprofAuthHandler`, logging one
`Infof`.

`NewPprofAuthHandler` compares the presented `Authorization` header against
`Bearer <token>` with `crypto/subtle.ConstantTimeCompare`. On mismatch it writes
`401` with `WWW-Authenticate: Bearer` and does not call `next`.

`IsLoopbackAddr` classifies a request's remote address: it splits the host and
port, parses the host as an IP, and reports `ip.IsLoopback()`. When the split
fails it parses the whole string as an IP. An unparseable address is `false`.

`RegisterPprofIfLoopbackRequest` checks the router for nil, logs one `Infof`,
and mounts all five endpoints wrapped by `NewPprofLoopbackHandler`. That handler
reads `r.RemoteAddr` only and answers `404` to a non-loopback caller before
`next` runs.

### Three forms

The three registration helpers answer three different questions:

- `RegisterPprofIfLoopback` is a bind-time gate: use it for an admin server
  that already listens on a loopback address.
- `RegisterPprofIfLoopbackRequest` is a per-request gate: use it for a server
  bound to all interfaces that cannot be rebound, such as `vault-ui` and
  `vault-api` on `:9090` behind a gateway. Loopback callers get the profile
  surface; every other caller gets `404`.
- `RegisterPprofWithAuth` is a bearer gate: use it for remote access where a
  credential is available.

### Decision: the per-request gate ignores forwarded headers

`NewPprofLoopbackHandler` consults `r.RemoteAddr` and nothing else. It
deliberately does not read `X-Forwarded-For`, `X-Real-IP` or any other header.
A forwarded header is attacker-controlled: honouring it would let a remote
caller claim to be loopback and would turn the gate into a no-op behind any
proxy that forwards untrusted headers. A `404` (rather than `403`) is returned
so the endpoint does not advertise that it exists.

The five routes live in one unexported `registerPprofPaths(router, wrap)`.
`RegisterPprof` and `RegisterPprofIfLoopback` pass a nil wrapper (identity);
`RegisterPprofWithAuth` passes a closure over `NewPprofAuthHandler`, so all five
endpoints are gated, not just the index.

### Decision: `Authorization: Bearer`

The token gate uses `Authorization: Bearer <token>` even though
agent-task-executor today uses its own `X-Agent-Auth` header. The bearer form is
the standard a new service can adopt without inventing a header; the existing
header stays that service's own gate.

### Follow-Up

attention-controller should delete its local `isLoopbackListen` /
`registerPprofIfLoopback` and call `RegisterPprofIfLoopback` on its next
dependency bump, so the gate stops existing in more than one place.

## Testing Strategy

`http_pprof-gated_test.go` (Ginkgo/Gomega, `package http_test`) covers:

- an `IsLoopbackListen` table over loopback IPv4/IPv6, `localhost`, empty host,
  wildcard hosts, a private address, a malformed address and an empty string;
- the loopback and non-loopback listen forms, asserting both the return value
  and the absence/presence of the route;
- nil-router handling for both helpers;
- the bearer gate's accept and reject, including `WWW-Authenticate`;
- the five-path set for both mounting helpers and for the auth helper with and
  without credentials;
- an `IsLoopbackAddr` table over loopback IPv4/IPv6 with and without a port, a
  private address, a malformed address and an empty string;
- `NewPprofLoopbackHandler` accepting loopback, rejecting a remote address
  without calling `next`, and rejecting a remote address that carries a
  spoofed `X-Forwarded-For: 127.0.0.1`;
- the five-path set for `RegisterPprofIfLoopbackRequest`, served to both a
  loopback and a remote caller.

Requests use `net/http/httptest`; no real socket is bound.

## Open Questions

None.
