## ADDED Requirements

### Requirement: Payment schema with oneOf
The `examples/schemas/payment.json` schema SHALL use JSON Schema Draft 2020-12 and validate payment requests using `oneOf` to enforce exactly one payment method (credit card, bank transfer, or digital wallet). Each variant SHALL have distinct required fields defined via `$defs`/`$ref`.

#### Scenario: Valid credit card payment
- **WHEN** a request body contains `method: "credit_card"`, `amount`, `currency`, and credit card `details` (cardNumber, expiryMonth, expiryYear, cvv)
- **THEN** validation passes (HTTP 200)

#### Scenario: Invalid payment with no matching variant
- **WHEN** a request body contains `method: "credit_card"` but provides bank account details instead of card details
- **THEN** validation fails with HTTP 400 and an error describing the mismatch

#### Scenario: Invalid payment with negative amount
- **WHEN** a request body contains `amount: -10`
- **THEN** validation fails with HTTP 400

### Requirement: Event schema with conditionals
The `examples/schemas/event.json` schema SHALL use JSON Schema Draft 2020-12 and validate scheduled events using `if/then/else` to require `schedule` for recurring events and `datetime` for one-time events. It SHALL use `dependentSchemas` to require `callbackUrl` when `notifications` is present.

#### Scenario: Valid recurring event with notifications
- **WHEN** a request body contains `type: "recurring"` with a `schedule` object and `notifications` with a `callbackUrl`
- **THEN** validation passes (HTTP 200)

#### Scenario: Recurring event missing schedule
- **WHEN** a request body contains `type: "recurring"` but no `schedule` field
- **THEN** validation fails with HTTP 400

#### Scenario: One-time event missing datetime
- **WHEN** a request body contains `type: "one-time"` but no `datetime` field
- **THEN** validation fails with HTTP 400

#### Scenario: Notifications without callbackUrl
- **WHEN** a request body contains a `notifications` object but no `callbackUrl`
- **THEN** validation fails with HTTP 400

### Requirement: Webhook schema with combined advanced features
The `examples/schemas/webhook.json` schema SHALL use JSON Schema Draft 2020-12 and combine `anyOf` for event filters, `if/then/else` for auth type requirements, `patternProperties` for custom HTTP headers, `$defs`/`$ref` for shared sub-schemas, `additionalProperties: {type: string}` for metadata, and `unevaluatedProperties: false`.

#### Scenario: Valid webhook with HMAC auth and custom headers
- **WHEN** a request body contains a valid URL, event subscriptions via `anyOf`, `auth.type: "hmac"` with a `secret`, custom `headers` matching `^[A-Za-z0-9-]+$` pattern, and string-valued `metadata`
- **THEN** validation passes (HTTP 200)

#### Scenario: Webhook with wrong auth fields
- **WHEN** a request body contains `auth.type: "hmac"` but provides `username`/`password` instead of `secret`
- **THEN** validation fails with HTTP 400

#### Scenario: Webhook with invalid header key
- **WHEN** a request body contains a header key with invalid characters (e.g., `X Bad Key`)
- **THEN** validation fails with HTTP 400

#### Scenario: Webhook with non-string metadata value
- **WHEN** a request body contains `metadata` with a numeric or object value
- **THEN** validation fails with HTTP 400

### Requirement: KrakenD endpoint configuration
Each new schema SHALL have a corresponding endpoint in both `krakend.example.json` and `krakend.docker.json` with backend pointing to `__debug.json` on the schema server, `method: "GET"`, and the plugin configured with `schema_host` and `schema_url_template`.

#### Scenario: All three endpoints configured
- **WHEN** the KrakenD configuration is loaded
- **THEN** `POST /payments`, `POST /events`, and `POST /webhooks` endpoints are registered with the plugin modifier

### Requirement: README documentation
The README SHALL include a test section for each new endpoint with valid and invalid curl examples demonstrating the schema features.

#### Scenario: README covers all three endpoints
- **WHEN** the README is read
- **THEN** sections for payments, events, and webhooks exist with curl commands showing both passing and failing validation cases
