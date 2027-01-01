# Roadmap and gap matrix

## Current release

`v0.4.0` adds restart-safe JSON persistence with atomic writes and recovery tests. The previous release added reproducible version output and a tag-driven multi-platform release workflow. The verified local build and tests run on macOS. GitHub Actions validates Linux CI and release artifacts.

## Capability matrix

| Area | State | Evidence | Remaining gap |
| --- | --- | --- | --- |
| Allowlisted TCP discovery | Implemented | unit and API tests | UDP, mDNS and platform adapters |
| Topology storage and API | Minimal | topology endpoint and persistence tests | database transactions and link inference |
| Audit logs and jobs | Minimal | API integration test | pagination, retention and durable state |
| Plugin registry | Implemented | registry tests | signed bundles and lifecycle isolation |
| Approval gate | Minimal | gate tests | operator identity and policy backend |
| Web UI | Minimal | embedded dashboard | interactive graph and job controls |
| CI | Implemented | `.github/workflows/ci.yml` | coverage thresholds |
| Releases | Implemented | `.github/workflows/release.yml` | container publishing and SBOM |

## Next milestone

Add enrolled agent registration with signed identities and replay protection. Acceptance requires registration policy tests, expired identity handling, and an audit trail.

## Explicit limitations

No password guessing, credential harvesting, unauthorized login, self-propagation, automatic lateral movement, or out-of-scope probing is planned or supported.
