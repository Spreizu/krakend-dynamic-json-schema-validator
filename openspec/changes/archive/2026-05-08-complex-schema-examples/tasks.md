## 1. Schema Files

- [x] 1.1 Create `examples/schemas/payment.json` — Draft 2020-12 schema using `oneOf` with `$defs` for credit card, bank transfer, and digital wallet variants
- [x] 1.2 Create `examples/schemas/event.json` — Draft 2020-12 schema using `if/then/else` for event type conditionals and `dependentSchemas` for notification callbacks
- [x] 1.3 Create `examples/schemas/webhook.json` — Draft 2020-12 schema combining `anyOf` event filters, `if/then/else` auth, `patternProperties` headers, `$defs/$ref` retry policy, `additionalProperties: {type: string}` metadata, `unevaluatedProperties: false`

## 2. KrakenD Configuration

- [x] 2.1 Add `POST /payments` endpoint to `examples/krakend.example.json` and `examples/krakend.docker.json`
- [x] 2.2 Add `POST /events` endpoint to both config files
- [x] 2.3 Add `POST /webhooks` endpoint to both config files

## 3. README

- [x] 3.1 Add test section for `POST /payments` with valid + invalid curl examples
- [x] 3.2 Add test section for `POST /events` with valid + invalid curl examples
- [x] 3.3 Add test section for `POST /webhooks` with valid + invalid curl examples
- [x] 3.4 Update the endpoint summary table with the three new endpoints
