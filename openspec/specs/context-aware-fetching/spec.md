## ADDED Requirements

### Requirement: Context propagation through schema fetch
`fetchAndCompileSchema` SHALL accept a `context.Context` as its first argument and use `http.NewRequestWithContext` to create the HTTP request. If the context is cancelled before the response is received, the function SHALL return an error wrapping the context's error.

#### Scenario: Context cancellation aborts fetch
- **WHEN** `fetchAndCompileSchema` is called with a context that is cancelled before the HTTP response arrives
- **THEN** the function SHALL return an error that wraps `context.Canceled` or `context.DeadlineExceeded`

#### Scenario: Normal fetch with background context
- **WHEN** `fetchAndCompileSchema` is called with `context.Background()`
- **THEN** the function SHALL behave identically to the current implementation (fetch, compile, return schema)

### Requirement: Context propagation through cache GetOrFetch
`SchemaCache.GetOrFetch` SHALL accept a `context.Context` as its first argument and pass it through to `fetchAndCompileSchema`. The context SHALL be respected during the singleflight deduplication — if one caller's context is cancelled, other callers waiting on the same singleflight key SHALL still receive the result.

#### Scenario: GetOrFetch propagates context to fetcher
- **WHEN** `GetOrFetch` is called with a context that has a deadline
- **THEN** the underlying HTTP request SHALL respect that deadline

#### Scenario: Singleflight coalescing still works with context
- **WHEN** two concurrent `GetOrFetch` calls use different contexts for the same URL
- **THEN** only one HTTP fetch SHALL occur and both callers SHALL receive the result

### Requirement: Optional context extraction from request
The `modifierFactory` closure SHALL attempt to extract a `context.Context` from the input via an optional `ContextAware` interface. If the input does not implement this interface, the modifier SHALL use `context.Background()`.

#### Scenario: Request implements ContextAware
- **WHEN** the input to the modifier implements `interface { Context() context.Context }`
- **THEN** the modifier SHALL use the returned context for schema fetching

#### Scenario: Request does not implement ContextAware
- **WHEN** the input to the modifier does not implement the ContextAware interface
- **THEN** the modifier SHALL use `context.Background()` for schema fetching
