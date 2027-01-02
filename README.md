# Netweaver

Netweaver is an Apache-2.0 licensed, authorization-first network topology platform written in Go. It inventories explicitly approved network ranges, stores observed nodes and links, exposes progress and audit logs, and provides a plugin API for approved workflows.

## Safety boundary

Netweaver does not guess passwords, bypass authentication, self-propagate, or scan networks outside an explicit allowlist. Remote actions require an operator-approved job and credentials supplied through an external secret manager. The default discovery implementation performs TCP connection checks only.

## Run

```bash
go run ./cmd/netweaver -config configs/example.yaml
# open http://127.0.0.1:8080
```

## API

- `GET /api/v1/health`
- `GET /api/v1/topology`
- `GET /api/v1/jobs`
- `GET /api/v1/logs`
- `POST /api/v1/jobs/discover` with `{ "targets": ["127.0.0.1:22"] }`
- `POST /api/v1/agents/register` for explicitly enrolled agents
- `GET /api/v1/agents`

State is persisted to `data/netweaver.json` by default with atomic replacement on updates. See `docs/architecture.md` for extension points. The complete API contract is in `docs/openapi.yaml`. See `docs/roadmap.md` for verified capabilities and remaining gaps.

Print the build version with `go run ./cmd/netweaver -version`. Release artifacts are produced automatically for version tags.
