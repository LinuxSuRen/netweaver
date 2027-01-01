# Architecture

The service has four small boundaries.

- `model` defines nodes, links, jobs, and audit events.
- `discovery` owns allowlist validation and read-only TCP probes.
- `plugin` defines a versioned extension contract. Plugins receive a context with an approved target set and must report progress through the event sink.
- `api` serves JSON and the embedded dashboard.

Future deployment and configuration plugins should be explicit, idempotent, and approval-gated. They must never implement credential guessing or automatic propagation.

## Agent enrollment

Agents register with an operator-provisioned enrollment secret and an HMAC signature over `agent_id|nonce|unix_timestamp`. Requests older than five minutes are rejected, and each agent/nonce pair is accepted once per process lifetime. Registration is audit logged and persisted. Production deployments should inject the secret from a secret manager instead of storing it in YAML.
