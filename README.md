# Stocky

A Go project for stock management.

## Project Structure

- `cmd/api`: Application entry point
- `internal`: Private application code
- `pkg`: Library code that's ok to use by external applications
- `postman`: API collection

## Getting Started

1. Copy `.env.example` to `.env`
2. Run `go mod download`
3. Run `go run cmd/api/main.go`
