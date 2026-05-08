## Why

KrakenD CE's built-in `validation/json-schema` only supports static schemas defined in configuration at startup. Backends that serve dynamic forms (e.g., `/forms/{id}`) need per-resource schemas fetched at runtime from the backend itself (e.g., `/forms/{id}/schema`). Without this, every schema change requires a KrakenD restart and all form resources share a single static schema.

## What Changes

- Add a Go plugin (`.so`) that acts as a backend-level request modifier for KrakenD CE 2.13.4
- The plugin resolves a configurable URL template (e.g., `/forms/{id}/schema`) using request path parameters, fetches the JSON Schema from the same backend host, validates the request body against it, and either forwards the request or rejects with 400 and field-level error details
- Fetched schemas are cached with configurable TTL and revalidated using HTTP ETag/If-None-Match conditional requests to avoid stale schemas while minimizing backend load
- Uses `santhosh-tekuri/jsonschema/v6` (the same library KrakenD CE uses internally) for Draft 2020-12 validation, ensuring consistent behavior with the built-in static validator
- Fails closed: if the schema fetch itself fails, the request is rejected (not forwarded without validation)

## Capabilities

### New Capabilities

- `dynamic-schema-fetching`: Resolving schema URL templates from request path parameters and fetching schemas from the backend host with TTL + ETag caching
- `request-body-validation`: Validating request bodies against dynamically fetched JSON Schema (Draft 2020-12) and returning field-level error details on failure

### Modified Capabilities

(none — this is a new standalone plugin)

## Impact

- **New Go module**: `krakend-json-schema-validator` compiled as a `.so` plugin using Go 1.25.9 (matching KrakenD CE 2.13.4)
- **Dependencies**: `santhosh-tekuri/jsonschema/v6` (already a transitive dependency of krakend-ce, no new dependency introduced)
- **Configuration**: Per-backend `extra_config` under `github.com/devopsfaith/krakend/proxy/plugin` namespace with `schema_url_template` and `cache_ttl` fields
- **No changes to KrakenD CE itself**: Pure plugin, no modifications to the gateway
