# Brevity

A URL shortener service built with Go, Python, Redis, and PostgreSQL — running as a multi-container Docker application.

## Architecture

| Service  | Language | Port | Responsibility |
|----------|----------|------|----------------|
| redirect | Go       | 8080 | Handles short link redirects |
| admin    | Python   | 8000 | Manages links and click analytics |
| redis    | -        | 6379 | Stores short code → URL mappings |
| postgres | -        | 5432 | Persists click analytics |

The Go redirect service was chosen for its performance and low memory footprint. The Python FastAPI admin service was chosen for its productivity and automatic API documentation.

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [Go 1.26+](https://golang.org/dl/)
- [Python 3.13+](https://www.python.org/downloads/)

## Getting Started

Clone the repository:

```bash
git clone https://github.com/MarkShumway/brevity.git
cd brevity
```

Start all services:

```bash
docker compose up --build
```

## API Usage

### Create a short link
```bash
curl -X POST http://localhost:8000/links \
  -H "Content-Type: application/json" \
  -d '{"long_url": "https://www.example.com", "custom_code": "ex"}'
```

### Use a short link
```bash
http://localhost:8080/ex
```

### Get click stats
```bash
curl http://localhost:8000/links/ex/stats
```

### Delete a short link
```bash
curl -X DELETE http://localhost:8000/links/ex
```

### Health checks
```bash
curl http://localhost:8000/health
curl http://localhost:8080/health
```

## Auto-Generated API Docs
FastAPI generates interactive API documentation automatically. With the stack running, open:
```bash
http://localhost:8000/docs
```

## Project Structure
```bash
brevity/
├── docker-compose.yml
├── go.mod
├── go.sum
├── redirect-go/          # Go redirect service
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   └── handler.go
│   └── Dockerfile
└── admin-py/             # Python admin service
├── app/
│   ├── init.py
│   └── main.py
├── Dockerfile
└── requirements.txt
```

## Tech Stack
- **Go** — redirect service
- **Python / FastAPI** — admin API
- **Redis** — high-speed key-value store
- **PostgreSQL** — relational database
- **Docker Compose** — local orchestration
