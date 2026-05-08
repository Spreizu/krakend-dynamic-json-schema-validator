## 1. Sample Schema Files

- [x] 1.1 Create `examples/schemas/forms-42.json` — Draft 2020-12 schema with `format: "email"`, `required: ["name", "email"]`
- [x] 1.2 Create `examples/schemas/acme-99.json` — Draft 2020-12 schema using `$defs` for reusable sub-schemas
- [x] 1.3 Create `examples/schemas/order.json` — Draft-07 schema with type constraints and required fields
- [x] 1.4 Create `examples/schemas/user-profile.json` — Draft 2020-12 schema with `format: "date-time"` and `format: "uri"`

## 2. KrakenD Example Configuration

- [x] 2.1 Create `examples/krakend.example.json` with `version`, `name`, `port`, and `plugin` top-level block
- [x] 2.2 Add basic endpoint: `POST /forms/{id}/submit` with single-param template, default TTL
- [x] 2.3 Add multi-param endpoint: `POST /api/{org}/forms/{form_id}` with `{org}/{form_id}` template, 10m TTL
- [x] 2.4 Add static template endpoint: `POST /orders` with no-param template, 30s TTL
- [x] 2.5 Add shared schema endpoint: `PUT /users/{id}/profile` with static template, 1h TTL

## 3. README

- [x] 3.1 Create `examples/README.md` with sections: overview, prerequisites, build the plugin, serve schemas, run KrakenD, test each endpoint (valid + invalid curl examples)
