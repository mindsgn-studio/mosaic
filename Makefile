SHELL := /bin/sh
.DEFAULT_GOAL := help
.PHONY: fmt-check help setup dev check fmt vet test test-go test-web test-tools e2e demos build deploy version new-component

help: ## List the targets
	@grep -E '^[a-z0-9-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

setup: ## Install everything (Go modules and the website's npm packages)
	go mod tidy
	cd website && npm install

dev: ## Run the docs website with live reload
	cd website && npm run dev

fmt: ## Format the Go code
	gofmt -w .

vet: ## Go vet
	go vet ./...

test-go: ## Go unit tests
	go test ./...

test-web: ## Website type-check and unit tests
	cd website && npm run typecheck && npm test

test-tools: ## Scaffolder tests
	node --test "tools/*.test.mjs"

test: test-go test-web test-tools ## Every unit test

e2e: ## End-to-end tests (builds the site, runs Playwright)
	cd website && npm run e2e

demos: ## Build every example to WebAssembly for the docs site
	sh scripts/build-demo.sh --all

build: demos ## Build the demos and the website (website/dist)
	cd website && npm run build

check: fmt-check vet test e2e ## Everything CI runs

fmt-check:
	@test -z "$$(gofmt -l .)" || { echo "Run make fmt. Unformatted:"; gofmt -l .; exit 1; }

deploy: build ## Build everything and deploy to Cloudflare
	cd website && npx wrangler deploy

version: ## Print the current version
	@cat VERSION

new-component: ## Scaffold one: make new-component ARGS='ripple --package ripple --func Ripple --title "Ripple" --origin-url https://...'
	node tools/new-component.mjs $(ARGS)
