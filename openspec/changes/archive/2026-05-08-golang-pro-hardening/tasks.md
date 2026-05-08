## 1. Bug Fixes

- [x] 1.1 Fix `resolveTemplate` — remove the `strings.ToUpper(key[:1]) + key[1:]` normalization in `main.go:154` so placeholder keys are matched exactly against the params map
- [x] 1.2 Fix nil logger — add a no-op `logging.Logger` implementation and initialize the package-level `logger` variable to it in `main.go` so `modifierFactory` works without `RegisterLogger`
- [x] 1.3 Run `go test ./...` and confirm all existing tests pass

## 2. Context Propagation

- [x] 2.1 Update `fetchAndCompileSchema` signature to accept `context.Context` as first argument; replace `http.NewRequest` with `http.NewRequestWithContext`
- [x] 2.2 Update `SchemaCache.GetOrFetch` signature to accept `context.Context` as first argument; pass it through to `fetchAndCompileSchema`
- [x] 2.3 Define the optional `ContextAware` interface in `main.go` and extract context from the request input in the modifier closure (fallback to `context.Background()`)
- [x] 2.4 Update all callers and tests to pass `context.Background()` where needed; verify with `go test ./...`

## 3. Benchmarks

- [x] 3.1 Add `BenchmarkValidateBody` to `validator_test.go` — measure `validateBody` with a multi-field schema and realistic JSON payload
- [x] 3.2 Add `BenchmarkCacheGetOrFetch_Hit` to `cache_test.go` — measure the cache-hit path of `GetOrFetch` (no HTTP request)
- [x] 3.3 Run `go test -bench=. -benchmem ./...` and confirm benchmarks report results

## 4. Race Detection Verification

- [x] 4.1 Run `go test -race ./...` and confirm no data races are detected
