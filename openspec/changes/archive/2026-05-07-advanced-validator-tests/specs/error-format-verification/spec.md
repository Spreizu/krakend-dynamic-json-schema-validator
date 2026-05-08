## ADDED Requirements

### Requirement: Error prefix consistency
All validation errors produced by the plugin SHALL be prefixed with `[dynamic-json-schema-validator] validation failed`.

#### Scenario: Type error includes prefix
- **WHEN** a type validation error occurs
- **THEN** the error message SHALL start with `[dynamic-json-schema-validator] validation failed`

#### Scenario: Required error includes prefix
- **WHEN** a missing required property error occurs
- **THEN** the error message SHALL start with `[dynamic-json-schema-validator] validation failed`

#### Scenario: Composition error includes prefix
- **WHEN** an allOf/anyOf/oneOf validation error occurs
- **THEN** the error message SHALL start with `[dynamic-json-schema-validator] validation failed`

### Requirement: JSON Pointer path accuracy
Validation errors SHALL include the correct JSON Pointer path (using slash notation) to the violating instance location.

#### Scenario: Nested object path includes all levels
- **WHEN** a validation error occurs at `user.email` in a nested object
- **THEN** the error SHALL contain the path `/user/email`

#### Scenario: Array item path includes index
- **WHEN** a validation error occurs at index 1 of an array
- **THEN** the error SHALL contain the path `/1`

#### Scenario: Deeply nested path is complete
- **WHEN** a validation error occurs at 4 levels of nesting (`a.b.c.d`)
- **THEN** the error SHALL contain the full path `/a/b/c/d`

### Requirement: Multiple error reporting
When multiple validation errors occur, the plugin SHALL report all of them separated by `; `.

#### Scenario: Two field errors both reported
- **WHEN** two fields have type violations simultaneously
- **THEN** the error SHALL contain both field paths and both error descriptions, separated by `;`

#### Scenario: AllOf violations report all failing constraints
- **WHEN** an `allOf` schema has multiple failing sub-schemas
- **THEN** the error SHALL contain all missing property violations from each failing sub-schema

### Requirement: Reference path preservation through $ref
Errors from within a `$ref` SHALL preserve the instance location path through the referenced schema.

#### Scenario: Error path through $ref includes parent property
- **WHEN** a schema has `properties.billing.$ref` pointing to an address schema and the billing zip is wrong type
- **THEN** the error SHALL contain the path `/billing/zip` (not just `/zip`)

### Requirement: Body preservation on validation success
When validation passes, the request body SHALL be fully preserved and re-readable.

#### Scenario: Body bytes preserved exactly
- **WHEN** a valid JSON body passes validation
- **THEN** the returned `io.ReadCloser` SHALL produce the exact same bytes as the original body
