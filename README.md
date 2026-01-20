# Harnasuraya

> **API-First Headless EdTech Infrastructure** - A unified educational ecosystem combining SaaS and PaaS capabilities.

---

**Harnasuraya** is the core infrastructure for a next-generation education platform. It combines a robust API gateway, a high-performance content parsing engine, and a real-time gamification layer.

## 🏗 Architecture

```mermaid
graph TD
    Client[Client Apps] --> Gateway[API Gateway]
    Gateway             --> Core[Core-Admin (School OS)]
    Gateway             --> Studio[Studio-Engine (Content)]
    Gateway             --> Play[Play-Engine (Game)]
```

### Modules
- **Core-Admin**    : Multi-tenant school management and rostering.
- **Studio-Engine** : Rust-based content factory for PDF/DOCX parsing.
- **Play-Engine**   : Real-time quiz handling with WebSockets.

## 🛠 Tech Stack

| Component    | Technology                 |
|--------------|----------------------------|
| **Gateway**  | Go 1.23 + Echo             |
| **Parsing**  | Rust + Tokio               |
| **Realtime** | Go + Redis Pub/Sub         |
| **Data**     | PostgreSQL 16 + ClickHouse |

## 🚀 Getting Started

### Prerequisites
- Go 1.23+
- Rust 1.75+
- Docker

### Run Services
```bash
# Start infrastructure
docker-compose up -d

# Run Gateway
go run cmd/gateway/main.go
```

## 📄 License
MIT
