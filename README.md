# dynamic-json-schema-validator

A KrakenD request modifier plugin that validates request bodies against JSON schemas fetched from a backend host, with TTL-based caching and ETag revalidation.

## How It Works

The plugin is configured per-endpoint via `extra_config` with three fields:

- **`schema_url_template`** (required) — URL path template with `{param}` placeholders resolved from route parameters
- **`schema_host`** (required) — Base URL (scheme + host) where schemas are served, e.g. `http://localhost:9001`
- **`cache_ttl`** (optional, default `5m`) — Go duration string controlling how long compiled schemas are cached

Schemas are fetched from `schema_host + resolved_path`, compiled with format assertion enabled, and cached with ETag support for conditional revalidation.

## Quick Start with Docker

```bash
docker compose -f examples/docker-compose.yml up --build
```

This builds the plugin `.so`, builds KrakenD CE with matching lura v2.14.1 dependencies, starts a schema file server on port 9001, and runs KrakenD on port 8080. Skip to [Test the Endpoints](#test-the-endpoints).

## Example Endpoints

The example configuration (`examples/krakend.example.json`) defines four endpoints, each demonstrating a different plugin pattern:

| Endpoint | Template | TTL | Pattern |
|---|---|---|---|
| `POST /forms/{id}/submit` | `/schemas/forms/{id}.json` | 5m (default) | Single path parameter |
| `POST /api/{org}/forms/{form_id}` | `/schemas/{org}/{form_id}.json` | 10m | Multiple path parameters |
| `POST /orders` | `/schemas/order.json` | 30s | Static template, no parameters |
| `PUT /users/{id}/profile` | `/schemas/user-profile.json` | 1h | Shared schema across IDs |
| `POST /payments` | `/schemas/payment.json` | 5m (default) | `oneOf` payment methods |
| `POST /events` | `/schemas/event.json` | 5m (default) | `if/then/else` + `dependentSchemas` |
| `POST /webhooks` | `/schemas/webhook.json` | 5m (default) | `anyOf` + `patternProperties` + `unevaluatedProperties` |

## Local Setup

### Prerequisites

- Go 1.25+
- [KrakenD CE](https://www.krakend.io/docs/download/) v2.x — must use the same Go version and lura v2.14.1 dependency as the plugin
- `curl` for testing
- Linux (Go plugins do not work on macOS)

### Build the Plugin

```bash
go build -buildmode=plugin -o krakend-json-schema-validator.so .
```

### Serve Schemas

```bash
cd examples/ && python3 -m http.server 9001
```

The server provides schemas at:
- `http://localhost:9001/schemas/forms/42.json`
- `http://localhost:9001/schemas/acme/99.json`
- `http://localhost:9001/schemas/order.json`
- `http://localhost:9001/schemas/user-profile.json`
- `http://localhost:9001/schemas/payment.json`
- `http://localhost:9001/schemas/event.json`
- `http://localhost:9001/schemas/webhook.json`

### Run KrakenD

```bash
krakend run -d -c examples/krakend.example.json
```

## Test the Endpoints

### 1. Basic — `POST /forms/{id}/submit`

Single path parameter, default 5-minute cache TTL.

Valid request:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/forms/42/submit \
  -H 'Content-Type: application/json' \
  -d '{"name": "Alice", "email": "alice@example.com"}'
```

Invalid request (missing required `email` field):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/forms/42/submit \
  -H 'Content-Type: application/json' \
  -d '{"name": "Alice"}'
```

### 2. Multi-param — `POST /api/{org}/forms/{form_id}`

Two path parameters, 10-minute cache TTL.

Valid request:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/api/acme/forms/99 \
  -H 'Content-Type: application/json' \
  -d '{
    "applicant": {
      "fullName": "Bob Smith",
      "mailingAddress": {
        "street": "123 Main St",
        "city": "Springfield",
        "zip": "62701"
      }
    },
    "department": "engineering"
  }'
```

Invalid request (bad `zip` format):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/api/acme/forms/99 \
  -H 'Content-Type: application/json' \
  -d '{
    "applicant": {
      "fullName": "Bob Smith",
      "mailingAddress": {
        "street": "123 Main St",
        "city": "Springfield",
        "zip": "invalid"
      }
    },
    "department": "engineering"
  }'
```

### 3. Static template — `POST /orders`

No path parameters, 30-second cache TTL. Uses a Draft-07 schema.

Valid request:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "orderId": "ORD-001",
    "items": [
      {"sku": "WIDGET-01", "quantity": 2, "price": 9.99}
    ],
    "total": 19.98
  }'
```

Invalid request (negative quantity):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "orderId": "ORD-001",
    "items": [
      {"sku": "WIDGET-01", "quantity": -1, "price": 9.99}
    ],
    "total": 19.98
  }'
```

### 4. Shared schema — `PUT /users/{id}/profile`

Static template shared across all user IDs, 1-hour cache TTL.

Valid request:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X PUT http://localhost:8080/users/alice/profile \
  -H 'Content-Type: application/json' \
  -d '{
    "displayName": "Alice",
    "bio": "Software engineer",
    "website": "https://alice.example.com",
    "joinedAt": "2024-01-15T10:30:00Z"
  }'
```

Invalid request (invalid URI format for `website`):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X PUT http://localhost:8080/users/bob/profile \
  -H 'Content-Type: application/json' \
  -d '{
    "displayName": "Bob",
    "website": "not-a-valid-uri"
  }'
```

Another user reuses the same cached schema (1h TTL):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X PUT http://localhost:8080/users/charlie/profile \
  -H 'Content-Type: application/json' \
  -d '{"displayName": "Charlie"}'
```

### 5. `oneOf` — `POST /payments`

Draft 2020-12 schema with `oneOf` discriminating credit card, bank transfer, and digital wallet variants.

Valid credit card payment:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{
    "method": "credit_card",
    "amount": 99.99,
    "currency": "USD",
    "details": {
      "cardNumber": "4111111111111111",
      "expiryMonth": 12,
      "expiryYear": 2027,
      "cvv": "123"
    }
  }'
```

Invalid payment — negative amount:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{
    "method": "credit_card",
    "amount": -10,
    "currency": "USD",
    "details": {
      "cardNumber": "4111111111111111",
      "expiryMonth": 12,
      "expiryYear": 2027,
      "cvv": "123"
    }
  }'
```

Invalid payment — wrong details for method (bank details on credit card):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{
    "method": "credit_card",
    "amount": 50.00,
    "currency": "EUR",
    "details": {
      "accountNumber": "123456789",
      "routingNumber": "021000021",
      "bankName": "Big Bank"
    }
  }'
```

### 6. Conditionals — `POST /events`

Draft 2020-12 schema with `if/then/else` for event type and `dependentSchemas` for notification callbacks.

Valid recurring event with notifications:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Weekly standup",
    "type": "recurring",
    "schedule": {
      "cron": "0 9 * * MON",
      "timezone": "UTC"
    },
    "notifications": {
      "callbackUrl": "https://hooks.example.com/standup",
      "email": "team@example.com"
    }
  }'
```

Invalid — recurring event missing schedule:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Weekly standup",
    "type": "recurring"
  }'
```

Invalid — one-time event missing datetime:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Launch party",
    "type": "one-time"
  }'
```

Invalid — notifications without callbackUrl:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Weekly standup",
    "type": "recurring",
    "schedule": { "cron": "0 9 * * MON" },
    "notifications": { "email": "team@example.com" }
  }'
```

### 7. Combined features — `POST /webhooks`

Draft 2020-12 schema combining `anyOf` event filters, `if/then/else` auth, `patternProperties` headers, `$defs/$ref` retry policy, `additionalProperties: {type: string}` metadata, and `unevaluatedProperties: false`.

Valid webhook with HMAC auth and custom headers:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/webhooks \
  -H 'Content-Type: application/json' \
  -d '{
    "url": "https://api.example.com/hooks",
    "events": { "include": ["order.created", "order.updated"] },
    "auth": { "type": "hmac", "secret": "s3cr3t" },
    "headers": {
      "X-Custom-Header": "value",
      "X-Signature": "abc123"
    },
    "retry": { "maxAttempts": 3, "backoffSeconds": 5 },
    "metadata": {
      "environment": "production",
      "team": "backend"
    }
  }'
```

Invalid — HMAC auth with wrong fields (username/password instead of secret):

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/webhooks \
  -H 'Content-Type: application/json' \
  -d '{
    "url": "https://api.example.com/hooks",
    "events": { "include": ["order.created"] },
    "auth": { "type": "hmac", "username": "user", "password": "pass" }
  }'
```

Invalid — header key with spaces:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/webhooks \
  -H 'Content-Type: application/json' \
  -d '{
    "url": "https://api.example.com/hooks",
    "events": { "include": ["order.created"] },
    "auth": { "type": "bearer", "token": "tok123" },
    "headers": { "X Bad Key": "value" }
  }'
```

Invalid — metadata with non-string value:

```bash
curl -s -w '\nHTTP %{http_code}\n' \
  -X POST http://localhost:8080/webhooks \
  -H 'Content-Type: application/json' \
  -d '{
    "url": "https://api.example.com/hooks",
    "events": { "include": ["order.created"] },
    "auth": { "type": "bearer", "token": "tok123" },
    "metadata": { "count": 42 }
  }'
``````
