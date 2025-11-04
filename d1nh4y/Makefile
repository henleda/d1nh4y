.PHONY: help bootstrap dev-policy-service dev-simulator dev-ui dev-stack lint test docker-up docker-down docker-logs

help:
	@echo "Available targets:"
	@echo "  bootstrap          Install toolchains and dependencies"
	@echo "  dev-policy-service Run the Go policy service"
	@echo "  dev-simulator      Run the Python simulator worker"
	@echo "  dev-ui             Run the TypeScript UI dev server"
	@echo "  dev-stack          Launch policy service, simulator, and UI together"
	@echo "  lint               Run all linters"
	@echo "  test               Run all unit tests"
	@echo "  docker-up          Build and start the docker-compose stack"
	@echo "  docker-down        Stop the docker-compose stack"
	@echo "  docker-logs        Tail docker-compose logs"

bootstrap:
	@echo "Bootstrapping environments..."
	@cd apps/policy-service && go mod tidy
	@cd apps/simulator && python3 -m venv .venv && . .venv/bin/activate && pip install --upgrade pip && pip install -r requirements.txt
	@cd apps/ui && npm install || true

dev-policy-service:
	@cd apps/policy-service && go run ./cmd/server

dev-simulator:
	@cd apps/simulator && . .venv/bin/activate && uvicorn simulator.api:app --reload --host 0.0.0.0 --port 9000

dev-ui:
	@cd apps/ui && npm run dev

dev-stack:
	@./infra/scripts/dev_env.sh

lint:
	@echo "Running Go vet"
	@cd apps/policy-service && go vet ./...
	@echo "Checking Python bytecode compilation"
	@cd apps/simulator && . .venv/bin/activate && python -m compileall simulator
	@echo "Running UI lint"
	@cd apps/ui && npm run lint

test:
	@echo "Running Go tests"
	@cd apps/policy-service && go test ./...
	@echo "Running Python tests"
	@cd apps/simulator && . .venv/bin/activate && PYTHONPATH=. pytest
	@echo "UI lint doubles as current UI quality gate"
	@cd apps/ui && npm run lint

docker-up:
	@docker compose -f infra/docker-compose.yml up --build -d

docker-down:
	@docker compose -f infra/docker-compose.yml down

docker-logs:
	@docker compose -f infra/docker-compose.yml logs -f

