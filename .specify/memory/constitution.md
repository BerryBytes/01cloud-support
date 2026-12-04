<!--
Sync Impact Report
- Version change: template → 1.0.0 (initial ratification)
- Principles added: I. Supported Go Toolchain, II. Secure Dependencies,
  III. Contract-First Interfaces, IV. Tested Changes, V. Observability & Config Hygiene
- Sections added: Technology Constraints, Development Workflow, Governance
- Templates: plan/spec/tasks templates reviewed — no changes required
- Follow-up TODOs: resolve the 93 existing golangci-lint v2 findings (gosec, staticcheck, revive, goconst, noctx);
  regenerate pkg/proto with current protoc-gen-go + protoc-gen-go-grpc
-->

# 01cloud-support Constitution

## Core Principles

### I. Supported Go Toolchain
The module MUST target a Go release that is still supported upstream (one of the two
latest stable minors). `go.mod` declares the `go` and `toolchain` directives; the
Dockerfile base image and README MUST match them. Toolchain bumps land in their own
change, separate from feature work.

### II. Secure Dependencies (NON-NEGOTIABLE)
`govulncheck ./...` MUST report no reachable vulnerabilities before a change is merged.
New dependencies require justification in the plan; prefer the standard library and
modules already in `go.mod`. `go mod tidy` MUST leave `go.mod`/`go.sum` unchanged.

### III. Contract-First Interfaces
The service exposes two surfaces: gRPC (`pkg/proto/ticket.proto`, server in `cmd/server`)
and HTTP/REST (`http/`, Swagger in `docs/`). Changes to either surface start with the
contract: update the `.proto` and regenerate, or update the Swagger annotations and
regenerate `docs/`. Breaking changes to a published field, RPC or route MUST be called
out in the spec and the CHANGELOG.

### IV. Tested Changes
Every behavioural change ships with Go tests (`go test ./...`), using `go-sqlmock` for
database access rather than a live database. Bug fixes include a test that failed before
the fix. `go vet ./...` MUST pass.

### V. Observability & Config Hygiene
Log with `logrus` and add context fields. New code MUST NOT use `fmt.Println` for
logging (a few legacy call sites remain and should be migrated when touched). All configuration
comes from environment variables (see `.env.sample`); secrets are never committed and
are never logged.

## Technology Constraints

- Language: Go (version per Principle I); modules under `github.com/berrybytes/01cloud-support`.
- Layout: `cmd/` (gRPC entrypoint), `http/` (REST entrypoint), `internal/` (domain:
  ticket, models, mailer, notifications), `pkg/proto` (generated gRPC code),
  `client/`, `utils/`.
- Persistence: `jinzhu/gorm` v1. A migration to GORM v2 is a separate, planned feature.
- Local builds use the multi-stage `Dockerfile` (`lint`, `test`, `builder` targets); CI
  runs the shared `BerryBytes/workflows` reusable workflows.

## Development Workflow

- Branches follow `feat/**`, `fix/**`, `chore/**`, `docs/**`, etc.; commits follow
  Conventional Commits (enforced by commitlint).
- `pre-commit` hooks (codespell, gitleaks, yaml checks) MUST pass.
- Non-trivial work follows Spec Kit: `/speckit-specify` → `/speckit-plan` →
  `/speckit-tasks` → `/speckit-implement`. Plans MUST include a Constitution Check
  against the principles above.
- PRs use `.github/PULL_REQUEST_TEMPLATE.txt` (new rule: at least one approving review).

## Governance

This constitution takes precedence over other practice documents. Amendments are made
by PR that updates this file, bumps the version (MAJOR: principle removed or redefined;
MINOR: principle or section added; PATCH: wording), and updates dependent templates.
Reviewers check compliance on every PR. Any deviation must be justified in the plan's
Complexity Tracking section.

**Version**: 1.0.0 | **Ratified**: 2026-12-04 | **Last Amended**: 2026-12-04
