## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Safe logger initialization
The package-level `logger` variable SHALL be initialized to a no-op logger that silently discards all output. `RegisterLogger` MAY override it with a real logger. The `modifierFactory` SHALL function correctly even if `RegisterLogger` is never called.

#### Scenario: ModifierFactory works without RegisterLogger
- **WHEN** `modifierFactory` is called without a prior call to `RegisterLogger`
- **THEN** the factory SHALL return a working modifier without panicking

#### Scenario: RegisterLogger overrides default
- **WHEN** `RegisterLogger` is called with a `logging.Logger`
- **THEN** subsequent log messages SHALL be sent to that logger
