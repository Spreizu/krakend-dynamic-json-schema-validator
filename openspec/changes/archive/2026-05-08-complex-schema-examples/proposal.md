## Why

The existing example schemas only cover basic JSON Schema features (`type`, `format`, `required`, `additionalProperties: false`, `$defs/$ref`, `enum`, `pattern`). Users need examples that demonstrate the plugin handles more advanced validation constructs — `oneOf`/`anyOf`, conditional schemas, pattern-based properties, and non-trivial `additionalProperties`. These examples also serve as integration tests for those features.

## What Changes

- Add three new JSON Schema files under `examples/schemas/`:
  - `payment.json` — `oneOf` with discriminated payment method variants (credit card, bank transfer, digital wallet)
  - `event.json` — `if/then/else` conditionals and `dependentSchemas` for event scheduling
  - `webhook.json` — combined `anyOf`, `patternProperties`, `if/then/else`, `$defs/$ref`, `additionalProperties: {type: string}`, `unevaluatedProperties: false`
- Add three new KrakenD endpoints in both `krakend.example.json` and `krakend.docker.json`
- Add corresponding test sections to `README.md`

## Capabilities

### New Capabilities

- `complex-schema-examples`: Three new example schemas and endpoints demonstrating advanced JSON Schema features (`oneOf`, `anyOf`, `if/then/else`, `patternProperties`, `dependentSchemas`, `unevaluatedProperties`)

### Modified Capabilities

## Impact

- `examples/schemas/` — three new schema files
- `examples/krakend.example.json` — three new endpoints
- `examples/krakend.docker.json` — three new endpoints
- `README.md` — new test sections for each endpoint
