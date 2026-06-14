# ChunkVault

A distributed file storage REST API built with Go. Files are split into chunks before being stored in MinIO object storage, with metadata persisted in PostgreSQL.

## Features

- **Chunked upload** — files are split into configurable-size chunks before storage
- **File versioning** — every upload creates a new version, previous versions are retained
- **Share links** — generate public links with optional password, expiry, and download limits
- **JWT authentication** — stateless auth with configurable expiry
- **Storage balancing** — chunks are routed to the least-used storage node
- **Soft delete** — deleted files are recoverable at the database level

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.25 |
| Framework | Gin |
| Database | PostgreSQL (via GORM) |
| Object Storage | MinIO (S3-compatible) |
| Auth | JWT (golang-jwt) |

## Project Structure

```
.
├── cmd/api/          # Entry point & dependency wiring
├── internal/
│   ├── api/          # Router, handlers, middleware
│   ├── config/       # Config loader (viper)
│   ├── database/     # DB connection & auto-migrate
│   ├── dto/          # Request structs
│   ├── model/        # GORM models
│   ├── repository/   # DB access layer
│   ├── service/      # Business logic
│   └── validator/    # Custom validator
└── pkg/
    ├── chunker/      # File splitting logic
    ├── hasher/       # SHA-256 utilities
    ├── jwt/          # Token generation & validation
    ├── response/     # Unified API response format
    └── storage/      # MinIO client abstraction
```

## Getting Started

### Prerequisites

- Go 1.25+
- PostgreSQL 
- MinIO running locally or remote

### Run MinIO with Docker

```bash
docker run -p 9000:9000 -p 9001:9001 \
  -e MINIO_ROOT_USER=minioadmin \
  -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data --console-address ":9001"
```

### Setup

```bash
# Clone
git clone https://github.com/username/chunkvault.git
cd chunkvault

# Copy env and fill in your values
cp .env.example .env

# Run (auto-migrates DB on startup)
go run ./cmd/api
```

### Environment Variables

| Variable | Description | Default |
|---|---|---|
| `PORT` | HTTP port | `8080` |
| `APP_ENV` | Environment name | `development` |
| `DB_DSN` | PostgreSQL connection string | — |
| `JWT_SECRET` | Secret key for signing tokens | — |
| `JWT_EXPIRE_HOUR` | Token lifetime in hours | `24` |
| `MINIO_ENDPOINT` | MinIO host:port | — |
| `MINIO_ACCESS_KEY` | MinIO access key | — |
| `MINIO_SECRET_KEY` | MinIO secret key | — |
| `MINIO_BUCKET` | Bucket name | `file-storage` |
| `MINIO_USE_SSL` | Use TLS for MinIO | `false` |
| `CHUNK_SIZE_BYTES` | Chunk size per split | `5242880` (5 MB) |
| `REPLICA_COUNT` | Target chunk replicas | `2` |

## API Reference

### Auth

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/auth/register` | Register a new user |
| `POST` | `/auth/login` | Login and receive JWT |

**Register**
```json
POST /auth/register
{
  "email": "user@example.com",
  "password": "password123",
  "display_name": "Budi"
}
```

**Login**
```json
POST /auth/login
{
  "email": "user@example.com",
  "password": "password123"
}
```
Response: `{ "token": "<jwt>" }`

---

### Files

All endpoints below require `Authorization: Bearer <token>` header.

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/files/upload` | Upload a file (multipart/form-data) |
| `GET` | `/api/files` | List files owned by the authenticated user |
| `GET` | `/api/files/:id/download` | Download the latest version of a file |
| `DELETE` | `/api/files/:id` | Soft-delete a file |

**Upload**
```bash
curl -X POST /api/files/upload \
  -H "Authorization: Bearer <token>" \
  -F "file=@/path/to/file.pdf"
```

---

### Share Links

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `POST` | `/api/files/:id/share` | Required | Create a share link |
| `DELETE` | `/api/files/share/:token` | Required | Revoke a share link |
| `GET` | `/s/:token` | Public | Access a shared file |

**Create share link**
```json
POST /api/files/:id/share
{
  "permission": "read",
  "password": "optional-password",
  "expires_in_seconds": 3600,
  "max_downloads": 10
}
```

**Access shared file**
```
GET /s/<token>
GET /s/<token>?password=optional-password
```

## Running Tests

```bash
# All tests
go test ./...

# Handler tests only
go test ./internal/api/handler/... -v

# Middleware tests only
go test ./internal/api/middleware/... -v
```

Tests use mocked services — no database or MinIO connection required.
