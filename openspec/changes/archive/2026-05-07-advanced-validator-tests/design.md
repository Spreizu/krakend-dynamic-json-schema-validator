## Context

The plugin (`krakend-json-schema-validator`) is a KrakenD CE Go plugin that validates request bodies against dynamically fetched JSON schemas. It uses `santhosh-tekuri/jsonschema/v6` — the same library as KrakenD's built-in router-level validator. The existing test suite covers infrastructure (cache, template resolution, HTTP fetch, ETag) but exercises only 4 of 35+ Draft 2020-12 validation keywords through `validateBody`.

The production compilation path in `fetcher.go` does not call `compiler.AssertFormat()`, so format keywords (`email`, `uri`, `date-time`, etc.) are currently annotation-only and never reject invalid values. The built-in KrakenD validator also omits `AssertFormat()`, but the plugin should enforce formats to provide meaningful validation.

## Goals / Non-Goals

**Goals:**
- Prove the library+plugin integration correctly validates all Draft 2020-12 keyword categories through the `validateBody` pipeline
- Verify error formatting produces correct JSON Pointer paths, multi-error separation, and consistent prefix
- Enable format assertion validation in production so `format` keywords actually reject invalid values
- Provide regression safety when upgrading `santhosh-tekuri/jsonschema`

**Non-Goals:**
- Testing the jsonschema library directly (calling `schema.Validate` without the plugin pipeline)
- Importing or running the official JSON Schema Test Suite as a submodule
- Testing `$dynamicRef` resolution (the plugin compiles schemas with a single `AddResource` call — dynamic refs across separate schema documents are not a realistic use case)
- Testing schema compilation errors (invalid schemas) — the schema is fetched from a trusted backend

## Decisions

### 1. Single test file for keyword coverage + error formatting

All tests go in `schema_validation_test.go`. Keyword coverage tests verify pass/fail + basic error content. Error formatting tests are additional test functions with tighter assertions on path accuracy, separator format, and prefix consistency.

**Alternative considered:** Two files (keyword tests + error formatting tests). Rejected because both use the same types, helpers, and `validateBody` entry point — the split adds structural duplication without real separation.

### 2. One body per test case (not one schema per case with multiple bodies)

Each `validationTest` struct holds a single body, a `wantValid` flag, and `errorContains` substrings. This makes assertions precise — each test case checks exactly the error it expects, not a shared set that must match multiple different failures.

**Alternative considered:** `validationCase` with `validBodies []string` and `invalidBodies []string` sharing one `errorContains`. Rejected because different invalid bodies produce different errors, forcing `errorContains` to be too generic.

### 3. Updated `compileTestSchema` matches production compilation

The existing `compileTestSchema` helper (in `cache_test.go`) is updated to call `c.AssertFormat()`, matching the production change in `fetcher.go`. Most keyword tests use this helper for fast inline compilation.

### 4. Reference tests use httptest server + `fetchAndCompileSchema`

Tests for `$ref` + `$defs` go through the actual HTTP fetch and compile path (`fetchAndCompileSchema` with `httptest.NewServer`) to exercise the production base URI resolution. All other keyword tests use the inline helper.

### 5. `strings.Contains` for error assertions, not exact match

Error messages come from `santhosh-tekuri/jsonschema/v6/kind/kind.go` and could change wording in future versions. Assertions use `strings.Contains` with keyword-specific substrings (e.g., `"missing property"`, `"got number"`) to catch substantive regressions without being brittle.

## Risks / Trade-offs

- **[Breaking change: format enforcement]** → Adding `AssertFormat()` means schemas with `format` keywords will now reject invalid values. Existing KrakenD deployments using this plugin with format keywords could see previously-valid requests rejected. Mitigation: format keywords that were silently ignored were not providing validation value — the behavior change is a bug fix, not a regression. All existing test schemas use valid format values.

- **[Library coupling]** → Error assertion substrings are derived from `kind.go` message patterns. A major library version bump could change these strings. Mitigation: substrings are chosen to match semantic fragments (e.g., `"missing property"` not full sentences) that are stable across minor versions.

- **[Test maintenance]** → ~90-110 subtests is substantial. Adding new tests for each new keyword or edge case adds to the maintenance surface. Mitigation: table-driven structure makes adding a new test case a one-line addition to an existing slice.
