.PHONY: help bootstrap dev-policy-service dev-simulator dev-ui lint test

help:
	@echo "Available targets:"
	@echo "  bootstrap          Install toolchains and dependencies"
	@echo "  dev-policy-service Run the Go policy service"
	@echo "  dev-simulator      Run the Python simulator worker"
	@echo "  dev-ui             Run the TypeScript UI dev server"
	@echo "  lint               Run all linters"
	@echo "  test               Run all unit tests"

bootstrap:
	@echo "Bootstrapping environments..."
	@cd apps/policy-service && go mod tidy
	@cd apps/simulator && python3 -m venv .venv && . .venv/bin/activate && pip install -r requirements.txt || true
	@cd apps/ui && npm install || true

dev-policy-service:
	@cd apps/policy-service && go run ./cmd/server

dev-simulator:
	@cd apps/simulator && . .venv/bin/activate && python -m simulator

dev-ui:
	@cd apps/ui && npm run dev

lint:
	@echo "Running linters (placeholder)"

test:
	@echo "Running tests (placeholder)"

