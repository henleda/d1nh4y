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

### Next Steps
- Define the policy IR schema and code generators.
- Scaffold API endpoints for policy CRUD and simulation requests.
- Implement a minimal React canvas for policy block composition.
- Add automated tests and linting for each language stack.

