## ADDED Requirements

### Requirement: Request body validation against dynamic schema
The plugin SHALL read the request body from `RequestWrapper.Body()`, unmarshal it as JSON, and validate it against the compiled schema fetched for this request. The plugin SHALL support JSON Schema Draft 2020-12.

#### Scenario: Valid request body
- **WHEN** the request body matches the dynamic schema
- **THEN** the plugin SHALL return the request unchanged to the proxy pipeline, allowing it to forward to the backend

#### Scenario: Invalid request body
- **WHEN** the request body does not match the dynamic schema (missing required fields, wrong types, constraint violations)
- **THEN** the plugin SHALL reject the request and return an error containing field-level validation details

### Requirement: Field-level error details
When validation fails, the plugin SHALL return an error that includes the specific fields that failed and the validation rule that was violated for each.

#### Scenario: Missing required field
- **WHEN** the schema requires `["name", "email"]` and the request body is `{"name": "Alice"}`
- **THEN** the error SHALL indicate that `email` is a required field that is missing

#### Scenario: Type mismatch
- **WHEN** the schema defines `age` as `{"type": "number"}` and the request body contains `{"age": "thirty"}`
- **THEN** the error SHALL indicate that `age` has an invalid type (expected number, got string)

#### Scenario: Multiple validation errors
- **WHEN** the request body violates multiple schema constraints
- **THEN** the error SHALL include all violations, not just the first one

### Requirement: Empty request body handling
The plugin SHALL handle empty or nil request bodies gracefully.

#### Scenario: Empty body with schema requiring an object
- **WHEN** the request body is empty and the schema defines `"type": "object"` with required fields
- **THEN** the plugin SHALL reject the request with a validation error indicating the body is empty or missing required content

### Requirement: Plugin registration
The plugin SHALL export `ModifierRegisterer` implementing lura's `Registerer` interface and register a single request modifier factory named `dynamic-json-schema-validator` with `appliesToRequest=true` and `appliesToResponse=false`.

#### Scenario: Plugin loads and registers
- **WHEN** KrakenD loads the `.so` plugin
- **THEN** a request modifier named `dynamic-json-schema-validator` SHALL be available for use in backend `extra_config` under the `github.com/devopsfaith/krakend/proxy/plugin` namespace

### Requirement: Configuration structure
The modifier factory SHALL accept a configuration map with `schema_url_template` (string, required) and `cache_ttl` (duration string, default `5m`) fields under the key `dynamic-json-schema-validator` within the plugin namespace.

#### Scenario: Full configuration provided
- **WHEN** the plugin extra_config contains `{"schema_url_template": "/forms/{id}/schema", "cache_ttl": "10m"}`
- **THEN** the plugin SHALL use `/forms/{id}/schema` as the template and 10 minutes as the TTL

#### Scenario: Minimal configuration with default TTL
- **WHEN** the plugin extra_config contains only `{"schema_url_template": "/forms/{id}/schema"}`
- **THEN** the plugin SHALL use a default TTL of 5 minutes

#### Scenario: Missing schema_url_template
- **WHEN** the plugin extra_config does not contain `schema_url_template`
- **THEN** the modifier factory SHALL return an error and the modifier SHALL not be registered

### Requirement: Request body preservation
When validation passes, the plugin SHALL ensure the request body is fully readable by downstream handlers in the pipeline.

#### Scenario: Body consumed during validation
- **WHEN** the plugin reads `Body()` to validate, and validation passes
- **THEN** the plugin SHALL restore the body as a new `io.ReadCloser` so downstream handlers can read it
