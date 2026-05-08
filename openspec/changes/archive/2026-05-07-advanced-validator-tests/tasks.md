## 1. Production Code Change

- [x] 1.1 Add `compiler.AssertFormat()` to `fetcher.go` after `jsonschema.NewCompiler()` on line 48

## 2. Test Helper Update

- [x] 2.1 Add `c.AssertFormat()` to `compileTestSchema` in `cache_test.go` after `jsonschema.NewCompiler()` on line 18

## 3. Test Infrastructure

- [x] 3.1 Create `schema_validation_test.go` with `validationTest` struct (name, schemaJSON, body, wantValid, errorContains) and `runValidationTests` helper function
- [x] 3.2 Add `compileSchemaViaHTTP` helper that serves a schema via `httptest.NewServer` and compiles through `fetchAndCompileSchema` for reference tests

## 4. Keyword Coverage Tests

- [x] 4.1 Add `TestSchemaValidation_TypeKeywords` — all 6 primitives + "integer" + type arrays
- [x] 4.2 Add `TestSchemaValidation_EnumAndConst` — enum, const, null, object constants
- [x] 4.3 Add `TestSchemaValidation_NumericKeywords` — multipleOf, minimum, maximum, exclusiveMinimum, exclusiveMaximum
- [x] 4.4 Add `TestSchemaValidation_StringKeywords` — minLength, maxLength, pattern
- [x] 4.5 Add `TestSchemaValidation_ArrayKeywords` — prefixItems, items, minItems, maxItems, uniqueItems, contains, minContains, maxContains
- [x] 4.6 Add `TestSchemaValidation_ObjectKeywords` — properties, required, additionalProperties, patternProperties, propertyNames, dependentRequired, minProperties, maxProperties
- [x] 4.7 Add `TestSchemaValidation_CompositionKeywords` — allOf, anyOf, oneOf, not
- [x] 4.8 Add `TestSchemaValidation_ConditionalKeywords` — if/then/else
- [x] 4.9 Add `TestSchemaValidation_ReferenceKeywords` — $ref + $defs via HTTP compilation path
- [x] 4.10 Add `TestSchemaValidation_FormatKeywords` — date-time, email, uri, ipv4, ipv6, uuid
- [x] 4.11 Add `TestSchemaValidation_BooleanSchemas` — true/false schemas
- [x] 4.12 Add `TestSchemaValidation_EdgeCases` — null values, deeply nested paths, type arrays

## 5. Error Formatting Tests

- [x] 5.1 Add `TestErrorFormatting_SingleFieldError` — verifies path and message for one violation
- [x] 5.2 Add `TestErrorFormatting_MultipleFieldErrors` — verifies `;` separator and all paths present
- [x] 5.3 Add `TestErrorFormatting_NestedObjectError` — verifies `/user/email` path through nesting
- [x] 5.4 Add `TestErrorFormatting_ArrayItemError` — verifies `/1` index path
- [x] 5.5 Add `TestErrorFormatting_CompositionErrors` — verifies allOf/oneOf sub-constraint reporting
- [x] 5.6 Add `TestErrorFormatting_RefChainError` — verifies `/billing/zip` path through $ref
- [x] 5.7 Add `TestErrorFormatting_DeeplyNestedPath` — verifies `/a/b/c/d` full path chain
- [x] 5.8 Add `TestErrorFormatting_PrefixConsistency` — verifies prefix across type, required, enum, pattern, composition errors

## 6. Verification

- [x] 6.1 Run full test suite and verify all existing tests still pass
- [x] 6.2 Run new tests with `-race` flag and verify no data races
- [x] 6.3 Verify test count is ~90-110 subtests across all new test functions
