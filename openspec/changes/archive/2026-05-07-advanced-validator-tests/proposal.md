## Why

The plugin's test suite covers infrastructure (cache, template resolution, HTTP fetch) but exercises only 4 of the 35+ JSON Schema Draft 2020-12 validation keywords (`type`, `required`, `additionalProperties`, `format: email`). There is no test coverage for numeric constraints, string constraints, array keywords (`prefixItems`, `contains`, `uniqueItems`), composition (`allOf`/`anyOf`/`oneOf`/`not`), conditionals (`if`/`then`/`else`), `$ref`/`$defs`, or error formatting correctness. This leaves the library+plugin integration largely untested, risks regressions on library upgrades, and provides no proof of Draft 2020-12 compliance.

## What Changes

- Add `compiler.AssertFormat()` to the production schema compiler in `fetcher.go` and the test helper in `cache_test.go`, enabling format assertion validation for Draft 2020-12 schemas (a behavior change — the plugin will now reject bodies with invalid format values like `"format": "email"` where previously they were silently accepted)
- Add comprehensive table-driven tests in a new `schema_validation_test.go` file covering all Draft 2020-12 validation keyword categories through the `validateBody` pipeline
- Include error formatting verification tests asserting correct JSON Pointer paths, semicolon-separated multi-error output, and consistent `[dynamic-json-schema-validator] validation failed` prefix
- **BREAKING**: Schemas using `"format"` keywords (email, uri, date-time, ipv4, ipv6, uuid, etc.) will now reject instances with invalid format values. Previously these violations were silently ignored.

## Capabilities

### New Capabilities
- `draft-2020-12-keyword-coverage`: Test coverage for all JSON Schema Draft 2020-12 validation keywords (type, enum, const, numeric, string, array, object, composition, conditional, reference, format) through the plugin's `validateBody` pipeline
- `error-format-verification`: Tests verifying the plugin's error output format — JSON Pointer paths, multi-error separation, prefix consistency, and nested/recursive error flattening

### Modified Capabilities
- `request-body-validation`: Format assertion enforcement is added to the schema compiler, making `format` keywords validate by default rather than being annotation-only

## Impact

- **Production code**: One line added to `fetcher.go` (`compiler.AssertFormat()`)
- **Test helper**: One line added to `compileTestSchema` in `cache_test.go` (`c.AssertFormat()`)
- **New test file**: `schema_validation_test.go` (~90-110 subtests)
- **Existing tests**: Unaffected — all current test schemas either lack `format` keywords or use valid format values
- **Dependencies**: No new dependencies
- **Breaking**: Requests with bodies violating `format` constraints in their schemas will now be rejected (previously passed silently)
