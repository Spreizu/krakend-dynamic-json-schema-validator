## Context

The plugin already supports all JSON Schema features through the `santhosh-tekuri/jsonschema` compiler with format assertions enabled. The existing four example schemas cover basic features but don't demonstrate that the plugin handles advanced constructs. We're adding three example-only schemas and endpoints — no code changes to the plugin itself.

## Goals / Non-Goals

**Goals:**
- Provide schemas that exercise `oneOf`, `anyOf`, `if/then/else`, `dependentSchemas`, `patternProperties`, and `unevaluatedProperties`
- Keep each schema focused enough to be readable as documentation
- Add matching KrakenD endpoints and curl examples in the README

**Non-Goals:**
- No changes to plugin code (`main.go`, `fetcher.go`, `validator.go`, `cache.go`)
- No new plugin configuration fields
- No performance testing or benchmarking

## Decisions

**Three schemas, not one mega-schema** — Each schema focuses on a distinct feature set (`oneOf` | conditionals | combined). This keeps examples readable and lets users find relevant patterns quickly.

**Draft 2020-12 for all three** — The existing schemas already mix Draft 2020-12 and Draft-07. The advanced features we're demonstrating (`dependentSchemas`, `unevaluatedProperties`, `patternProperties`) are best expressed in 2020-12. Using it consistently across new schemas avoids confusion.

**Static backend host for all endpoints** — Same pattern as existing endpoints: backend points to `__debug.json` on the schema server, plugin fetches schema via `schema_host`.

**Schema file layout** — Flat files in `examples/schemas/` (`payment.json`, `event.json`, `webhook.json`) since none need per-path resolution.

## Risks / Trade-offs

- [Schema complexity may confuse casual readers] → Each schema includes clear comments; the README curl examples show exactly what's valid/invalid
- [No automated testing of schemas against the plugin] → The curl examples serve as manual integration tests; automated testing is out of scope
