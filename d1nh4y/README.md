## d1nh4y

This repository contains the MVP implementation of d1nh4y, a no-code policy authoring platform for compliance, SOX, SecOps, and CISO teams. The goal is to let non-engineers define, simulate, and deploy secure eBPF-backed policies that integrate with Cilium, Tetragon, Falco, Pixie, and related observability tools.

### Repository Layout
- `apps/policy-service`: Go services and adapters that translate the visual policy IR into deployable artifacts for runtime systems.
- `apps/simulator`: Python workers that replay historical kernel events and estimate the blast radius of proposed policies.
- `apps/ui`: TypeScript front-end delivering the no-code policy builder, simulator interface, and compliance dashboard.
- `libs/policy-ir`: Shared schema and tooling for the intermediate representation (IR) that backs the visual builder and integrations.
- `infra`: Infrastructure scripts, container definitions, and local environment automation.
- `config`: Shared configuration (e.g., linting, formatting, CI pipelines).

### MVP Scope
1. Author policies visually and persist them through a backend API.
2. Convert policies into minimal Cilium and Tetragon artifacts (dry-run mode initially).
3. Replay captured kernel events to preview policy impact.
4. Produce compliance evidence records for simulations and deployments.
5. Surface curated policy recipes and a SafeRunner placeholder workflow.

### Getting Started
1. Install dependencies:
   - Go 1.22+
   - Python 3.11+
   - Node.js 20+
2. Run `make bootstrap` (to be added) to install toolchains and prepare envs.
3. Start the development services:
   - `make dev-policy-service`
   - `make dev-simulator`
   - `make dev-ui`
   - or run `make dev-stack` to launch all three with live logs in `logs/`

### Configuration

The policy service persists data to SQLite by default. Override the path with:

```
POLICY_SERVICE_DB_PATH=/absolute/path/to/policies.db make dev-policy-service
```

Set `POLICY_SIMULATOR_URL` (defaults to `http://127.0.0.1:9000`) to point at the Python simulator API. Use `disable` to skip simulator integration entirely.
Set `VITE_POLICY_SERVICE_URL` in `apps/ui` (defaults to `http://localhost:8080`) when running the React dev server so the front-end can talk to the Go policy service.

The API now exposes:
- `GET /policies`
- `POST /policies`
- `GET /policies/{id}`
- `DELETE /policies/{id}`
- `POST /simulations`
- `GET /evidence`
- `GET /recipes`
- `GET /recipes/{id}`
- `POST /recipes/{id}/apply`

### Quality Checks

Run the aggregated lint tasks:
```
make lint
```
This runs `go vet`, compiles Python modules, and executes the UI ESLint rules.

Execute the cross-language test suite:
```
make test
```
This triggers `go test`, Python `pytest`, and a UI lint pass.

### Demo Stack via Docker Compose

Build and start all services (policy service, simulator, UI) in one shot:
```
make docker-up
```
Then visit `http://localhost:5173` for the UI and the Go API at `http://localhost:8080`.

Stop the stack when finished:
```
make docker-down
```
Use `make docker-logs` to tail container logs during demos.