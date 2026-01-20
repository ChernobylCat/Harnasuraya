# Harnasuraya Platform

**API-First Headless EdTech Infrastructure**

A unified educational ecosystem combining SaaS (B2B/B2C) and PaaS (B2D) capabilities.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     API Gateway (Go/Echo)                       │
├─────────────────┬─────────────────┬─────────────────────────────┤
│   Core-Admin    │  Studio-Engine  │       Play-Engine           │
│   (School OS)   │ (Content Factory)│   (Gamification Layer)     │
│      Go         │      Rust       │         Go                  │
├─────────────────┴─────────────────┴─────────────────────────────┤
│              PostgreSQL │ Redis │ ClickHouse                    │
└─────────────────────────────────────────────────────────────────┘
```

## Modules

### Core-Admin (School OS)
- Multi-tenant school management
- Rostering (Students, Teachers, Classes)
- Question Bank management
- Report Cards (L.P.T method)

### Studio-Engine (Content Factory)
- PDF/DOCX parsing with Rust
- OCR for scanned documents
- LaTeX formula extraction
- Structured JSON output

### Play-Engine (Gamification Layer)
- Real-time quiz rooms (Kahoot-style)
- WebSocket-based gameplay
- XP and leaderboards
- Avatar inventory system

## Tech Stack

| Layer | Technology |
|-------|------------|
| API Gateway | Go 1.23 + Echo |
| Parsing Engine | Rust |
| Real-time | Go + WebSockets + Redis Pub/Sub |
| Database | PostgreSQL 16 |
| Caching | Redis 7 |
| Analytics | ClickHouse |
| Object Storage | S3/MinIO |

## Getting Started

### Prerequisites

- Go 1.23+
- Rust 1.75+
- PostgreSQL 16+
- Redis 7+
- Docker (optional)

### Development Setup

```bash
# Clone the repository
cd harnasuraya

# Install Go dependencies
go mod download

# Build Rust library
cd studio-engine
cargo build --release
cd ..

# Run database migrations
psql -d harnasuraya < migrations/001_initial_schema.sql

# Start the gateway
go run cmd/gateway/main.go
```

### Environment Variables

```bash
# Database
DATABASE_URL=postgres://user:pass@localhost:5432/harnasuraya

# Redis
REDIS_URL=redis://localhost:6379

# Server
PORT=8080
JWT_SECRET=your-secret-key

# Storage
S3_BUCKET=harnasuraya-documents
S3_ENDPOINT=http://localhost:9000
```

## API Documentation

### Authentication

All API requests require authentication via:
- **Bearer Token** (JWT) for end-users
- **X-API-Key** header for developers

```bash
# End-user authentication
curl -H "Authorization: Bearer eyJhbGc..." https://api.harnasuraya.io/v1/...

# Developer API key
curl -H "X-API-Key: sk_live_abc123" https://api.harnasuraya.io/v1/...
```

### Core Endpoints

| Endpoint | Description |
|----------|-------------|
| `GET /v1/schools` | List authorized schools |
| `GET /v1/schools/:id/students` | List students |
| `POST /v1/parse` | Parse PDF/DOCX document |
| `GET /v1/parse/:job_id` | Get parse status |
| `POST /v1/games` | Create game room |
| `GET /v1/games/:code/ws` | WebSocket connection |

## License

MIT
