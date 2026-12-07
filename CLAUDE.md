# CLAUDE.md — xplexer

Module: `github.com/xplexer-lab/xplexer` (Go 1.25.5). Core product, community edition.

## Purpose

xplexer is a **generative service for webhook handling**: users define projects with schemas (JSON Schema) and upstreams, and xplexer generates/serves the webhook endpoints that accept, validate and route incoming messages. The domain model reflects this: `Project` → `Schema` (versioned, slugged JSON Schema) → `Message` (payload bound to a schema version) → `Upstream` (delivery target), with `Tenant` and `User` for ownership.

Early stage: most of this is still skeletal. Planned split is a **control plane** (manage projects/schemas/upstreams via REST, plus UI) and a **data plane / worker** (receive and process webhooks).

## Layout

- `main.go` → `internal/cli` (kingpin). Commands: `control-plane` (HTTP server, default :8080; currently passes a `nil` TxManager, so every request panics), `worker`, `control-plane-ui`, `config validate|gen` (stubs returning "not implemented").
- `internal/domain/` — aggregates: `Project` (implemented, can create `Schema`), `Schema`, `Message`, `Tenant`, `Upstream`, `User` (mostly skeletons). Domain errors in `errors.go`.
- `internal/usecases/` — application layer. `BuildRouter(txm)` registers routes (`POST/GET /core/projects`, `GET /core/projects/{id}`). `Repositories` = set of repos bound to one transaction, accessed via `consistency.Tx` / `Repos`.
- `internal/infra/sqlrepo/` — GORM-backed repositories (postgres, sqlite).
- `internal/api/`, `internal/config/` — thin/stub (`ControlPlane`, `DataPlane` config structs are empty).
- `internal/tests/` — acceptance tests driven over HTTP (`httpexpect`), sqlite only for now. Postgres via testcontainers is used only by `gormrepo` tests (behind `INTEGRAL_TEST`).
- `pkg/xkit/` — reusable framework (see below). **Planned to be extracted** into a separate library at `../xkit`.
- `tools/` — Go tools declared via the `tool` directive in go.mod: `xplexer-gen-query` (generates query field structs), `xplexer-notify` (test-watch notifications).

## xkit (pkg/xkit)

Consumed by gplexer too, and later by xplexer-ee. Keep it independent of `internal/` so extraction stays easy.

- `entity` — base `Entity`, `Aggregate[State]` (`ToState`/`Load`, events, versioning), generic repo interfaces, `ErrNotFound`, `ErrOptimisticLock`.
- `consistency` — tx manager carried in context (`Inject` middleware, `Tx`), isolation/locking-strategy enums (go-enum).
- `restapi` — typed router/operation handlers: DTO binding (`binder`), defaults, validation, error responses; OpenAPI generation planned.
- `gormrepo` — generic GORM repository; `query` — predicate/group condition DSL.
- `errpack` — typed errors (domain, infra, bootstrap, unauthorized, forbidden, unreachable).
- `bus` — protobuf envelopes + Redis streams pub/sub.
- `logger`, `binder`, `schema` (JSON schema objects), `utils` (`Must*`, result), `testutils`, `entitytest`.

## Commands

- `make build` — builds `./xplexer`
- `make test` — `go tool gotestsum ./...` (needs Docker for postgres/redis testcontainers)
- `make wtest` — watch-mode tests
- `make gen` — go-enum codegen (`scripts/gen.sh`, files containing `ENUM(`) + protoc for `pkg/xkit/bus`
- `make deps` — install protoc-gen-go / protoc-gen-go-grpc
- Lint: golangci-lint v2 (`.golangci.yml`: gofmt, revive, misspell, errcheck)

## Conventions

- Aggregates expose state via `ToState()`/`Load(state)`; persistence only through repositories inside `consistency.Tx`.
- Errors via `errpack.New(msg, errpack.Domain()/Infra()/...)`.
- **Generated code**:
  - Every generated Go file ends in `_gen.go` (`_gen_test.go` for test files). go-enum always runs with `--output-suffix=_enum_gen`; `xplexer-gen-query` writes `*_gen.go`. New generators must follow the same suffix.
  - Exception: `protoc-gen-go` always names its output `*.pb.go`, so those files are also treated as generated.
  - Generated files are **never committed**: `.gitignore` covers `*_gen.go`, `*_gen_test.go` and `*.pb.go`. Never hand-edit them.
  - Each generator is declared with `//go:generate` in the package that owns the generated code (planned; today `make gen` / `scripts/gen.sh`). A fresh clone must run generation before `go build`, and so must CI.
- CI: `.github/workflows/unit-tests.yml` on `master` and `task/**` branches.

## Roadmap and known issues

The roadmap and the full list of known bugs live in `../.claude/plans/xplexer-webhook-service.md` (workspace repo). Read it before larger work. The most important bugs:

- `errpack.Wrap` returns a typed-nil `*Error`, so some callers always see a non-nil error.
- `gormrepo.Model.ToState` marks every loaded entity as deleted.
- Transactions aren't real: use cases call `Repos()` outside any transaction.
- `tools/xplexer-gen-query` is broken (wrong import, wrong template field).
