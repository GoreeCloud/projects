# GoreeCloud Projects

An original native, open-source project management application and service inspired by Linear and Plane.

**Status: source-development preview.** Synthetic process-local data only. Plane remains authoritative. No production authentication, persistence, native client, release or deployment is verified.

## Source validation
- Go 1.25+ and Node.js 24.
- `go test -race ./...`, `go vet ./...`, `go build ./...`.
- `cd web && npm ci --ignore-scripts && npm run build`.
- `go run ./cmd/gc-projects preview list` displays synthetic example records only.

The source includes an explicit loopback-only synthetic server, issue listing/creation/status revision checks, list/board UI, search, theme switch, issue inspector and unavailable-feature feedback. Do not install or deploy until the official product icon and applicable governance gates are verified. No real project data should be entered into this preview.

See [development and evidence scope](docs/DEVELOPMENT.md) and [security](docs/SECURITY.md). Canonical product documentation: GoreeCloud/Projects/Projects/ in OpenCloud.

Apache-2.0 original code; dependencies retain their own licenses.
