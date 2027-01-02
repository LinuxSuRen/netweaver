# Roadmap and gap matrix

## Current release

`v1.2.0` adds a versioned OpenAPI contract for the HTTP surface. `v1.1.0` adds a version API endpoint for runtime/build diagnostics. `v1.0.0` adds optional API-token protection for mutating discovery requests. `v0.9.0` adds Prometheus-compatible request and discovery counters at `/metrics`. `v0.8.0` adds startup validation that rejects weak default secrets on non-loopback listeners. `v0.7.0` adds an embedded SVG topology graph with live refresh and accessible empty-state rendering. `v0.6.0` added approval-token-gated agent revocation with persisted revoked identities. `v0.5.0` added HMAC-signed agent enrollment with timestamp validation, replay protection, audit logging, and persistence. `v0.4.0` added restart-safe JSON persistence with atomic writes and recovery tests. The previous release added reproducible version output and a tag-driven multi-platform release workflow. The verified local build and tests run on macOS. GitHub Actions validates Linux CI and release artifacts.

## Capability matrix

| Area | State | Evidence | Remaining gap |
| --- | --- | --- | --- |
| Allowlisted TCP discovery | Implemented | unit and API tests | UDP, mDNS and platform adapters |
| Topology storage and API | Minimal | topology endpoint and persistence tests | database transactions and link inference |
| Audit logs and jobs | Minimal | API integration test | pagination, retention and durable state |
| Observability | Minimal | metrics endpoint test | tracing, dashboards and alert rules |
| API security | Minimal | token protection test | external identity provider and scoped roles |
| Plugin registry | Implemented | registry tests | signed bundles and lifecycle isolation |
| Agent enrollment | Minimal | signature, expiry, replay, revocation and config validation tests | durable key rotation and external policy backend |
| Approval gate | Minimal | gate tests | operator identity and policy backend |
| Web UI | Minimal | embedded SVG graph and live refresh | interactive graph, filters and job controls |
| CI | Implemented | `.github/workflows/ci.yml` | coverage thresholds |
| Releases | Implemented | `.github/workflows/release.yml` | container publishing and SBOM |

## Next milestone

Add enrollment key rotation and external policy integration. Acceptance requires overlapping-key rotation tests and explicit recovery documentation.

## Explicit limitations

No password guessing, credential harvesting, unauthorized login, self-propagation, automatic lateral movement, or out-of-scope probing is planned or supported.
