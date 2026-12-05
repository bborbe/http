---
status: completed
summary: Whitespace-only bearer tokens now mount nothing, tokens are trimmed before comparison, and the per-request loopback helpers document the same-host proxy caveat; tests, README and CHANGELOG updated.
execution_id: http-pprof-exec-011-pprof-harden-gate
dark-factory-version: v0.201.0
created: "2026-12-05T10:14:11Z"
queued: "2026-12-05T10:14:11Z"
started: "2026-12-05T10:14:49Z"
completed: "2026-12-05T10:19:12Z"
---

# Harden the pprof gate token and document the proxy caveat

<summary>
- The bearer gate rejects a token that is only whitespace, not just an empty string
- The token is trimmed before use, so a secret read from a file with a trailing newline still matches the header a client sends
- The per-request loopback helper states in its doc comment that a loopback-originating proxy would defeat it, and points at the bearer helper for that case
- Tests cover the whitespace-only token and a token carrying a trailing newline
- The existing helpers' behaviour is otherwise unchanged
</summary>

<objective>
Close two review findings on the gated pprof registration before the branch merges. A token of `"  "` or `"\n"` — what a secret file routinely yields — currently mounts the surface and sets the expected header to `Bearer \n`, which is a gate nobody can pass and a surface that looks configured. And the per-request loopback helper's doc comment does not warn that a same-host reverse proxy, sidecar or port-forward connects from `127.0.0.1`, so every external request would pass the gate; a reader must be told that and pointed at the bearer helper instead.
</objective>

<context>
Read these files before writing anything:
- `http_pprof-gated.go` — `RegisterPprofWithAuth`, `NewPprofAuthHandler`, `RegisterPprofIfLoopbackRequest`, `NewPprofLoopbackHandler` and `IsLoopbackAddr`.
- `http_pprof-gated_test.go` — the Ginkgo/Gomega style and the existing auth tests to extend.
- `README.md` § `### Profiling Support` — the lines describing each helper.
- `docs/dod.md` — the Definition of Done this prompt is judged against.
</context>

<requirements>
1. In `RegisterPprofWithAuth`, treat a whitespace-only token as no token: replace the `token == ""` check with `strings.TrimSpace(token) == ""`, keeping the same warning and the `false` return. Add `strings` to the imports.

2. In `RegisterPprofWithAuth`, pass the **trimmed** token to the wrapping closure, so a token read from a file with a trailing newline matches the `Bearer <token>` header a client sends. Trim once, before building the closure.

3. In `NewPprofAuthHandler`, compare the presented token against the same trimmed value the caller supplied. If the handler receives a token with surrounding whitespace, trim it once at entry rather than per request inside the comparison.

4. Extend the doc comment of `RegisterPprofIfLoopbackRequest` and `NewPprofLoopbackHandler` with the caveat: a reverse proxy, sidecar or port-forward running on the same host connects from a loopback address, so every request it forwards passes this gate — the helper is safe only when nothing loopback-originating fronts the server. Point at `RegisterPprofWithAuth` for that case. Two or three sentences; do not restate the mechanism.

5. Extend `http_pprof-gated_test.go`:
   - `RegisterPprofWithAuth(router, "   ")` returns `false` and `/debug/pprof/` answers 404.
   - `RegisterPprofWithAuth(router, "\n")` returns `false` and `/debug/pprof/` answers 404.
   - `RegisterPprofWithAuth(router, "s3cret\n")` returns `true`, and a request with `Authorization: Bearer s3cret` answers 200 — the trailing newline must not reach the comparison.
   - Keep every existing auth test passing unchanged.

6. Add one sentence to the `### Profiling Support` entry for the per-request helper in `README.md` naming the loopback-proxy caveat and the bearer helper as the alternative.

7. Add a `- fix:` bullet to the existing `## Unreleased` section of `CHANGELOG.md`. Assert with `grep -c '^## Unreleased$' CHANGELOG.md` that the count stays `1`.

8. Run `make precommit` and confirm it passes; walk each numbered requirement against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass unchanged.
- Do not change `RegisterPprof`, `RegisterPprofIfLoopback`, `IsLoopbackListen` or `IsLoopbackAddr` behaviour.
- All paths are repo-relative; no absolute or home-relative paths.
- Use Ginkgo/Gomega; `package http_test`.
- Do not add a `//nolint` without an explanation on the same line.
- Do not run `go mod vendor`.
</constraints>

<verification>
Run `make precommit` — must pass.
</verification>
