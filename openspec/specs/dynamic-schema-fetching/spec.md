## ADDED Requirements

### Requirement: Schema URL template resolution
The plugin SHALL resolve the `schema_url_template` configuration value by replacing `{param}` placeholders with the corresponding values from `RequestWrapper.Params()`. Placeholder keys SHALL be matched exactly as written in the template against the params map keys, without case transformation.

#### Scenario: Template with single parameter
- **WHEN** `schema_url_template` is `/forms/{id}/schema` and request params contain `{"id": "42"}`
- **THEN** the resolved URL path SHALL be `/forms/42/schema`

#### Scenario: Template with multiple parameters
- **WHEN** `schema_url_template` is `/orgs/{org}/forms/{id}/schema` and request params contain `{"org": "acme", "id": "7"}`
- **THEN** the resolved URL path SHALL be `/orgs/acme/forms/7/schema`

#### Scenario: Missing parameter in template
- **WHEN** `schema_url_template` is `/forms/{id}/schema` and request params do not contain `id`
- **THEN** the plugin SHALL reject the request with an error indicating the missing parameter

#### Scenario: Parameter with mixed case
- **WHEN** `schema_url_template` is `/forms/{FormId}/schema` and request params contain `{"FormId": "42"}`
- **THEN** the resolved URL path SHALL be `/forms/42/schema`

### Requirement: Schema fetching from backend host
The plugin SHALL fetch schemas using an HTTP GET request to the resolved URL, using the host from the backend's `host` configuration. The full URL (scheme + host + resolved path) SHALL be used as the cache key.

#### Scenario: Successful schema fetch
- **WHEN** the backend host is `http://api.internal` and resolved path is `/forms/42/schema`
- **THEN** the plugin SHALL send `GET http://api.internal/forms/42/schema` and store the compiled schema with cache key `http://api.internal/forms/42/schema`

#### Scenario: Schema fetch failure
- **WHEN** the schema endpoint returns a non-200 status or the HTTP request fails (timeout, connection refused, DNS error)
- **THEN** the plugin SHALL reject the request with an error and SHALL NOT forward the request to the backend

### Requirement: TTL-based schema caching
The plugin SHALL cache compiled schemas keyed by full URL. Each cache entry SHALL have a configurable TTL (`cache_ttl`). Requests arriving before TTL expiry SHALL use the cached schema without network requests.

#### Scenario: Cache hit within TTL
- **WHEN** a schema for `http://api.internal/forms/42/schema` was fetched and cached 2 minutes ago with `cache_ttl` of `5m`
- **THEN** the plugin SHALL use the cached schema without making any HTTP request

#### Scenario: Cache miss
- **WHEN** no schema exists in cache for the resolved full URL
- **THEN** the plugin SHALL fetch the schema via HTTP, compile it, store it in cache with the current time as the entry timestamp, and use it for validation

#### Scenario: TTL expiry triggers revalidation
- **WHEN** a cached schema's TTL has expired
- **THEN** the plugin SHALL send a conditional HTTP GET with `If-None-Match: <cached-etag>` header

### Requirement: ETag-based conditional revalidation
When revalidating an expired cache entry, the plugin SHALL use the `ETag` header from the previous response. If the server returns 304 Not Modified, the plugin SHALL extend the TTL and keep the cached schema. If the server returns 200 OK, the plugin SHALL replace the cache entry with the new schema and ETag.

#### Scenario: Server returns 304 Not Modified
- **WHEN** TTL has expired and the schema endpoint responds with HTTP 304 to the conditional request
- **THEN** the plugin SHALL extend the TTL of the existing cache entry and use the cached compiled schema for validation

#### Scenario: Server returns 200 OK with updated schema
- **WHEN** TTL has expired and the schema endpoint responds with HTTP 200 and a new schema body
- **THEN** the plugin SHALL compile the new schema, replace the cache entry (new compiled schema, new ETag, new TTL start), and use the new schema for validation

#### Scenario: Server does not provide ETag
- **WHEN** the original schema response did not include an `ETag` header
- **THEN** on TTL expiry the plugin SHALL fetch the full schema without conditional headers and replace the cache entry

### Requirement: Thread-safe cache access
The schema cache SHALL be safe for concurrent access from multiple goroutines handling simultaneous requests.

#### Scenario: Concurrent requests for same schema
- **WHEN** multiple requests arrive simultaneously for the same schema URL and it is not cached
- **THEN** the plugin SHALL fetch and compile the schema once, and all concurrent requests SHALL wait for the result rather than triggering duplicate fetches

### Requirement: Expired entry cleanup
The cache SHALL remove expired entries lazily during cache access to prevent unbounded memory growth.

#### Scenario: Expired entry encountered during lookup
- **WHEN** a cache lookup finds an expired entry
- **THEN** the plugin SHALL remove the expired entry and proceed with revalidation before fulfilling the request

### Requirement: Safe logger initialization
The package-level `logger` variable SHALL be initialized to a no-op logger that silently discards all output. `RegisterLogger` MAY override it with a real logger. The `modifierFactory` SHALL function correctly even if `RegisterLogger` is never called.

#### Scenario: ModifierFactory works without RegisterLogger
- **WHEN** `modifierFactory` is called without a prior call to `RegisterLogger`
- **THEN** the factory SHALL return a working modifier without panicking

#### Scenario: RegisterLogger overrides default
- **WHEN** `RegisterLogger` is called with a `logging.Logger`
- **THEN** subsequent log messages SHALL be sent to that logger
