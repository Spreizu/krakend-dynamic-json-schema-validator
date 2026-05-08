## 1. Project Setup

- [x] 1.1 Initialize Go module (`go mod init`) with Go 1.25.9, add `santhosh-tekuri/jsonschema/v6` and `github.com/luraproject/lura/v2` dependencies
- [x] 1.2 Create `main.go` with `ModifierRegisterer` and basic `registerer` type implementing the lura plugin `Registerer` interface
- [x] 1.3 Define duck-typed `RequestWrapper` interface locally in `main.go` (matching lura's interface: `Params()`, `Body()`, `Headers()`, `Method()`, `URL()`, `Query()`, `Path()`)

## 2. Configuration and Modifier Factory

- [x] 2.1 Define config struct with `SchemaURLTemplate` (string, required) and `CacheTTL` (duration, default 5m) fields
- [x] 2.2 Implement config parsing from the `map[string]interface{}` passed to the modifier factory, extracting the plugin's config from under the `dynamic-json-schema-validator` key
- [x] 2.3 Implement modifier factory that parses config and returns a modifier function; return error if `schema_url_template` is missing
- [x] 2.4 Register the modifier factory in `RegisterModifiers` with name `dynamic-json-schema-validator`, `appliesToRequest=true`, `appliesToResponse=false`

## 3. Schema Cache

- [x] 3.1 Implement `SchemaCache` struct with `sync.RWMutex`, map of full URL to `cacheEntry` (compiled schema, ETag, expiry time)
- [x] 3.2 Implement `Get(url string)` method — returns cached compiled schema if present and not expired, triggers removal of expired entries
- [x] 3.3 Implement `Put(url string, schema *jsonschema.Schema, etag string, ttl time.Duration)` method
- [x] 3.4 Implement `GetExpired(url string)` method — returns expired entry's ETag (for conditional revalidation) or empty string if not present
- [x] 3.5 Add singleflight protection so concurrent requests for the same uncached URL only trigger one HTTP fetch

## 4. Schema Fetcher

- [x] 4.1 Implement template resolution — replace `{param}` placeholders in `schema_url_template` with values from `RequestWrapper.Params()`, return error on missing params
- [x] 4.2 Implement HTTP schema fetcher — construct full URL from backend host + resolved path, send GET, handle non-200 responses as errors
- [x] 4.3 Implement conditional fetch — on revalidation, include `If-None-Match` header with cached ETag; handle 304 (extend TTL, keep schema) and 200 (replace entry) responses
- [x] 4.4 Compile fetched schema using `jsonschema.NewCompiler()` with `AddResource()` and `Compile()`

## 5. Request Body Validation

- [x] 5.1 Read `Body()` from `RequestWrapper`, buffer it to `[]byte`, unmarshal as `interface{}`
- [x] 5.2 Validate unmarshalled data against compiled schema using `schema.Validate()`
- [x] 5.3 On validation failure, extract field-level details from `jsonschema.ValidationError` and format as structured error
- [x] 5.4 On validation success, restore body as new `io.ReadCloser` from buffered bytes and return modified request wrapper
- [x] 5.5 Handle edge case of empty/nil body

## 6. Modifier Integration

- [x] 6.1 Wire modifier factory to: resolve template → check cache or fetch → validate body → return or error
- [x] 6.2 Implement error return that causes KrakenD to respond with HTTP 400 and validation error details
- [x] 6.3 Add optional `LoggerRegisterer` implementation for structured logging (schema fetch events, cache hits/misses, validation failures)

## 7. Build and Verification

- [x] 7.1 Verify `.so` plugin builds with `go build -buildmode=plugin` using Go 1.25.9
- [x] 7.2 Write unit tests for template resolution (single param, multiple params, missing param)
- [x] 7.3 Write unit tests for cache behavior (hit, miss, TTL expiry, ETag revalidation, concurrent access)
- [x] 7.4 Write unit tests for validation (valid body, invalid body with field errors, empty body)
- [x] 7.5 Write integration test with mock HTTP server serving schemas and validating end-to-end flow
