# AGENTS.md

Repository guide for coding agents working in `planning-poker`.

## Scope

- Backend: Go 1.27.x API in `cmd/api`, `internal`, and `test/integration`.
- Frontend: Next.js 15 app in `frontend/planning-poker-front` with strict TypeScript.
- Architecture is clean-ish and layered: domain -> application -> infra.
- Keep changes repository-specific, small, and consistent with existing patterns.

## Agent Rule Sources

- `AGENTS.md` (this file) is the repository guide for coding agents.
- Claude Code hooks live in `.claude/settings.json` and `.claude/hooks/`.
- If guidance conflicts, prefer the actual code and executable commands in the repo.

## Quick Paths

- API entrypoint: `cmd/api/main.go`
- Dependency wiring: `internal/setup/container.go`
- Domain contracts and entities: `internal/domain`, `internal/domain/entity`
- Use cases: `internal/application/planningpoker/usecase`
- Infra adapters: `internal/infra`
- Frontend app: `frontend/planning-poker-front/src`
- Integration tests: `test/integration`

## Verified Commands

Run from the repository root unless noted.

### Setup and dependencies

- `make init` - install Go deps, frontend npm deps, and configure Git hooks.
- `make hooks` - configure Git to use the versioned hooks in `.githooks` (`core.hooksPath`).
- `make deps` - tidy and vendor Go modules.
- `make download` - tidy and download Go modules.

### Git hooks

`make init` sets `core.hooksPath` to `.githooks`, so `.githooks/pre-commit` runs on every
local commit. The hook checks only staged files:

- `gofmt` on staged Go files.
- Backend architecture (`go-arch-lint`) when any Go file is staged.
- Frontend architecture (`npm run arch:check`) when frontend source or `dependency-cruiser.cjs` is staged; skipped when `node_modules` is missing.
- Protocol artifacts (`go run ./tools/protocolgen --check`) when protocol files, generator code, or generated artifacts are staged.

Run `make init` or `make hooks` once per clone to enable it. Bypass only as a last resort
with `git commit --no-verify`.

### Run

- `make run` - run the backend API.
- `make run-frontend` - run the Next.js frontend.
- `npm run dev` - same frontend dev flow from `frontend/planning-poker-front`.
- `npm run dev:debug` - frontend dev mode with Node inspector.

### Build

- `make build` - build backend binary to `bin/api`.
- `npm run build` - build the frontend from `frontend/planning-poker-front`.
- `npm run start` - start the built frontend from `frontend/planning-poker-front`.
- `npm run start:debug` - start the built frontend with inspector.

### Lint, format, generate

- `make lint` - run `golangci-lint`.
- `make fmt` - run `golangci-lint fmt`.
- `make generate` - run `go generate ./...`.

Regenerate after interface changes, especially when mocks are generated from `go:generate` directives.

### Tests

- `make test-arch` - run `go run github.com/fe3dback/go-arch-lint@v1.19.3 check` using `.go-arch-lint.yml`.
- `make test-arch-frontend` - run `npm run arch:check` (dependency-cruiser) using `frontend/planning-poker-front/dependency-cruiser.cjs`.
- `make tests` - real all-tests target; runs lint, fmt, starts isolated Redis infrastructure, then `go test ./...` and tears infrastructure down.
- `make test-unit` - unit tests under `./internal/...`.
- `make test-integration` - starts isolated Redis infrastructure, runs integration tests under `./test/integration/...`, then tears infrastructure down.
- `make test-coverage` - generate `coverage.out` and `coverage.html`.

### E2E tests (Playwright)

- `make e2e-local` - preferred local E2E command. Builds app containers, waits for readiness, runs Playwright in Docker, and always tears down containers/volumes.
- `make e2e-ci` - CI-friendly E2E flow (line reporter, `CI=1`).
- `make e2e-compose-up` - start E2E stack (`redis`, `backend`, `frontend-e2e`) with build.
- `make e2e-compose-wait` - wait for E2E stack health checks.
- `make e2e-playwright` - run Playwright suite in Docker against `frontend-e2e`.
- `make e2e-compose-down` - stop E2E stack and remove volumes/orphans.

Important: prefer `make e2e-local` over host-only `npm run e2e` when possible. The Docker flow avoids host Playwright runtime dependency issues (for example missing system libs like `libnspr4.so`).

### Single test commands

- Single Go unit test: `go test ./internal/... -run <test-name>`
- Single Go integration test: `go test ./test/integration/... -run <test-name>`
- Verbose integration run: `go test -v ./test/integration/...`

### Infra

- `make infra-up` - start local infra with Docker Compose.
- `make infra-down` - stop local infra with Docker Compose.

### Isolated local infrastructure

Use a unique Compose project name and host ports for each worktree:

```bash
COMPOSE_PROJECT_NAME=planning-poker-feature-x \
REDIS_HOST_PORT=6381 \
BACKEND_HOST_PORT=8081 \
FRONTEND_HOST_PORT=3001 \
make app-compose-up
```

Use the same values for teardown:

```bash
COMPOSE_PROJECT_NAME=planning-poker-feature-x \
REDIS_HOST_PORT=6381 \
BACKEND_HOST_PORT=8081 \
FRONTEND_HOST_PORT=3001 \
make app-compose-down
```

`make test-integration` and `make tests` automatically start and tear down the
current project's Redis infrastructure. For concurrent worktrees, provide a
unique `COMPOSE_PROJECT_NAME` and `REDIS_HOST_PORT`.

## Backend Go Conventions

### Architecture boundaries

- Keep domain logic in `internal/domain` and `internal/domain/entity`.
- Keep orchestration in `internal/application/planningpoker/usecase`.
- Keep framework, transport, Redis, WebSocket, and other adapters in `internal/infra`.
- Wire dependencies in `internal/setup/container.go`.
- Depend inward: domain defines interfaces, infra implements them.
- Do not import infra packages from domain or use-case code.
- Enforced by `.go-arch-lint.yml` (`make test-arch`):
  - domain -> only domain;
  - application -> domain and application (not protocol/infra);
  - protocol/config -> leaf (only self/embed);
  - infra -> domain, application, protocol, infra;
  - setup -> any project component; cmd -> setup/config;
  - `_test.go` imports are included; deepScan is disabled.
- The Claude Code PostToolUse hook runs `go run github.com/fe3dback/go-arch-lint@v1.19.3 check` after `.go` edits, and `npm run arch:check` after edits under `frontend/planning-poker-front/src` (`.ts`/`.tsx`) or `dependency-cruiser.cjs`.

### Naming and structure

- Exported names use PascalCase.
- Local vars, receivers, and helpers use camelCase.
- Use explicit command/output DTO naming such as `CreateRoomCommand` and `CreateRoomOutput`.
- Keep file names lowercase and aligned with the feature or use case.
- Put tests beside implementation with `_test.go` suffix.

### Imports and formatting

- Group imports as stdlib, third-party, then local/internal.
- Let `gofmt`/`golangci-lint fmt` control formatting; do not hand-format for style.
- Keep imports minimal and remove unused ones.

### Error handling and context

- Pass `context.Context` through use cases and infra calls.
- Return errors instead of panicking, except for startup/bootstrap failures and explicit test setup shortcuts.
- Wrap errors with context using `fmt.Errorf("context: %w", err)`.
- Prefer clear error returns over hidden logging-only failures.

### Use cases and dependencies

- Follow existing use-case patterns in `internal/application/planningpoker/usecase`.
- Use constructor injection.
- If a dependency crosses layers, define its interface in the domain or application contract layer, not infra.
- Keep DTO mapping at boundaries; do not leak storage or transport models into domain logic.

### WebSocket command protocol

- The contract lives in `protocol/`: `protocol/asyncapi.yaml` is the AsyncAPI spec and
  `protocol/README.md` is the generated message table. The spec and the generated artifacts are
  the source of truth; do not hand-maintain frame shapes, error codes, or type inventories here.
- Run `make protocol` after any spec edit and commit the generated files.
- Never hand-edit `*.generated.go`, `protocol.generated.ts`, or `protocol/README.md`.
- Adding a command = spec entry + `mapUsecases` entry.
- Adding an event = spec entry + emit site.
- Idempotency uses a Redis ledger: the pending reservation lives for 30s, a completed outcome
  for 5m, under the key `planning-poker:command:<roomID>:<clientID>:<canonicalCommandID>`.
- Use one fresh UUID per command. Reusing a `commandId` replays the first stored outcome
  (`command-ack` or `command-error`) and does not re-execute the command.
- Legacy path: without a `commandId` there is no ack or nack. The only protocol frame is
  `{"type": "stale-command", "roomVersion": <n>}`, emitted on a version conflict.
  One intentional exception to "legacy behaviour unchanged": a malformed (non-numeric)
  `expectedRoomVersion` now rejects the command as `invalid_payload` instead of applying it
  unguarded; on the legacy path that rejection is only logged, so no frame is sent. This
  closes the previous unguarded-mutation defect.
- Ordering is not guaranteed: the ack/error may arrive before or after the `room-state`
  broadcast caused by the command. Correlate by `commandId`, never by frame order.

## Backend Testing Conventions

- Unit tests live next to the code they cover.
- Integration tests live in `test/integration` and use the full app stack.
- Prefer table-driven tests when multiple scenarios share setup.
- Use `t.Run` for named subtests.
- Use `gomock` for generated mocks and `testify` where already established.
- Keep assertions readable and failure messages specific.
- Avoid panics in tests unless validating panic behavior.

### Mocks

- Generated mocks already exist in several packages as `mocks.go`.
- When you change an interface used by mocks, run `make generate`.
- Regenerate mocks before pushing changes that touch `internal/domain`, `internal/application/lock`, or other packages with `go:generate` mock directives.
- Do not hand-edit generated mock files unless the repository clearly treats them as source.

## Frontend Next.js and TypeScript Conventions

- The frontend uses strict TypeScript; keep new code type-safe and avoid `any`.
- Use the `@/*` path alias for imports from `src`.
- Prefer named types for non-trivial props, state, and payloads.
- Keep React components and hooks focused; move shared logic into hooks, context, or typed helpers when needed.
- Match frontend message shapes to backend DTOs for WebSocket and API payloads.

### Frontend naming and imports

- Components use PascalCase.
- Hooks, functions, and variables use camelCase.
- Keep imports tidy and stable; prefer absolute `@/` imports over deep relative chains when importing from `src`.
- Preserve existing semicolon and quote style used in the frontend.

### Frontend architecture rules

- Enforced by `dependency-cruiser.cjs` via `npm run arch:check` / `make test-arch-frontend`.
- Layers: `src/app` may depend on all source layers; `src/components` may not depend on `src/app`; `src/context`, `src/hooks`, and `src/lib` have restricted dependencies; `src/lib` is a leaf; `src/components/messages` is the protocol layer and may only depend on itself and `src/lib`.
- Circular dependencies, unresolvable imports, and orphan modules are errors.
- Server route handlers (`src/app/api/**`) may only depend on other API routes and `src/lib`; they must not import client layers.
- Only `src/app/api/**` may import server-only modules (`next/server`, `server-only`) and Node.js built-ins.
- Test files (`*.test.ts`, `*.test.tsx`) are excluded from the architecture graph.

### Frontend error handling

- Fail loudly for invalid provider usage or impossible states, as existing context code does.
- Handle network and socket failures explicitly in UI-facing flows.
- Do not silence errors that affect room state, votes, or connection lifecycle.

## Working Style for Agents

- Read existing files before editing; mirror established patterns.
- Prefer minimal, targeted changes over broad refactors.
- Do not invent new layers when the existing structure already has a home for the change.
- If you add or change interfaces, check whether generated mocks must be refreshed.
- If a doc or instruction disagrees with the repo, document the mismatch and follow the executable source of truth.

## Practical Notes

- Backend startup depends on Redis via the configured hub and lock manager.
- Integration tests use `httptest.Server` and production-like container wiring.
- Frontend scripts live in `frontend/planning-poker-front/package.json`; available scripts include `test` (Vitest) and `e2e` (Playwright).
- Playwright config defaults `PLAYWRIGHT_BASE_URL` to `http://frontend-e2e:3000`, which matches the Docker E2E network used by `make e2e-local`.
- Keep documentation and agent guidance ASCII-only unless a file already requires Unicode.
