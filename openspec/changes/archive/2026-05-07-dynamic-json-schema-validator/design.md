## Context

KrakenD CE 2.13.4 provides built-in endpoint-level JSON Schema validation via the `validation/json-schema` namespace, using `santhosh-tekuri/jsonschema/v6` internally. This only supports static schemas defined in `extra_config` at startup.

Backends serving dynamic forms need per-resource schemas (e.g., each form `id` has its own schema). The plugin operates as a Go `.so` plugin loaded at runtime, registered as a backend-level request modifier via the `plugin/req-resp-modifier` namespace.

The plugin runs in the proxy pipeline after the built-in endpoint-level validator, so both can coexist: static schema for coarse checks at endpoint level, dynamic schema for resource-specific validation at backend level.

## Goals / Non-Goals

**Goals:**

- Fetch JSON Schemas dynamically from the backend at request time based on URL path parameters
- Cache fetched schemas with configurable TTL and ETag-based revalidation
- Validate request bodies against Draft 2020-12 schemas with field-level error reporting
- Fail closed when schema fetch fails (reject request, don't forward unvalidated)
- Use the same validation library as KrakenD CE for consistent behavior

**Non-Goals:**

- Custom vocabulary/keyword support (future consideration)
- Response body validation (request validation only)
- Webhook-based cache invalidation (TTL + ETag is sufficient)
- Modifying KrakenD CE itself (pure plugin approach)
- Endpoint-level validation (that's the built-in validator's job)

## Decisions

### 1. Same validation library as KrakenD CE

**Decision**: Use `santhosh-tekuri/jsonschema/v6` directly.

**Alternatives considered**:
- Import `github.com/krakend/krakend-jsonschema/v2` — its public API (`ProxyFactory`) wraps proxy factories for endpoint-level use, not suitable for ad-hoc validation in a backend modifier
- Use a different library (e.g., `kaptinlin/jsonschema`) — adds a new dependency with potentially different validation behavior

**Rationale**: No new dependency (already transitive dep of krakend-ce). Identical validation behavior. Thread-safe `Compiler` with schema reuse.

### 2. Backend-level proxy modifier, not endpoint-level

**Decision**: Register as a backend request modifier via `plugin/req-resp-modifier`.

**Rationale**: Schemas vary per backend and per resource (`{id}`). Backend-level modifiers have access to `Params()` (path parameters) and `Body()`. Endpoint-level would require modifying KrakenD itself.

### 3. TTL + ETag cache invalidation

**Decision**: Cache schemas keyed by full URL (host + resolved path). Store compiled schema, ETag, and expiry time. On TTL expiry, send conditional `If-None-Match` request. 304 extends TTL; 200 replaces cache entry.

**Alternatives considered**:
- TTL only (no ETag) — simpler but always refetches full body on expiry
- Webhook — instant invalidation but requires exposing an HTTP endpoint, significantly more complex
- Polling — wasteful for schemas that rarely change

**Rationale**: ETag is standard HTTP caching. Minimal overhead on 304 responses (no body transfer). Graceful degradation to TTL-only if backend doesn't support ETags.

### 4. Schema URL template resolution

**Decision**: Config provides `schema_url_template` with `{param}` placeholders resolved from `RequestWrapper.Params()`.

**Rationale**: Same convention as KrakenD's `url_pattern`. The host is derived from the backend's `host` array — no separate host configuration needed.

### 5. Error handling

**Decision**: On validation failure, return error with field-level details. On schema fetch failure, return error (fail closed). KrakenD's `return_error_msg` router setting controls whether error bodies are visible to clients.

**Rationale**: Consistent with built-in validator's behavior. Fail-closed is the safe default — forwarding unvalidated requests defeats the purpose.

## Risks / Trade-offs

- **[Stale schemas between TTL windows]** → Mitigated by ETag revalidation. Admin can set shorter TTL for schemas that change frequently. Maximum staleness equals the configured TTL.
- **[Schema fetch latency on cold cache]** → First request for a schema pays the HTTP round-trip. Mitigated by warm-up requests or short initial deployment. Subsequent requests use cached compiled schemas (zero network cost).
- **[Memory usage with many unique schemas]** → Compiled schemas are kept in memory. Mitigated by TTL expiry which allows garbage collection of stale entries. Practical limit depends on schema size and count; a lazy cleanup pass evicts expired entries on cache access.
- **[Go plugin compatibility]** → Must be compiled with same Go version (1.25.9) and compatible module versions as KrakenD CE. Mitigated by using the same `santhosh-tekuri/jsonschema/v6` version.
