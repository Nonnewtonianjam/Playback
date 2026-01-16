# Incident Time Machine - Development Environment

## Overview

Local development infrastructure for the Incident Time Machine project.

## Architecture

```
┌─────────────────┐
│   Frontend      │ :3000
│   (Next.js)     │
└────────┬────────┘
         │
         ├─────────────┐
         │             │
┌────────▼────────┐  ┌▼──────────────┐
│  Query Engine   │  │   Playback    │
│   (REST API)    │  │  (WebSocket)  │
│     :8081       │  │     :8082     │
└────────┬────────┘  └┬──────────────┘
         │            │
         └──────┬─────┘
                │
      ┌─────────▼──────────┐
      │   Ingest Service   │
      │      (gRPC)        │
      │       :9090        │
      └─────────┬──────────┘
                │
    ┌───────────┼───────────┬──────────┐
    │           │           │          │
┌───▼────┐  ┌──▼─────┐  ┌──▼────┐  ┌──▼────┐
│ Click- │  │  NATS  │  │ MinIO │  │ Redis │
│ House  │  │  :4222 │  │ :9000 │  │ :6379 │
│ :8123  │  │        │  │       │  │       │
└────────┘  └────────┘  └───────┘  └───────┘
```

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+
- Make (optional but recommended)
- 8GB RAM minimum
- 10GB free disk space

## Quick Start

```bash
# Clone repository
git clone <repo>
cd incident-time-machine

# Start all services
make up

# View logs
make logs

# Open services:
# - ClickHouse: http://localhost:8123
# - MinIO Console: http://localhost:9001
# - Redis: localhost:6379
# - NATS: localhost:4222
```

## Services

| Service    | Port | Credentials          | Purpose                    |
|------------|------|----------------------|----------------------------|
| ClickHouse | 8123 | itm/itm_dev_pass    | Time-series event storage  |
| PostgreSQL | 5432 | itm/itm_dev_pass    | Metadata storage           |
| Redis      | 6379 | -                   | Caching layer              |
| NATS       | 4222 | -                   | Message streaming          |
| MinIO      | 9000 | minioadmin/minioadmin | Object storage (S3-compatible) |

## Common Tasks

### View Service Status
```bash
make ps
```

### View Logs
```bash
# All services
make logs

# Specific service
docker-compose logs -f clickhouse
```

### Access Database Clients
```bash
# ClickHouse
make shell-clickhouse

# PostgreSQL
make shell-postgres

# Redis
make shell-redis
```

### Reset Everything
```bash
make clean    # Removes all data volumes
make up       # Start fresh
```

## Troubleshooting

### Port Already in Use
```bash
# Find process using port
lsof -i :8123

# Kill process
kill -9 <PID>

# Or change port in docker-compose.yml
```

### Service Won't Start
```bash
# Check logs
docker-compose logs <service>

# Restart specific service
docker-compose restart <service>

# Rebuild image
docker-compose up -d --build <service>
```

### Out of Disk Space
```bash
# Clean Docker
docker system prune -a --volumes

# Start fresh
make clean && make up
```

### Services Unhealthy
```bash
# Check health
docker-compose ps

# Restart unhealthy service
docker-compose restart <service>
```

## Directory Structure

```
incident-time-machine/
├── docker-compose.yml      # Service definitions
├── Makefile               # Development commands
├── .env                   # Environment variables
├── .env.example           # Example configuration
├── init-scripts/          # Initialization scripts
│   ├── clickhouse-init.sql
│   ├── minio-init.sh
│   └── postgres-init.sql
├── data/                  # Volume mounts (git ignored)
│   ├── clickhouse/
│   ├── postgres/
│   ├── redis/
│   ├── nats/
│   └── minio/
└── README.md
```

## Next Steps

1. ✅ Infrastructure running
2. ⏳ Implement collection agent (Agent 2)
3. ⏳ Create database schema (Agent 3)
4. ⏳ Setup frontend (Agent 4)
