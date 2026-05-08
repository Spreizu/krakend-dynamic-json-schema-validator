## MODIFIED Requirements

### Requirement: Request body validation against dynamic schema
The plugin SHALL read the request body from `RequestWrapper.Body()`, unmarshal it as JSON, and validate it against the compiled schema fetched for this request. The plugin SHALL support JSON Schema Draft 2020-12. The schema compiler SHALL have format assertions enabled, so `format` keywords (email, uri, date-time, ipv4, ipv6, uuid, etc.) reject instances with invalid format values.

#### Scenario: Valid request body
- **WHEN** the request body matches the dynamic schema
- **THEN** the plugin SHALL return the request unchanged to the proxy pipeline, allowing it to forward to the backend

#### Scenario: Invalid request body
- **WHEN** the request body does not match the dynamic schema (missing required fields, wrong types, constraint violations, invalid format values)
- **THEN** the plugin SHALL reject the request and return an error containing field-level validation details

#### Scenario: Format constraint rejected
- **WHEN** the schema defines `"format": "email"` and the request body contains `{"email": "not-an-email"}`
- **THEN** the plugin SHALL reject the request with an error indicating the format violation
