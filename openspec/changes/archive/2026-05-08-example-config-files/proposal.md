## Why

The plugin has no example configuration files. Users cannot quickly understand how to wire the plugin into a KrakenD gateway or see the different configuration patterns it supports (single-param templates, multi-param templates, static templates, cache TTL tuning). Self-contained example files with sample schemas and a README would make the plugin immediately usable for evaluation and as a starting point for production configs.

## What Changes

- Add `examples/krakend.example.json` — a single comprehensive KrakenD config with 4 endpoints, each showcasing a different plugin configuration pattern
- Add `examples/schemas/` — sample JSON Schema files (Draft 2020-12 and Draft-07) referenced by the example config
- Add `examples/README.md` — walkthrough covering building the plugin, serving schemas, running KrakenD, and testing each endpoint

## Capabilities

### New Capabilities
- `example-config`: Self-contained example directory with KrakenD config, sample schemas, and a README that lets users evaluate the plugin end-to-end

### Modified Capabilities

_(none — this is documentation/examples only, no spec-level behavior changes)_

## Impact

- New files only — no existing code modified
- Directory: `examples/` at project root
- No dependency or API changes
