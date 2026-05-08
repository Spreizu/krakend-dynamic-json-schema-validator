## ADDED Requirements

### Requirement: Example KrakenD configuration file
The project SHALL include a file at `examples/krakend.example.json` containing a valid KrakenD v3 configuration with 4 endpoints, each using the `dynamic-json-schema-validator` plugin via the `plugin/req-resp-modifier` namespace in endpoint-level `extra_config`.

#### Scenario: Config file is valid JSON
- **WHEN** `examples/krakend.example.json` is parsed
- **THEN** it SHALL be valid JSON with `"version": 3`, a `"plugin"` block, and an `"endpoints"` array containing exactly 4 entries

#### Scenario: Each endpoint references the plugin
- **WHEN** any endpoint in the config is inspected
- **THEN** its `extra_config` SHALL contain a `plugin/req-resp-modifier` key with a `"name"` array including `"dynamic-json-schema-validator"` and a `"dynamic-json-schema-validator"` sub-object with at least a `"schema_url_template"` field

### Requirement: Basic endpoint with single-parameter template
The config SHALL include an endpoint `POST /forms/{id}/submit` with `schema_url_template` set to `/schemas/forms/{id}` and no explicit `cache_ttl` (relying on the 5m default). The backend host SHALL be `http://localhost:9001`.

#### Scenario: Basic endpoint resolves single path parameter
- **WHEN** a request hits `POST /forms/42/submit`
- **THEN** the plugin SHALL resolve the template to `/schemas/forms/42` and fetch the schema from `http://localhost:9001/schemas/forms/42`

### Requirement: Multi-parameter template endpoint
The config SHALL include an endpoint `POST /api/{org}/forms/{form_id}` with `schema_url_template` set to `/schemas/{org}/{form_id}` and `cache_ttl` set to `"10m"`.

#### Scenario: Multi-param endpoint resolves two path parameters
- **WHEN** a request hits `POST /api/acme/forms/99`
- **THEN** the plugin SHALL resolve the template to `/schemas/acme/99`

### Requirement: Static template endpoint with short TTL
The config SHALL include an endpoint `POST /orders` with `schema_url_template` set to `/schemas/order` (no `{param}` placeholders) and `cache_ttl` set to `"30s"`.

#### Scenario: Static template is used as-is
- **WHEN** a request hits `POST /orders`
- **THEN** the plugin SHALL fetch the schema from `http://localhost:9001/schemas/order` with no parameter substitution

### Requirement: Shared schema endpoint with long TTL
The config SHALL include an endpoint `PUT /users/{id}/profile` with `schema_url_template` set to `/schemas/user-profile` and `cache_ttl` set to `"1h"`.

#### Scenario: Different users share one cached schema
- **WHEN** requests hit `PUT /users/alice/profile` and `PUT /users/bob/profile`
- **THEN** both SHALL validate against the same schema fetched from `http://localhost:9001/schemas/user-profile`, with the schema cached for 1 hour

### Requirement: Sample JSON Schema files
The project SHALL include sample JSON Schema files in `examples/schemas/`:
- `forms-42.json` — Draft 2020-12 schema with `format: "email"`
- `acme-99.json` — Draft 2020-12 schema using `$defs`
- `order.json` — Draft-07 schema
- `user-profile.json` — Draft 2020-12 schema with `format: "date-time"` and `format: "uri"`

Each file SHALL be a valid JSON Schema that can be served by a static file server and compiled by the plugin's fetcher.

#### Scenario: Schema files are valid JSON Schema
- **WHEN** any schema file in `examples/schemas/` is compiled by `jsonschema.NewCompiler()`
- **THEN** compilation SHALL succeed without errors

### Requirement: Example README
The project SHALL include `examples/README.md` with step-by-step instructions covering: building the plugin `.so` file, serving schemas via a static file server, running KrakenD with the example config, and testing each endpoint with `curl` (including both valid and invalid request bodies).

#### Scenario: README provides runnable curl commands
- **WHEN** a user follows the README instructions sequentially
- **THEN** they SHALL be able to observe the plugin validating and rejecting request bodies against the sample schemas
