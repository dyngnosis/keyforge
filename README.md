# Keyforge

API key management service built with Go, Gin, and GORM.

## Overview

Keyforge lets teams create, manage, and validate API keys through a web dashboard and a REST API. Keys are stored as SHA-256 hashes; the raw key is only shown once at creation time.

- Web dashboard for key creation, listing, and revocation
- API key authentication via `X-API-Key` header or `Authorization: Bearer`
- Per-key scopes and usage logging
- Audit trail for all key operations
- SQLite backend (easy to swap for Postgres)

## Setup

```bash
git clone https://github.com/dyngnosis/keyforge
cd keyforge
go mod tidy
go run main.go
```

The server starts on `http://localhost:8080`.

## API

Authenticate all API requests with your key:

```bash
# Validate a key
curl -H "X-API-Key: kf_..." http://localhost:8080/api/v1/keys/validate -X POST

# List keys belonging to the same user
curl -H "X-API-Key: kf_..." http://localhost:8080/api/v1/keys
```

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/keys/validate` | Validate the current key and return its scopes |
| GET | `/api/v1/keys` | List all keys for the authenticated user |

## Web Routes

| Path | Description |
|------|-------------|
| `GET /login` | Sign in |
| `GET /dashboard` | Overview with key counts |
| `GET /keys` | List keys |
| `GET /keys/new` | Create key form |
| `POST /keys/create` | Submit key creation |
| `GET /keys/:id` | Key detail and recent usage |
| `POST /keys/:id/revoke` | Revoke a key |
| `GET /audit` | Audit log |
