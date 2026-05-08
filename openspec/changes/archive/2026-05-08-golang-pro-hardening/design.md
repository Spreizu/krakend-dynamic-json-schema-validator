## Context

This is a KrakenD API Gateway plugin (`dynamic-json-schema-validator`) that validates request bodies against JSON schemas fetched from a backend. It uses a singleflight-backed cache with TTL and ETag revalidation. The current codebase has 3 failing tests, no performance benchmarks, no context propagation, and package-level mutable state.

The plugin runs as a `.so` loaded by KrakenD — the `modifierFactory` returns a `func(interface{}) (interface{}, error)` that the gateway calls per-request. This interface cannot change.

## Goals / Non-Goals

**Goals:**
- Fix all failing tests
- Add `context.Context` propagation so schema fetches can be cancelled when the originating request is cancelled
- Add benchmark coverage for the hot path
- Make package-level initialization safe

**Non-Goals:**
- Changing the KrakenD plugin interface signature
- Adding goroutine pools or channel-based concurrency (singleflight is sufficient)
- Adding pprof endpoints (the plugin doesn't control the HTTP server)
- Changing the cache eviction strategy
- Adding generics (no clear use case)

## Decisions

### 1. Context propagation via `http.NewRequestWithContext`

**Decision:** Thread `context.Context` through `GetOrFetch` → `fetchAndCompileSchema`, using `http.NewRequestWithContext` instead of `http.NewRequest`.

**Rationale:** The plugin receives requests in a gateway pipeline. If the downstream client disconnects, the gateway may cancel the context. Currently, a cancelled request still waits up to 30s for a schema fetch. Propagating context lets the HTTP client abort immediately.

**Alternative considered:** Keep fixed `http.Client.Timeout` and add context separately — rejected because it creates two independent cancellation mechanisms. Context subsumes timeout control.

### 2. Extract context from `RequestWrapper` via optional interface

**Decision:** Define an optional `ContextAware` interface (`Context() context.Context`). In `modifierFactory`, attempt the type assertion. If the input doesn't implement it, fall back to `context.Background()`.

**Rationale:** Lura's `proxy.Request` may not expose context through the `RequestWrapper` duck-type. Rather than coupling to lura internals, use an optional interface pattern — idiomatic Go.

### 3. `resolveTemplate` — preserve original key case

**Decision:** Remove the `strings.ToUpper(key[:1]) + key[1:]` normalization. Match placeholder keys exactly as written against the params map.

**Rationale:** The current normalization was presumably added to handle a specific KrakenD param naming convention, but it silently breaks when tests or configs use lowercase params. The caller controls both the template and the params — case sensitivity is their responsibility. This is the simpler, more predictable behavior.

**Alternative considered:** Case-insensitive lookup (iterate params trying both cases) — rejected as over-engineering and surprising.

### 4. Logger initialization — no-op default

**Decision:** Initialize `logger` to a silent no-op at package level rather than leaving it nil. Remove the need for nil checks.

**Rationale:** The `RegisterLogger` call is optional and may not happen in tests. A nil logger causes panics in `modifierFactory`. A no-op default eliminates the class of nil-pointer bugs entirely.

**Alternative considered:** `sync.Once` for lazy init — rejected because it adds complexity for no benefit. A no-op logger is zero-cost.

### 5. Benchmark scope

**Decision:** Add benchmarks for `validateBody` and `SchemaCache.GetOrFetch` (cache hit path). Do not benchmark `fetchAndCompileSchema` (dominated by network I/O, not interesting for a Go benchmark).

**Rationale:** These two functions are the hot path. `validateBody` exercises JSON parsing + schema validation. `GetOrFetch` (hit path) exercises the RWMutex + map lookup. These are the only CPU-bound operations in the request path.

## Risks / Trade-offs

- [Context extraction may return `context.Background()` for unmodified lura versions] → Acceptable: behavior is identical to current (no timeout/cancellation), just explicitly documented.
- [Removing key normalization may break existing configs that rely on it] → Low risk: the normalization was a hidden behavior, not documented. Configs using matching case will work identically.
- [Signature changes to `fetchAndCompileSchema` and `GetOrFetch`] → Internal functions only; no public API change. All callers are within the package.
