# Changelog

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## Unreleased

- chore: update github.com/bborbe/errors to v1.7.5, github.com/bborbe/kv to v1.21.35, github.com/bborbe/log to v1.7.13, github.com/bborbe/math to v1.4.24, github.com/bborbe/run to v1.13.3, github.com/bborbe/sentry to v1.11.5, github.com/bborbe/time to v1.27.33, github.com/getsentry/sentry-go to v0.50.1, github.com/onsi/ginkgo/v2 to v2.41.1, github.com/onsi/gomega to v1.47.7

## v1.29.3

- docs: use the new vault and code paths in the JSON error handler PRD

## v1.29.2

- chore: update go module dependencies

## v1.29.1

- chore: update Go to 1.27.5 and github.com/bborbe/errors to v1.7.2, github.com/bborbe/kv to v1.21.32, github.com/bborbe/log to v1.7.11, github.com/bborbe/run to v1.13.1, github.com/bborbe/sentry to v1.11.2, github.com/bborbe/time to v1.27.31, github.com/onsi/ginkgo/v2 to v2.36.0, github.com/onsi/gomega to v1.45.0

## v1.29.0

- feat: add `RegisterPprofIfLoopback` and `RegisterPprofWithAuth`, which mount the pprof endpoints only on a loopback listen or behind an `Authorization: Bearer` gate, and share the five route paths with `RegisterPprof`
- feat: add `RegisterPprofIfLoopbackRequest` and `NewPprofLoopbackHandler`, which mount the pprof endpoints on a server bound to all interfaces and answer 404 to every request whose connection remote address is not loopback, ignoring forwarded headers
- fix: treat a whitespace-only token as no token in `RegisterPprofWithAuth` and trim the token before comparing, so a secret read with a trailing newline still matches its bearer header; document the loopback-proxy caveat on the per-request helpers

## v1.28.3

- chore: update github.com/bborbe/math to v1.4.22, github.com/onsi/ginkgo/v2 to v2.35.0

## v1.28.2

- chore: update github.com/bborbe/errors to v1.7.1, github.com/bborbe/kv to v1.21.31, github.com/bborbe/log to v1.7.10, github.com/bborbe/math to v1.4.21, github.com/bborbe/run to v1.13.0, github.com/bborbe/sentry to v1.11.1, github.com/bborbe/time to v1.27.30

## v1.28.1

- fix: classify a 429 with positive `X-RateLimit-Remaining` and no `Retry-After` as `secondary` instead of `unclassified` in `ClassifyRateLimitResponse`
- refactor: parse `X-RateLimit-Remaining` once in `ClassifyRateLimitResponse` so the primary and secondary branches cannot drift

## v1.28.0

- feat: add `NewRoundTripperLimitConcurrency`, an opt-in RoundTripper that bounds the number of in-flight requests, waits for a free slot, honours context cancellation while waiting, and logs the effective `inflight_bound` once at construction
- feat: add `MaxWait` to `RetryBackoffOptions` so a rate-limit retry whose wait exceeds five minutes is deferred with a `retry deferred` log line instead of slept; an existing caller now receives the 403/429 response promptly instead of blocking for hours

## v1.27.0

- feat: add `NewRoundTripperRetryWithBackoff`, a rate-limit-aware retry RoundTripper that honours `Retry-After` and `X-RateLimit-Reset` for GitHub hosts, logs one line per retry, and returns the last response once attempts are exhausted

## v1.26.35

- chore: remove 20 stale vulnerability ignore IDs
- ci: install Trivy from a pinned, checksum-verified release tarball so the test job stops failing on the removed `apt-key` helper

## v1.26.34

- chore: update Go to 1.27.4 and github.com/bborbe/errors to v1.6.6, github.com/bborbe/kv to v1.21.29, github.com/bborbe/log to v1.7.8, github.com/bborbe/math to v1.4.20, github.com/bborbe/run to v1.11.11, github.com/bborbe/sentry to v1.10.7, github.com/bborbe/time to v1.27.28, github.com/onsi/ginkgo/v2 to v2.34.0

## v1.26.33

- chore: restate the do-not-merge contract in the gate workflow

## v1.26.32

- chore: update github.com/bborbe/errors to v1.6.5, github.com/bborbe/math to v1.4.16, github.com/bborbe/run to v1.11.5, github.com/bborbe/sentry to v1.10.6

## v1.26.31

- chore: update Go to 1.27.3 and github.com/bborbe/kv to v1.21.19, github.com/bborbe/log to v1.7.5, github.com/bborbe/math to v1.4.15, github.com/bborbe/sentry to v1.10.5, github.com/bborbe/time to v1.27.18

## v1.26.30

- chore: update github.com/bborbe/kv to v1.21.18, github.com/bborbe/log to v1.7.4, github.com/bborbe/math to v1.4.14, github.com/bborbe/run to v1.11.2, github.com/bborbe/sentry to v1.10.4

## v1.26.29

- fix: bump `osv-scanner` to v2.6.0 so the Linux vulnerability gates stop failing. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib, so a repo on the old pin passes locally on darwin and fails only in Linux CI. Where `golang.org/x/net` is older than v0.60.0 it is raised to v0.60.0, clearing `GO-2026-6603/6610/6611/6612/6617`, which fail both `vulncheck` and `trivy`.
## v1.26.28

- chore: update go module dependencies

## v1.26.27

- fix: Fix path traversal in FileServer: re-root the requested name with path.Clean after prefix stripping
- fix: Return 404 for non-NotExist open errors instead of falling through to the default file
- test: Add FileServer tests covering traversal and default-file fallback
- chore: Update dependencies, Go 1.27.2 and golangci-lint v2.14.0

## v1.26.26

- chore: update Go to 1.27.1 and github.com/bborbe/errors to v1.6.0, github.com/bborbe/kv to v1.21.13, github.com/bborbe/math to v1.4.8, github.com/bborbe/run to v1.10.2, github.com/bborbe/sentry to v1.10.1, github.com/bborbe/time to v1.27.13, github.com/getsentry/sentry-go to v0.49.0, github.com/onsi/gomega to v1.43.0

## v1.26.25

- chore: update Go to 1.27.0 and github.com/bborbe/errors to v1.5.21, github.com/bborbe/kv to v1.21.11, github.com/bborbe/log to v1.6.25, github.com/bborbe/math to v1.4.7, github.com/bborbe/run to v1.9.37, github.com/bborbe/sentry to v1.9.27, github.com/bborbe/time to v1.27.10

## v1.26.24

- exclude no-fix docker/containerd advisories GO-2026-4883/4887 (v1 import path unmaintained — see VULNCHECK_IGNORE in Makefile)

## v1.26.23

- chore: Ensure Go 1.27 tooling compatibility — run `gofmt -w` last in the `format` target (after golines) and bump golangci-lint to v2.13.1 + errcheck to v1.20.0 in `tools.env`

## v1.26.22

- chore: bump `github.com/bborbe/run` v1.9.34 -> v1.9.35

## v1.26.21

- update Go to 1.26.6 and update dependencies

## v1.26.20

- fix: `NewRoundTripperLog` measured request duration with `time.Since(now)` while starting the timer with `libtime.Now()`. Against a frozen clock those are two different clocks, so the logged duration was computed from a mixed pair. Now `libtime.Now().Sub(now)`.
- test: add `http_roundtripper-log_test.go`, swapping the package-level `libtime.Now` var for a fake clock and asserting it is called twice per request. A real-time test cannot distinguish the two clock sources, which is why the mixed-clock bug went unnoticed; this fails against the previous implementation on both the success and error paths.

## v1.26.19

- update Go to 1.26.5 and update dependencies

## v1.26.18

- fix: Bump `golang.org/x/text` to v0.39.0 (CVE-2026-56852)

## v1.26.17

- bump go toolchain to 1.26.5
- update bborbe/errors, kv, log, math, sentry, time deps
- update indirect deps: collection, parse, validation

## v1.26.16

- Bump bborbe/kv to v1.21.4
- Bump bborbe/log to v1.6.15
- Bump bborbe/run to v1.9.30
- Bump bborbe/sentry to v1.9.20

## v1.26.15

- Bump bborbe/errors to v1.5.15
- Bump bborbe/math to v1.3.12
- Bump bborbe/run to v1.9.29
- Bump bborbe/time to v1.27.3
- Bump indirect deps: collection, parse, validation

## v1.26.14

- bump dependencies: bborbe/kv v1.21.2, sentry-go v0.47.0, ginkgo v2.32.0, gomega v1.42.1, golang.org/x/*

## v1.26.13

- bump bborbe/* deps (kv, log, math, run, sentry, time, parse, validation)
- bump golang.org/x/net, x/sys, x/text for vuln fixes
- bump ginkgo/gomega test deps
- drop standalone errcheck/gosec; move config into golangci.yml
- add .maintainer.yaml; set autoRelease=false in dark-factory

## v1.26.12

- Bump bborbe/* deps: errors, kv, log, math, run, sentry, time
- Bump getsentry/sentry-go v0.46.1 → v0.46.2
- Bump Go 1.26.2 → 1.26.3
- Clean up indirect deps in go.mod

## v1.26.11

- chore: migrate to tools.env + Makefile @version pattern; remove tools.go and replace block; drop stale CVE suppressions; update go-git to v5.18.0 to fix GHSA-3xc5-wrhm-f963; add GODEBUG=gotypesalias=1 to errcheck invocation for generic type alias compatibility

## v1.26.10

- update go to 1.26.2
- update bborbe/* dependencies (errors, kv, log, math, run, sentry, time, collection, parse, validation)
- update golangci-lint v2.11.4, osv-scanner v2.3.5, counterfeiter v6.12.2
- update golang.org/x/sys and other indirect deps
- add vulnerability ignores for bbolt and aws-sdk-go-v2

## v1.26.9

- update dependencies (docker, containerd, moby, otel, go-git, etc.)
- add replace directives for charmbracelet, go-header, opencontainers

## v1.26.8

- update bborbe/* dependencies (errors, kv, log, math, run, sentry, time)
- update shoenig/go-modtool to v0.6.0
- update go.yaml.in/yaml/v3 to v3.0.4
- remove k8s replace/exclude workarounds from go.mod

## v1.26.7

- standardize Makefile: add mocks mkdir, reorder lint, multiline trivy, add .PHONY declarations

## v1.26.6

- chore: verify project health — all tests pass, linting and precommit checks succeed

## v1.26.5

- upgrade golangci-lint from v1 to v2
- add trivy ghcr.io db-repository
- update bborbe deps (errors, kv, log, math, run, sentry, time)

## v1.26.4

- go mod update

## v1.26.3

- Update Go to 1.26.0

## v1.26.2

- Update Go to 1.25.7
- Update dependencies (errors, kv, log, math, sentry, time)
- Update test dependencies (ginkgo, gomega)
- Update tooling dependencies (osv-scanner, golangci-lint)

## v1.26.1

- Update Go to 1.25.5
- Update golang.org/x/crypto to v0.47.0
- Update dependencies

## v1.26.0
- Enhance ErrorDetails.Details to support any JSON-serializable values (arrays, nested objects)
- Change Details field type from map[string]string to map[string]any for flexibility
- Update CheckResponseIsSuccessful to use map[string]any with native types instead of string conversion
- Update all tests to use map[string]any type
- Update dependency github.com/bborbe/errors to v1.5.0
- Update dependencies: log v1.6.0, math v1.3.0, run v1.9.0, sentry v1.9.1, time v1.21.0
- Update test dependencies: ginkgo v2.27.3, gomega v1.38.3
- Update transitive dependencies for improved compatibility

## v1.25.0

- update go and deps

## v1.24.0
- Add standardized JSON error response handlers (NewJSONErrorHandler, NewJSONUpdateErrorHandler, NewJSONViewErrorHandler)
- Add ErrorResponse and ErrorDetails types for structured error responses with code, message, and optional details
- Add ErrorWithCode interface and standard error codes (VALIDATION_ERROR, NOT_FOUND, UNAUTHORIZED, FORBIDDEN, INTERNAL_ERROR)
- Add WrapWithCode and WrapWithDetails helper functions for creating typed errors
- Add comprehensive unit tests for JSON error handlers and error response types
- Add PRD documentation structure in docs/prd/ following industry standards (Go proposals, Kubernetes KEPs)
- Update README with JSON error handler usage examples and migration guide
- Integrate with existing github.com/bborbe/errors.HasData interface for structured error details
- Maintain backward compatibility - new handlers alongside existing NewErrorHandler

## v1.23.0
- Add CreateRoundTripper function with functional options pattern for flexible RoundTripper configuration
- Implement RoundTripperOptions struct and RoundTripperOption type following Go best practices
- Add comprehensive option functions: WithTLSConfig, WithTLSFiles, WithRetry, WithLogging, WithTimeouts, WithProxy, and transport configuration options
- Refactor CreateDefaultRoundTripper to use new CreateRoundTripper internally, eliminating code duplication
- Add 15+ comprehensive tests covering all option functions, edge cases, and backward compatibility
- Improve test coverage from 55.2% to 58.3%
- Maintain backward compatibility for existing CreateDefaultRoundTripper and CreateDefaultRoundTripperTLS APIs

## v1.22.0
- Add NewMemoryProfileDownloadHandler for streaming memory profiles directly to HTTP response
- Enhance NewMemoryProfileHandler with proper error wrapping, defer Close, and user feedback via WriteAndGlog
- Fix error wrapping: replace errors.Wrapf with errors.Wrap where no format arguments used (3 locations in memory profile handler)
- Add comprehensive GoDoc documentation for memory profile handlers
- Stream memory profiles without buffering to avoid additional memory pressure on struggling services
- Update Go version from 1.25.3 to 1.25.4
- Update dependencies: github.com/bborbe/run v1.8.2, github.com/getsentry/sentry-go v0.37.0, github.com/shoenig/go-modtool v0.5.0
- Update security dependencies: github.com/containerd/containerd v1.7.29, github.com/opencontainers/selinux v1.13.0
- Maintain test coverage at 55.2%

## v1.21.0
- Enhance dangerous handler with passphrase query parameter constant to avoid magic strings
- Improve dangerous handler logging to show complete copy-pasteable URLs with smart separator detection
- Clean URLs by removing existing passphrase parameters before logging to prevent duplication
- Change getCurrentPassphrase to accept *url.URL for better type safety
- Add comprehensive golangci-lint configuration with 15+ new linters (SRP, maintainability, readability, safety)
- Fix all forcetypeassert issues with proper type assertion checks (3 locations)
- Reduce cognitive complexity in retryRoundTripper.RoundTrip from 32 to 20 by extracting 8 helper methods
- Rename errorWithStatusCode to statusCodeError for proper Go error naming conventions
- Add nolint directives for deprecated backward-compatibility aliases
- Increase test coverage from 54.8% to 56.0%
- Configure linting thresholds: funlen(80/50), gocognit(20), nestif(4), maintidx(20)
- Add deprecated package rules for argument v1, golang.org/x/net/context, golint, ioutil

## v1.20.0
- Add NewDangerousHandlerWrapper for securing dangerous HTTP operations with passphrase protection
- Add NewDangerousHandlerWrapperWithCurrentDateTime for testable time-based security
- Implement two-factor authentication requiring both HTTP access and log access
- Use crypto/rand for cryptographically secure passphrase generation (12 bytes base64url encoded)
- Implement 5-minute passphrase expiry with automatic rotation
- Add comprehensive test suite with 19 tests covering security properties and edge cases
- Integrate with github.com/bborbe/time for dependency-injected time handling
- Provide clear, actionable error messages guiding operators through security workflow

## v1.19.0
- Fix critical context bug: replace context.Background() with context.WithoutCancel(ctx) in server shutdown to preserve trace context
- Add ErrNotFound sentinel error for 404 responses (exported for errors.Is comparisons)
- Add ErrTooManyRedirects sentinel error for redirect limit exceeded
- Fix error wrapping: replace errors.Wrapf with errors.Wrap where no format arguments used (15 locations)
- Add deprecation wrappers for Go naming conventions: Json→JSON, Http→HTTP, Tls→TLS
- Fix WithInsecureSkipVerify bug: now correctly returns builder instead of nil
- Fix redirect limit checking: use configured h.maxRedirect instead of hardcoded 10
- Enable golangci-lint in Makefile check target
- Add tests for ErrNotFound sentinel error wrapping
- Improve API consistency with proper error naming (ST1012 compliance)
- Maintain test coverage at 52.3%

## v1.18.0
- Update Go version from 1.25.2 to 1.25.3 (fixes OSV vulnerability GO-2025-4007)
- Add comprehensive timeout configuration to ServerOptions (ReadTimeout, WriteTimeout, IdleTimeout, ShutdownTimeout, MaxHeaderBytes)
- Fix critical security issue: set TLS MinVersion to TLS 1.2 in http_client-builder.go and http_roundtripper-default.go
- Fix Slowloris attack vulnerability: correctly use ReadHeaderTimeout in http_server.go
- Implement graceful shutdown with configurable timeout using separate context
- Refactor HTTP server creation with CreateHttpServer and CreateServerOptions helper functions
- Add comprehensive GoDoc documentation for ServerOptions struct
- Fix error handling: use errors.Wrap instead of errors.Wrapf when no format arguments needed
- Add security suppressions with justification for legitimate file operations (CA cert loading, file downloader)
- Pass all gosec security checks (0 issues, 2 documented suppressions)
- Increase test coverage from 38.1% to 39.7%
- Set production-ready default timeouts: ReadHeaderTimeout=10s, ReadTimeout=30s, WriteTimeout=30s, IdleTimeout=60s, ShutdownTimeout=5s, MaxHeaderBytes=1MB

## v1.17.0
- Add ValidateFilename function for secure filename validation
- Add SendJSONFileResponse for JSON file downloads with Content-Disposition header
- Implement comprehensive security checks to prevent header injection and path traversal attacks
- Add extensive test coverage for filename validation and file download functionality
- Increase test coverage from 33.8% to 38.1%

## v1.16.0
- Add SendJSONResponse helper function for writing JSON responses
- Add comprehensive test coverage for SendJSONResponse

## v1.15.2
- Update Go version from 1.25.1 to 1.25.2

## v1.15.1
- Update github.com/google/osv-scanner from v1.9.2 to v2.2.3
- Add support for .osv-scanner.toml configuration file in Makefile
- Update transitive dependencies

## v1.15.0
- Upgrade Go version from 1.24.5 to 1.25.1
- Add golangci-lint integration with .golangci.yml configuration
- Add security scanning tools: osv-scanner, gosec, and trivy
- Add golines for consistent line length formatting (max 100 chars)
- Update goimports-reviser to v3 with improved formatting
- Update multiple dependencies to latest versions
- Add Trivy installation to CI workflow
- Improve Makefile with additional quality checks and security tools
- Update import formatting across codebase

## v1.14.2

- Improve godoc for BuildRequest function to clarify parameters handling

## v1.14.1

- Add comprehensive package documentation with examples and usage guides
- Enhance README with detailed feature descriptions and code examples
- Add license headers to all Go source files
- Improve code documentation and formatting

## v1.14.0

- add NewBackgroundRunRequestHandler for background processing with request access

## v1.13.2

- add github workflow
- go mod update

## v1.13.1

- go mod update
- add tests

## v1.13.0

- add RoundTripperMetrics

## v1.12.0

- add GarbageCollectorHandler

## v1.11.1

- add RoundTripperFunc

## v1.11.0

- add http.Handler mock
- add Handler and HandlerFunc

## v1.10.3

- RoundTripperRetry retry http request on io.EOF error

## v1.10.2

- improve WithRedirects

## v1.10.1

- add WithRetry and WithoutRetry to HttpClientBuilder
- go mod update

## v1.10.0

- remove vendor
- go mod update

## v1.9.0

- allow define error code error use by ErrorHandler
- go mod update

## v1.8.1

- allow define skip statusCodes in RetryRoundTripper
- go mod update

## v1.8.0

- add UpdateErrorHandler
- add ViewErrorHandler
- add WithErrorTx
- add JsonHandler
- add JsonHandlerTx

## v1.7.1

- add missing license
- go mod update

## v1.7.0

- add CheckResponseIsSuccessful
- go mod update

## v1.6.0

- add file download handler
- add pprof handler

## v1.5.6

- skip error: http: TLS handshake error from

## v1.5.5

- allow HttpClientBuilder with client cert

## v1.5.4

- add CreateTlsClientConfig
- add CreateDefaultRoundTripperTls

## v1.5.3

- fix NewServerTLS

## v1.5.2

- add NewServerTLS
- go mod update

## v1.5.1

- add basic auth roundtripper

## v1.5.0

- add helper to register pprof handler

## v1.4.0

- add remove prefix roundTripper
- go mod update

## v1.3.0

- add proxy error handler sentry
- go mod update

## v1.2.0

- go mod update
- remove ratelimiter from default http client

## v1.1.0

- add HttpClientBuilder
- go mod update

## v1.0.0

- Initial Version
