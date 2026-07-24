# Repository Guidelines

## Project Structure & Module Organization

This repository is split into separate frontend and backend workspaces:

- `backend/` contains the Go API service built with Gin and Ent.
- `backend/cmd/api/` is the API entry point.
- `backend/internal/` contains private backend packages.
- `backend/ent/schema/` defines the stock, sector, and stock-sector data model.
- `frontend/` contains the React + TypeScript management UI built with Mantine.
- `frontend/src/api/`, `frontend/src/types/`, and `frontend/src/components/` hold API clients, domain types, and reusable UI.

Keep frontend and backend code in their own folders. Do not place Go server code under `frontend/` or React code under `backend/`.

## Build, Test, and Development Commands

Run commands from the relevant workspace:

- `cd backend && go mod tidy` resolves backend dependencies.
- `cd backend && go generate ./ent` generates Ent code from schemas.
- `cd backend && docker compose up -d` starts local PostgreSQL when Docker is running.
- `cd backend && go run ./cmd/api` starts the API server on port `8080`.
- `cd frontend && npm install` installs frontend dependencies.
- `cd frontend && npm run dev` starts the Vite dev server on port `5173`.
- `cd frontend && npm run build` type-checks and builds the frontend.

## Coding Style & Naming Conventions

Use `gofmt` for Go files and idiomatic package names such as `config`, `server`, and `httpapi`. Keep backend-only packages under `internal/`. In TypeScript, use strict types, `PascalCase` for React components, `camelCase` for variables and functions, and domain names such as `Stock` and `Sector`. Use `sector` consistently; do not reintroduce generic `tag` naming.

## Testing Guidelines

Backend tests should live beside the Go package they exercise and use `_test.go` filenames. Frontend tests are not configured yet; add a documented test runner before introducing UI test files. New data-model work should cover A-share code validation, sector depth limits, globally unique sector names, and duplicate stock-sector relations.

## Commit & Pull Request Guidelines

Git history currently contains only `Initial commit`, so no detailed convention has been established. Use short, imperative commit subjects such as `Add sector schema` or `Create frontend shell`. Pull requests should describe the change, list validation commands run, link related issues when available, and include screenshots for UI-facing changes.

## Agent-Specific Instructions

Before editing, inspect the current tree and avoid overwriting user changes. Preserve the frontend/backend boundary. `AGENTS.md` should not be replaced wholesale without explicit user approval.
