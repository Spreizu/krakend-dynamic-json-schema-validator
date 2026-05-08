## Context

The plugin is a KrakenD request modifier (`dynamic-json-schema-validator`) that fetches JSON schemas from a backend host, caches them with TTL and ETag revalidation, and validates request bodies. It is configured via `plugin/req-resp-modifier` namespace in endpoint-level `extra_config` with two fields: `schema_url_template` (required) and `cache_ttl` (optional, default 5m).

Currently there are no example files. Users must read the source code and tests to understand how to configure the plugin.

## Goals / Non-Goals

**Goals:**
- Provide a single `krakend.example.json` with 4 distinct endpoints that each showcase a different configuration pattern
- Ship sample JSON Schema files (Draft 2020-12 and Draft-07) so the examples work end-to-end with a static file server
- Include a README with step-by-step instructions for building the plugin, serving schemas, running KrakenD, and testing each endpoint

**Non-Goals:**
- Modifying plugin code
- Providing a production-ready KrakenD configuration (these are illustrative examples)
- Automating the demo (Docker, scripts, etc.)

## Decisions

### Single comprehensive config file with 4 endpoints

One `krakend.example.json` rather than multiple per-scenario files. Each endpoint demonstrates a different configuration facet:
1. **Basic** — single `{param}` template, default cache TTL
2. **Multi-param** — `{org}/{form_id}` template, custom TTL
3. **Static template** — no `{param}` placeholders, short TTL, Draft-07 schema
4. **Shared schema** — static template across multiple `{id}` values, long TTL

Rationale: A single file shows how the plugin coexists with different endpoints in a real gateway config. Separate files would fragment the picture.

### Namespace: `plugin/req-resp-modifier`

Use the KrakenD alias rather than the full lura namespace. More readable, and this is what KrakenD documentation recommends.

### Draft 2020-12 + Draft-07 schemas

Endpoint 3 uses a Draft-07 schema to demonstrate the validator handles both draft versions. All others use Draft 2020-12. This also means the `AssertFormat()` behavior (enabled in fetcher.go) is exercised in the examples.

### Static file server for schemas

The README uses `python3 -m http.server` to serve schema files. No additional tooling required, available on every macOS/Linux system. The backend hosts in the example config point to `http://localhost:9001` (the schema server).

### Directory structure

```
examples/
├── README.md
├── krakend.example.json
└── schemas/
    ├── forms-42.json
    ├── acme-99.json
    ├── order.json
    └── user-profile.json
```

Schemas are named to match the URL patterns the config resolves to, so the static server naturally serves the right file.

## Risks / Trade-offs

- **Example may bit-rot if plugin config surface changes** → Keep examples minimal; only use the two documented config fields
- **KrakenD version compatibility** → Target the version matching the lura dependency in go.mod (v2.14.1)
- **No automated testing of examples** → The README provides manual curl commands; could add integration tests later
