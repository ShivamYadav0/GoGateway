# GoAuth

GoAuth is a modern Go microservice example built with Gin, GORM, Redis cache, Kafka event streaming, JWT authentication, and PostgreSQL. It demonstrates a simple API gateway pattern with user authentication, product creation, caching, and background outbox relay processing.

## Features

- JWT-based authentication and protected routes
- PostgreSQL persistence using GORM
- Redis cache for fast product reads
- Kafka event publishing with an outbox relay pattern
- Bcrypt password hashing for secure user credentials
- Docker Compose stack for local development
- Unit test coverage for authentication flows

## Project Structure

- `cmd/api/main.go` — application entry point and dependency wiring
- `internal/auth` — JWT authentication middleware
- `internal/handlers` — HTTP handlers for auth and product routes
- `internal/cache` — Redis cache helper
- `internal/models` — data models for users, products, and outbox events
- `internal/repository` — database repository layer and mocks
- `internal/queue` — Kafka producer, consumer, and outbox relay logic
- `internal/test` — unit tests

## Requirements

- Go 1.21+
- Docker & Docker Compose
- Optional: make or shell access for local commands

## Local Setup

1. Clone repository

```bash
git clone https://github.com/ShivamYadav0/GoAuth.git
cd GoAuth
```

2. Build the application

```bash
go build ./cmd/api/main.go
```

3. Run the full stack with Docker Compose

```bash
docker compose up --build
```

4. Open the API at:

```text
http://localhost:8080
```

## Environment Variables

The service supports these variables:

- `PORT` — HTTP server port (default: `8080`)
- `DATABASE_URL` — PostgreSQL DSN
- `REDIS_URL` — Redis address (default: `localhost:6379`)
- `KAFKA_BROKERS` — Kafka broker list (default: `localhost:9092`)
- `JWT_SECRET` — JWT signing secret

## API Endpoints

### Public

- `POST /register` — register a new user
- `POST /login` — login and receive a JWT token

### Protected

- `GET /api/v1/profile` — returns the authenticated user profile
- `POST /api/v1/products` — create a product and enqueue an event
- `GET /api/v1/products/:id` — retrieve a product; uses cache first

## Example Requests

Register a user:

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user1","password":"password123"}'
```

Login:

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"user1","password":"password123"}'
```

Use the returned token:

```bash
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer <TOKEN>"
```

## Running Tests

```bash
go test ./...
```

## Notes

- The project uses an outbox relay pattern to safely publish events to Kafka after database writes.
- The Redis cache is used as a cache-aside layer for product reads.
- Passwords are hashed with bcrypt before storage.

## License

This repository is open source and available for experimentation and learning.


A modern Go-based API gateway with authentication, caching, and event-driven architecture using Kafka.

## Features

- JWT-based authentication with bcrypt password hashing
- Product management with caching (Redis)
- Event-driven architecture with Kafka and outbox pattern
- PostgreSQL database with GORM
- Docker containerization
- Graceful shutdown

## Architecture

- **API Layer**: Gin framework for HTTP routing
- **Auth**: JWT tokens with middleware
- **Cache**: Redis for product caching
- **Queue**: Kafka for event publishing with outbox pattern
- **Database**: PostgreSQL with GORM ORM

## Quick Start

1. Clone the repository
2. Run with Docker Compose:
   ```bash
   docker-compose up --build
   ```
3. The API will be available at `http://localhost:8080`

## API Endpoints

- `POST /register` - Register a new user
- `POST /login` - Login and get JWT token
- `GET /api/v1/profile` - Get user profile (requires auth)
- `POST /api/v1/products` - Create a product (requires auth)
- `GET /api/v1/products/:id` - Get a product (requires auth, cached)

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_URL` - Redis address (default: localhost:6379)
- `KAFKA_BROKERS` - Kafka brokers (default: localhost:9092)
- `JWT_SECRET` - JWT signing secret

## Development

Run locally:
```bash
go mod tidy
go run cmd/api/main.go
```

Run tests:
```bash
go test ./...

To run a specific file
go test -v --inside test folder
```

```bash
# For creating a test db
docker run -d \
  -e POSTGRES_USER=test \
  -e POSTGRES_PASSWORD=test \
  -e POSTGRES_DB=test_db \
  -p 5433:5432 postgres:16-alpine

```

## Simulation

Use the provided `simulate.sh` script to test the API endpoints.
