## ADDED Requirements

### Requirement: Benchmark for request body validation
The test suite SHALL include a `BenchmarkValidateBody` function that measures the performance of `validateBody` against a compiled schema. The benchmark SHALL use a realistic JSON body (object with multiple typed fields) and a schema requiring those fields.

#### Scenario: BenchmarkValidateBody runs without errors
- **WHEN** `go test -bench=BenchmarkValidateBody` is executed
- **THEN** the benchmark SHALL complete successfully and report ns/op and allocations

### Requirement: Benchmark for cache hit path
The test suite SHALL include a `BenchmarkCacheGetOrFetch_Hit` function that measures the performance of `SchemaCache.GetOrFetch` when the schema is already cached (cache hit, no HTTP request).

#### Scenario: BenchmarkCacheGetOrFetch_Hit runs without errors
- **WHEN** `go test -bench=BenchmarkCacheGetOrFetch_Hit` is executed
- **THEN** the benchmark SHALL complete successfully and report ns/op and allocations

### Requirement: Race detector passes
All tests SHALL pass when run with the `-race` flag. No data races SHALL exist in the cache, fetcher, or validator code paths.

#### Scenario: Race-free concurrent cache access
- **WHEN** `go test -race ./...` is executed
- **THEN** all tests SHALL pass with no race conditions detected
