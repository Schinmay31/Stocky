# Stocky

## Overview

Stocky is a small backend service for managing stock reward events, transactions and ledger entries. It uses Postgres for persistence, Redis for queueing reward processing jobs, GORM as the ORM, and Gin as the HTTP framework.

## Architecture

- API (cmd/api): HTTP server exposing endpoints (e.g. `/api/v1/reward`). Receives reward requests and enqueues background jobs.
- Worker (cmd/worker): Background worker that dequeues reward jobs and processes them (creates transactions, ledger entries, updates reward status).
- Internal layers:
	- `internal/handler`: HTTP handlers and request validation.
	- `internal/service`: Business logic (reward processing, transactions, retries).
	- `internal/repository`: Data access layer (repositories for rewards, transactions, ledger, portfolio, prices).
	- `internal/model`: GORM models representing DB tables.
- pkg/queue/redis: Simple Redis-backed queue abstraction used by both API and worker.

Infrastructure used:
- Postgres (persistent storage)
- Redis (queue)
- GORM (ORM)
- Gin (HTTP)

## Models (high level)

- `User` — stores user id, name and created time.
- `RewardEvent` — represents a reward issued to a user (id, user_id, stock symbol, units, status, request id, timestamps).
- `Transaction` — financial transaction created when processing a reward (price, fees, total amounts).
- `LedgerEntry` — double-entry ledger records for accounting (account name, debit/credit, amount).
- `PortfolioHolding` — user's holdings per stock (units, avg buy price).
- `StockPrice` / `StockPriceHistory` — current price and historical snapshots.

See `internal/model/model.go` for concrete field definitions and GORM tags.

## Typical Flow (request → completed)

1. Client calls POST `/api/v1/reward` with JSON `{ userId, stockSymbol, units, requestId }`.
2. Handler validates input and calls `service.NewRewardService(...).CreateRewardFromRequest(...)`.
3. Service inserts a `RewardEvent` row with `PENDING` status and enqueues the reward id into Redis.
4. Worker(s) (running `cmd/worker`) poll Redis for reward IDs.
5. For each reward id the worker:
	 - Loads the `RewardEvent` from DB.
	 - Updates status to `PROCESSING`.
	 - Fetches price (currently mocked) and computes fees.
	 - Creates a `Transaction` record and multiple `LedgerEntry` rows (debits and a credit) inside a DB transaction.
	 - On success, updates the reward status to `COMPLETED`. On failure, updates to `FAILED` and may retry.

## quick setup (quick)

1. Install Go (1.20+ recommended) and add `C:\Go\bin` and `%USERPROFILE%\go\bin` to PATH.
2. Install Postgres and Redis and set `DB_URL` and `REDIS_URL` in `.env`.
3. From project root:
```powershell
go mod tidy
go run cmd/api/main.go
```


- HTTP entry points: `cmd/api/main.go` and `internal/handler`.
- Business logic: `internal/service/reward_service.go`.
- Repository implementations: `internal/repository/*.go`.
- Models: `internal/model/model.go`.
- Redis queue: `pkg/queue/redis/queue.go`.
