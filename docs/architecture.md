# Architecture

The service has four small boundaries.

- `model` defines nodes, links, jobs, and audit events.
- `discovery` owns allowlist validation and read-only TCP probes.
- `plugin` defines a versioned extension contract. Plugins receive a context with an approved target set and must report progress through the event sink.
- `api` serves JSON and the embedded dashboard.

Future deployment and configuration plugins should be explicit, idempotent, and approval-gated. They must never implement credential guessing or automatic propagation.
