---
status: completed
summary: Added IsLoopbackAddr, NewPprofLoopbackHandler and RegisterPprofIfLoopbackRequest for per-request loopback gating of pprof, with tests, PRD, README and CHANGELOG updates
execution_id: http-pprof-exec-010-pprof-request-gate
dark-factory-version: v0.199.12
created: "2026-12-04T15:42:24Z"
queued: "2026-12-04T15:42:24Z"
started: "2026-12-04T15:42:53Z"
completed: "2026-12-04T15:49:32Z"
---

# Add a per-request loopback gate for pprof

<summary>
- A new helper mounts the profiling endpoints on a gorilla router and answers 404 to any request that does not come from a loopback address
- It exists because two services bind all interfaces and cannot be rebound, so the bind-time gate would mount nothing and leave them unprofilable
- The gate reads the connection's remote address only; forwarded headers are ignored, so a proxy cannot launder a remote caller into a loopback one
- It shares the five endpoint paths with the existing registrations
- The existing bind-time and bearer helpers are unchanged
- Tests cover the loopback and remote address forms, the forwarded-header case, and every one of the five paths
</summary>

<objective>
Close the gap that makes the safe pprof registration unusable for a service bound to all interfaces. `RegisterPprofIfLoopback` decides once, at registration, from the listen address; a service whose admin port is `:9090` therefore gets no pprof at all, which is the same outcome as before the helper existed. `vault-ui` and `vault-api` both bind `:9090` and cannot be rebound without breaking the gateway that proxies to them. A per-request check on the connection's remote address gives them a working profile surface on loopback and a 404 everywhere else, which is the shape `claude-code-router` already uses by hand.
</objective>

<context>
Read `README.md` for the package's conventions (this repo has no `CLAUDE.md`).

Read these files before writing anything:
- `http_pprof-gated.go` — `IsLoopbackListen`, `registerPprofPaths`, `RegisterPprofIfLoopback`, `RegisterPprofWithAuth` and `NewPprofAuthHandler`. The new handler is the sibling of `NewPprofAuthHandler` and must use the same `registerPprofPaths` seam.
- `http_pprof-gated_test.go` — the Ginkgo/Gomega style, the `httptest.NewRecorder` request construction, and the path-set table the new tests extend.
- `docs/prd/2026-12-04-gated-pprof-registration.md` — extend it; it already records the two existing forms and the gorilla-only Non-Goal.
- `docs/dod.md` — the Definition of Done this prompt is judged against.

Coding-plugin docs available in the container under `/home/node/.claude/plugins/marketplaces/coding/docs/` — read `go-glog-guide.md` (log levels) and `go-testing-guide.md` (Ginkgo table tests).
</context>

<requirements>
1. In `http_pprof-gated.go`, add the per-request handler:
   ```go
   // NewPprofLoopbackHandler wraps next so a request whose connection remote
   // address is not loopback is answered 404 before next runs.
   func NewPprofLoopbackHandler(next http.Handler) http.Handler
   ```
   - Resolve the caller with `net.SplitHostPort(r.RemoteAddr)` and `net.ParseIP`; if `SplitHostPort` fails, fall back to `net.ParseIP(r.RemoteAddr)` as a whole. An unparseable address is **not** loopback.
   - Loopback → call `next`. Not loopback → `http.NotFound(w, r)` and return. `404`, not `403`: the endpoint should not advertise that it exists.
   - Read `r.RemoteAddr` **only**. Do not consult `X-Forwarded-For`, `X-Real-IP` or any other header — a forwarded header is attacker-controlled, and honouring it would let a remote caller claim to be local. Say so in the doc comment.

2. Add the registration helper:
   ```go
   // RegisterPprofIfLoopbackRequest mounts the pprof endpoints on router and
   // answers 404 to every request that does not come from a loopback address.
   // Use it for a server that binds all interfaces and cannot be rebound.
   func RegisterPprofIfLoopbackRequest(router *mux.Router) bool
   ```
   - Nil `router` → one `glog.Warningf`, return `false`, no panic.
   - Otherwise log one `glog.Infof` stating that the endpoints are mounted with a per-request loopback check, mount all five paths through `registerPprofPaths` with a closure over `NewPprofLoopbackHandler`, and return `true`.
   - Reuse `registerPprofPaths`; do not restate the five paths.

3. Add `IsLoopbackAddr(addr string) bool` to `http_pprof-gated.go` and use it from `NewPprofLoopbackHandler`, so the parse-and-classify logic exists once:
   - `net.SplitHostPort` succeeds → parse the host and return `ip.IsLoopback()`.
   - `SplitHostPort` fails → `net.ParseIP` the whole string and return `ip.IsLoopback()`.
   - Unparseable either way → `false`.
   Keep `IsLoopbackListen` as it is; it is a different question (what the server binds, not who is calling) and must keep resolving names.

4. Extend `http_pprof-gated_test.go`:
   - `IsLoopbackAddr` table: `"127.0.0.1:54321"` → true, `"[::1]:54321"` → true, `"192.168.178.30:54321"` → false, `"10.0.0.1:1"` → false, `"127.0.0.1"` → true, `"not-an-address"` → false, `""` → false.
   - `NewPprofLoopbackHandler` with `RemoteAddr` `127.0.0.1:54321` → `next` runs, response 200.
   - `NewPprofLoopbackHandler` with `RemoteAddr` `192.168.178.30:54321` → 404, and `next` does **not** run (assert with a call counter).
   - `NewPprofLoopbackHandler` with `RemoteAddr` `192.168.178.30:54321` **and** `X-Forwarded-For: 127.0.0.1` → still 404. This is the test that proves the gate ignores forwarded headers; without it a future change that "helpfully" honours the header passes every other case.
   - `RegisterPprofIfLoopbackRequest(nil)` returns `false` without panicking.
   - A path-set test over all five paths (`/debug/pprof/`, `/debug/pprof/cmdline`, `/debug/pprof/profile?seconds=1`, `/debug/pprof/symbol`, `/debug/pprof/trace?seconds=1`) with a loopback `RemoteAddr`: every path answers something other than 404. With a remote `RemoteAddr`: every path answers exactly 404. Both directions over all five, so a helper that gates only the index cannot pass.
   Use `httptest.NewRequest` and set `req.RemoteAddr` explicitly; do not bind a socket.

5. Update `docs/prd/2026-12-04-gated-pprof-registration.md` with the third form, stating when each of the three applies: bind-time gate for a loopback-bound admin server, per-request gate for a server bound to all interfaces, bearer gate for remote access with a credential. Record why the per-request gate ignores forwarded headers.

6. Extend the `### Profiling Support` section in `README.md` with one line for `RegisterPprofIfLoopbackRequest`, matching the existing lines' shape.

7. Add a `## Unreleased` bullet to `CHANGELOG.md` with a `- feat:` prefix. If an `## Unreleased` section already exists, append to it; do not create a second one — assert with `grep -c '^## Unreleased$' CHANGELOG.md` that the count is `1`.

8. Run `make precommit` and confirm it passes; walk each numbered requirement against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass unchanged.
- Do not change `RegisterPprof`, `RegisterPprofIfLoopback`, `RegisterPprofWithAuth`, `NewPprofAuthHandler` or `IsLoopbackListen` behaviour; this is additive.
- All paths are repo-relative; no absolute or home-relative paths.
- Use Ginkgo/Gomega; `package http_test`.
- Do not add a `//nolint` without an explanation on the same line.
- Do not run `go mod vendor`.
</constraints>

<verification>
Run `make precommit` — must pass.
</verification>
