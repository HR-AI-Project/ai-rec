SHELL := /bin/bash

.PHONY: setup server-setup client-setup build server-build client-build dev dev-down swagger clean

setup: server-setup client-setup ## Install Go and Node dependencies

server-setup:
	cd server && go mod download

client-setup:
	cd client && npm install

build: server-build client-build ## Build both backend and frontend

server-build:
	cd server && go build ./...

client-build:
	cd client && npm run build

dev: ## Run backend and frontend together via Docker Compose
	docker compose up --build

dev-down: ## Stop dev stack
	docker compose down

swagger: ## Print location of the OpenAPI spec
	@echo "Swagger spec available at http://localhost:8080/docs/openapi.yaml"

clean: ## Clean build artifacts
	rm -rf client/node_modules client/dist
