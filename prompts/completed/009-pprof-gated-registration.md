---
status: completed
summary: Added loopback- and bearer-gated pprof registration helpers sharing the five paths with the existing ungated RegisterPprof, with tests, PRD, README and CHANGELOG updates
execution_id: http-pprof-exec-009-pprof-gated-registration
dark-factory-version: v0.199.12
created: "2026-12-04T15:34:12Z"
queued: "2026-12-04T15:34:12Z"
started: "2026-12-04T15:34:42Z"
completed: "2026-12-04T15:37:34Z"
---

# Add a gated pprof registration

<summary>
- A new helper mounts the profiling endpoints on a gorilla router only when the server's listen address is loopback, and reports whether it mounted
- A second helper mounts the same endpoints behind a bearer-token gate, for a service that binds a non-loopback interface
- Both share one mount body with the existing ungated registration, so the five endpoint paths are declared once
- An empty host (`:9090`), a malformed address and an unresolvable name all count as "not loopback" and withhold the endpoints
- `localhost` is resolved rather than trusted, so a hosts entry cannot make a public bind read as local
- Every mount and every refusal logs one line, so a silently disabled profile surface is diagnosable
- The existing ungated registration keeps its exact behaviour and signature
- Tests cover the loopback and non-loopback listen forms, the bearer gate's accept and reject, and the path set both helpers mount
</summary>

<objective>
Give every bborbe Go service a one-line way to expose pprof that is safe by default. Today `RegisterPprof` mounts the endpoints with no gate at all, so a service that adopts it publishes `/debug/pprof/cmdline` — its own argv, which routinely carries tokens and DSNs — to every interface it binds. The loopback gate that solves this exists twice, hand-rolled and drifting, in attention-controller and claude-wrapper; a third service, agent-task-executor, gates the same surface behind an auth secret. Promote the loopback form into the library so a gorilla service gets the safe shape by calling one function, and keep the ungated `RegisterPprof` for callers that mount it on a router they already gate.
</objective>

<context>
Read `README.md` for the package's conventions (this repo has no `CLAUDE.md`).

Read these files before writing anything — they are the patterns the new code must follow:
- `http_pprof.go` — the existing `RegisterPprof`, whose five paths the new helpers must share rather than restate.
- `http_server.go` — `NewServer` and `CreateServerOptions`, so the listen address the gate inspects is the same string the server binds.
- `http_garbage-collector-handler.go` and one other `http_*handler.go` — the handler-constructor style this package uses.
- `http_suite_test.go` and a handler test such as `http_handler-func_test.go` — the Ginkgo/Gomega suite layout and the `httptest.NewRecorder` style the new tests use. No test in this repo constructs a gorilla router, so build one with `mux.NewRouter()` in the new test; `http_server_test.go` binds a real socket and is not the pattern to copy.
- `docs/dod.md` — the Definition of Done this prompt is judged against.
- `docs/prd/README.md` and one existing file under `docs/prd/` — the PRD shape you must follow.

Coding-plugin docs available in the container under `/home/node/.claude/plugins/marketplaces/coding/docs/` — read the ones your change touches: `go-http-handler-refactoring-guide.md` (handler placement), `go-glog-guide.md` (log levels), `go-error-wrapping-guide.md` (never `fmt.Errorf`; use `github.com/bborbe/errors` where an error is returned), `go-testing-guide.md` (Ginkgo table tests) and `go-licensing-guide.md` (the BSD header every new `.go` file carries).
</context>

<requirements>
1. Add a new file `http_pprof-gated.go`, package `http`.

2. Add the listen-address gate:
   ```go
   // IsLoopbackListen reports whether a "host:port" listen address binds to a
   // loopback interface.
   func IsLoopbackListen(addr string) bool
   ```
   Semantics, in this order:
   - `net.SplitHostPort` failure → `false`.
   - An empty host (`":9090"`) → `false`. An empty host binds **every** interface, so it is refused explicitly rather than read as "unspecified, therefore local".
   - `net.ParseIP(host)` succeeds → return `ip.IsLoopback()`.
   - Otherwise resolve the name with `net.ResolveIPAddr("ip", host)` and return `resolved.IP.IsLoopback()`; a resolution error → `false`.
   Resolve `localhost` rather than special-casing it: a hosts file or resolver mapping it to a routable address would otherwise report loopback while the server binds publicly. The lookup runs once per process at registration, never per request, so its cost does not matter. Its bound is the resolver's own timeout: a hung resolver delays process start, never a request, which is the accepted trade here.
   The failure direction is deliberate: "cannot prove loopback" withholds the debug surface, never exposes it.

3. Add the gorilla-mux helper:
   ```go
   // RegisterPprofIfLoopback mounts the pprof endpoints on router when listen is
   // a loopback address, and reports whether it did.
   func RegisterPprofIfLoopback(router *mux.Router, listen string) bool
   ```
   - Not loopback → log one `glog.Warningf` naming the listen address and stating that `/debug/pprof/cmdline` would publish this process's argv to every interface bound, then return `false`. Do not mount anything.
   - Loopback → log one `glog.Infof` naming the listen address, mount the endpoints, return `true`.
   Log on **both** branches: a silent success reads identically to a registration that never ran, which is the failure mode this whole helper exists to make visible.
   A nil `router` is checked first, logs one `glog.Warningf`, and returns `false` without panicking — so a nil router with a non-loopback address logs one line, not two.

4. Add the authenticated helper, for a service that binds a non-loopback interface and gates with a bearer token:
   ```go
   // RegisterPprofWithAuth mounts the pprof endpoints on router behind a bearer
   // token gate, and reports whether it mounted. An empty token mounts nothing.
   func RegisterPprofWithAuth(router *mux.Router, token string) bool

   // NewPprofAuthHandler wraps next so a request without
   // "Authorization: Bearer <token>" is answered 401 before next runs.
   func NewPprofAuthHandler(next http.Handler, token string) http.Handler
   ```
   - `RegisterPprofWithAuth` with an empty `token` logs one `glog.Warningf` explaining that an empty token would publish the profile surface unauthenticated, mounts nothing, and returns `false`.
   - A nil `router` likewise logs one `glog.Warningf` and returns `false` without panicking, matching requirement 3.
   - Otherwise it mounts the same five endpoints with every handler wrapped by `NewPprofAuthHandler`, logs one `glog.Infof`, and returns `true`.
   - `NewPprofAuthHandler` compares the presented token in constant time (`crypto/subtle.ConstantTimeCompare`). On mismatch it writes `401` with `WWW-Authenticate: Bearer` and does not call `next`. On match it calls `next`.
   The bearer contract is deliberate even though `agent-task-executor` today uses its own `X-Agent-Auth` header: `Authorization: Bearer` is the standard form a new service can adopt without inventing a header, and the existing header stays that service's own gate. Record that choice in the PRD.

5. Declare the five endpoint paths **once**. Extract the body of the existing `RegisterPprof` into an unexported
   `registerPprofPaths(router *mux.Router, wrap func(http.Handler) http.Handler)`, which registers each of the five routes with `.Handler(wrap(http.HandlerFunc(...)))` — `.Handler`, not `.HandlerFunc`, because `wrap` returns an `http.Handler`; a `nil` `wrap` registers the handler unwrapped (use an identity closure, never a nil dereference).
   - `RegisterPprof` and `RegisterPprofIfLoopback` pass `nil`.
   - `RegisterPprofWithAuth` passes a closure over `NewPprofAuthHandler` with the token, so every one of the five endpoints is gated — not just `/debug/pprof/`.
   `RegisterPprof` keeps its exact signature and behaviour: it still mounts unconditionally with no gate and no log line, because its existing callers gate the router themselves. This delegation is the only change to `RegisterPprof`.

6. Keep every function small enough for the repo's linters (`funlen` 80 lines, `nestif` 4). The auth check belongs in `NewPprofAuthHandler`, not inline in the mount helper.

7. Add `http_pprof-gated_test.go` (Ginkgo/Gomega, `package http_test`) covering:
   - `IsLoopbackListen` table: `"127.0.0.1:9090"` → true, `"[::1]:9090"` → true, `"localhost:9090"` → true, `":9090"` → false, `"[::]:9090"` → false, `"0.0.0.0:9090"` → false, `"192.168.178.30:9090"` → false, `"not-an-address"` → false, `""` → false.
   - `RegisterPprofIfLoopback(router, ":9090")` returns `false` **and** a request to `/debug/pprof/` on that router answers 404 — assert the absence, not just the return value.
   - `RegisterPprofIfLoopback(router, "127.0.0.1:9090")` returns `true` and a request to `/debug/pprof/` answers 200.
   - `RegisterPprofIfLoopback(nil, "127.0.0.1:9090")` returns `false` without panicking.
   - `RegisterPprofWithAuth(router, "")` returns `false` and mounts nothing: `/debug/pprof/` answers 404.
   - `RegisterPprofWithAuth(nil, "s3cret")` returns `false` without panicking.
   - `RegisterPprofWithAuth(router, "s3cret")`: `/debug/pprof/` without a header answers 401 with `WWW-Authenticate: Bearer`; with `Authorization: Bearer s3cret` answers 200; with `Authorization: Bearer wrong` answers 401.
   - A path-set test: for each of `/debug/pprof/`, `/debug/pprof/cmdline`, `/debug/pprof/profile?seconds=1`, `/debug/pprof/symbol`, `/debug/pprof/trace?seconds=1`, `RegisterPprof` and `RegisterPprofIfLoopback` on a loopback address answer something other than 404. This is the assertion that catches a helper that mounts four of the five.
   - An auth-coverage test over the same five paths on `RegisterPprofWithAuth`: with no `Authorization` header every path answers 401 with `WWW-Authenticate: Bearer`, and with `Authorization: Bearer s3cret` every path answers something other than 404. The unauthorized pass is what catches an auth helper that gates only the index — a valid-token-only pass cannot, because a gate applied to one of five handlers still answers 200 on the other four.
     Use the `seconds=1` query on `profile` and `trace`: their defaults are 30 s and 1 s, and the default profile alone would block the suite for half a minute per helper.
   Use `net/http/httptest` for the requests; do not bind a real socket.

8. Add `docs/prd/2026-12-04-gated-pprof-registration.md` following the shape of the existing files under `docs/prd/` — a new public API warrants one per `docs/prd/README.md`. It must record three decisions explicitly: the bearer header choice from requirement 4; a Non-Goal that this helper is gorilla-only — `claude-wrapper` registers on `*http.ServeMux`, so a stdlib variant is deliberately out of scope here; and a follow-up that `attention-controller` deletes its local `isLoopbackListen`/`registerPprofIfLoopback` and calls the library helper on its next dependency bump, so the gate stops existing in more than one place. Add its row to the "Current PRDs" table in `docs/prd/README.md`, as every existing PRD does.

9. Extend the `### Profiling Support` section in `README.md` with the two new helpers, one line each, stating the gate each applies. Keep the existing three bullet lines unchanged.

10. Add a `## Unreleased` entry to `CHANGELOG.md` in the repo's existing style, with a `- feat:` prefix, describing the gated registration as a new feature.

11. Run `make precommit` and confirm it passes; walk each numbered requirement against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass unchanged.
- All paths are repo-relative; no absolute or home-relative paths.
- Use Ginkgo/Gomega for tests; if you introduce an interface, mock it with Counterfeiter from `mocks/` rather than by hand.
- Wrap errors with `github.com/bborbe/errors`, matching the rest of the package.
- Do not add a `//nolint` without an explanation on the same line.
- Do not run `go mod vendor`; the repo does not commit `vendor/`.
- The new file name follows the package's existing `http_<thing>.go` convention, including the hyphen: `http_pprof-gated.go`.
</constraints>

<verification>
Run `make precommit` — must pass.
</verification>
