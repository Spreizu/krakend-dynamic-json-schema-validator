## Why

The codebase has 3 failing tests, no performance benchmarks, no context propagation through the fetch path, and package-level mutable state without safe initialization. These gaps undermine correctness guarantees, observability, and the ability to cancel in-flight schema fetches when requests are abandoned.

## What Changes

- Fix `resolveTemplate` key normalization: the function uppercases the first character of placeholder keys but test params use lowercase, causing 2 test failures
- Fix nil `logger` panic in integration tests by providing a no-op logger or test-aware initialization
- Add `context.Context` propagation through `fetchAndCompileSchema` so HTTP requests respect request cancellation and timeouts
- Add `sync.Once` or constructor-based initialization for the package-level `logger` and `defaultHTTPClient` variables
- Add `Benchmark*` functions for the hot-path operations (`validateBody`, `SchemaCache.GetOrFetch`)
- Add a `-race` flag recommendation to CI/test workflow

## Capabilities

### New Capabilities
- `context-aware-fetching`: HTTP schema fetches SHALL accept and propagate a `context.Context` for cancellation and timeout control, replacing the fixed `http.Client.Timeout`
- `performance-benchmarks`: The test suite SHALL include `Benchmark*` functions covering validation and cache operations to catch performance regressions

### Modified Capabilities
- `dynamic-schema-fetching`: `fetchAndCompileSchema` and `GetOrFetch` signatures change to accept `context.Context`; `resolveTemplate` key lookup behavior changes to match params case-insensitively or respect original case

## Impact

- `fetcher.go`: signature change to accept `context.Context`
- `cache.go`: `GetOrFetch` signature change to accept and propagate `context.Context`
- `main.go`: `modifierFactory` updated to pass context; `resolveTemplate` key matching fixed; logger initialization made safe
- `*_test.go`: all test files updated for new signatures; integration test nil-logger fix; new benchmark files added
- No breaking API changes to the KrakenD plugin interface (the modifier signature `func(interface{}) (interface{}, error)` is unchanged)
