SHELL := /bin/bash
.DEFAULT_GOAL := help

GO_SERVICES := gateway compactor scorer simulator ecguard
VENV := .venv
PYTHON := $(VENV)/bin/python
BUILD_DIR := .build
MANIFEST_DIR := $(BUILD_DIR)/manifests
OVERLAYS := local production
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo development)

.PHONY: help
help: ## Show this help.
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

## --- everyday ---

.PHONY: up
up: ## Bring the whole platform up locally, on a real single node Ceph.
	docker compose up --build --detach
	@echo
	@echo "gateway     http://localhost:8081"
	@echo "scorer      http://localhost:8083"
	@echo "ceph rgw    http://localhost:8000"
	@echo "prometheus  http://localhost:9090"
	@echo "grafana     http://localhost:3000"

.PHONY: down
down: ## Tear the local platform down and delete its data.
	docker compose down --volumes --remove-orphans

.PHONY: logs
logs: ## Follow the logs of every local service.
	docker compose logs --follow

.PHONY: check
check: lint test guard ## Everything CI runs, in one command.

## --- go ---

.PHONY: build
build: ## Build every Go binary into .build/bin.
	@mkdir -p $(BUILD_DIR)/bin
	@for service in $(GO_SERVICES); do \
		echo "building $$service"; \
		CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" \
			-o $(BUILD_DIR)/bin/$$service ./cmd/$$service || exit 1; \
	done

.PHONY: test
test: test-go test-python ## Run every unit test.

.PHONY: test-go
test-go: ## Run the Go unit tests with the race detector.
	go test -race -covermode=atomic -coverprofile=$(BUILD_DIR)/coverage.out ./internal/... ./cmd/...

.PHONY: coverage
coverage: test-go ## Show Go coverage per package.
	go tool cover -func=$(BUILD_DIR)/coverage.out | tail -25

.PHONY: lint
lint: lint-go lint-python ## Lint everything.

.PHONY: lint-go
lint-go: ## Run golangci-lint and gofmt.
	@test -z "$$(gofmt -l ./cmd ./internal ./test)" || (echo "run: gofmt -w ."; gofmt -l ./cmd ./internal ./test; exit 1)
	go vet ./...
	@command -v golangci-lint >/dev/null && golangci-lint run || echo "golangci-lint not installed, skipping"

.PHONY: mock
mock: ## Regenerate every mock.
	go generate ./...

.PHONY: tidy
tidy: ## Tidy the Go module.
	go mod tidy

## --- python ---

$(VENV): requirements-dev.txt
	python3 -m venv $(VENV)
	$(VENV)/bin/pip install --quiet --upgrade pip
	$(VENV)/bin/pip install --quiet --requirement requirements-dev.txt
	@touch $(VENV)

.PHONY: test-python
test-python: $(VENV) ## Run the Python unit tests.
	$(PYTHON) -m pytest --quiet

.PHONY: lint-python
lint-python: $(VENV) ## Lint and type check the Python tools.
	$(VENV)/bin/ruff check tools
	$(VENV)/bin/ruff format --check tools
	$(VENV)/bin/mypy

.PHONY: train
train: $(VENV) ## Train a model against the local lake and promote it.
	PITSTOP_OBJECT_STORE_ENDPOINT=http://localhost:8000 \
	PITSTOP_OBJECT_STORE_ACCESS_KEY_ID=pitstop \
	PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY=pitstop-secret \
	PITSTOP_TRAINING_MINIMUM_WINDOWS=20 \
	PITSTOP_TRAINING_PROMOTE=true \
	PITSTOP_SOURCE_COMMIT=$$(git rev-parse --short HEAD) \
	$(PYTHON) tools/training/train.py

.PHONY: plan
plan: $(VENV) ## Size the lake and the cluster for a given fleet.
	$(PYTHON) tools/planning/capacity_planner.py $(ARGS)

## --- guardrails ---

.PHONY: manifests
manifests: ## Render every Kubernetes overlay into .build/manifests.
	@for overlay in $(OVERLAYS); do \
		mkdir -p $(MANIFEST_DIR)/$$overlay; \
		kubectl kustomize deploy/k8s/overlays/$$overlay > $(MANIFEST_DIR)/$$overlay/rendered.yaml || exit 1; \
	done

.PHONY: guard
guard: manifests ## Refuse any Ceph pool this cluster could not place or recover.
	@for overlay in $(OVERLAYS); do \
		echo "=== $$overlay ==="; \
		go run ./cmd/ecguard -manifests $(MANIFEST_DIR)/$$overlay || exit 1; \
		echo; \
	done

.PHONY: feature-contract
feature-contract: ## Rewrite the feature fixture the Go scorer and the Python trainer share.
	go test ./internal/scoring/ -run TestFeatureContract -update-feature-contract

## --- slow tests ---

.PHONY: e2e
e2e: up ## Run the end to end test against the local stack.
	go test -tags e2e -count=1 -timeout 10m ./test/e2e/...

.PHONY: chaos
chaos: up ## Restart the storage layer under load and prove nothing accepted was lost.
	go test -tags chaos -count=1 -timeout 15m ./test/chaos/...

.PHONY: clean
clean: ## Remove build output and the virtual environment.
	rm -rf $(BUILD_DIR) $(VENV)
