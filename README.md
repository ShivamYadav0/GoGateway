# GoGateway

A production-ready Go microservices reference implementation demonstrating:
- **Microservices architecture** with separate auth, product, and notification services
- **API Gateway** using NGINX for request routing
- **Event-driven design** with Kafka and outbox pattern
- **Caching** with Redis cache-aside pattern
- **Authentication** with JWT and bcrypt password hashing
- **Database** migration and persistence with PostgreSQL and GORM
- **Testing** with unit tests and mocks

## Overview

GoGateway splits the monolith into three independent microservices:

| Service | Port | Purpose |
|---------|------|---------|
| **auth** | 8081 | User registration, login, JWT token issuance |
| **product** | 8082 | Product CRUD, Redis caching, Kafka event publishing |
| **notification** | 8083 | Kafka consumer, event processing, notification handlers |
| **nginx** | 80 | Gateway proxy, request routing, unified entry point |

## Architecture

```
Client → NGINX Gateway (80)
           ├── /auth/* → Auth Service (8081)
           ├── /api/v1/* → Product Service (8082)
           └── /healthz → Notification Service (8083)
```

### Core Technologies

- **Go 1.21** with Gin framework
- **PostgreSQL** for persistence (users, products, outbox)
- **Redis** for caching (cache-aside pattern)
- **Kafka** for event publishing and consumption
- **NGINX** as API gateway
- **Docker Compose** for local orchestration

### Key Patterns

- **Outbox Pattern**: Product events safely published to Kafka via database transaction
- **Cache-Aside**: Products fetched from Redis first, fallback to database
- **API Gateway**: NGINX routes requests to backend services
- **Microservices**: Independent services with separate databases (shared for demo)

## Project Structure

```
.
├── cmd/
│   ├── api/main.go              # Legacy monolith (preserved)
│   ├── auth/main.go             # Auth service entrypoint
│   ├── product/main.go          # Product service entrypoint
│   └── notification/main.go     # Notification service entrypoint
├── internal/
│   ├── auth/                    # JWT middleware and token helpers
│   ├── cache/                   # Redis cache helpers
│   ├── handlers/                # HTTP request handlers (reusable)
│   ├── models/                  # Domain models (User, Product, Outbox)
│   ├── repository/              # Data access layer and mocks
│   ├── queue/                   # Kafka producer/consumer/relay
│   └── test/                    # Unit and integration tests
├── nginx/
│   └── nginx.conf               # Gateway configuration
├── docker-compose.yml           # Microservices orchestration
├── Dockerfile                   # Multi-service build (SERVICE arg)
└── README.md                    # This file
```

## Prerequisites

- **Go 1.21+** (for local development)
- **Docker & Docker Compose** (for running the stack)

## Quick Start

### 1. Clone and Navigate

```bash
git clone https://github.com/ShivamYadav0/GoGateway.git
cd GoGateway
```

### 2. Start the Full Stack

```bash
docker compose up --build
```

This will start:
- PostgreSQL database
- Redis cache
- Kafka broker
- Auth service (8081)
- Product service (8082)
- Notification service (8083)
- NGINX gateway (80)

### 3. Test the Gateway

```bash
curl http://localhost/api/v1/profile
# Output: {"error":"Unauthorized"}
```

## API Endpoints

### Auth Service

Register a new user:

```bash
curl -X POST http://localhost/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "password": "securepass123"
  }'
```

Login and get JWT token:

```bash
curl -X POST http://localhost/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "password": "securepass123"
  }'
# Output: {"token":"eyJhbGc..."}
```

### Product Service (Requires JWT)

Create a product:

```bash
TOKEN="<JWT_TOKEN_FROM_LOGIN>"

curl -X POST http://localhost/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "name": "Laptop",
    "price": 1299.99
  }'
```

Fetch a product (cached):

```bash
curl http://localhost/api/v1/products/1 \
  -H "Authorization: Bearer $TOKEN"

# First call: source=database
# Second call: source=cache
```

### Health Check

```bash
curl http://localhost/healthz
```

## Running Tests

### Quick Unit Tests

```bash
cd /workspaces/GoGateway
go test ./...
```

Run specific service tests:

```bash
go test ./internal/handlers
go test ./internal/repository
go test ./internal/test
```

### Comprehensive Test Scripts

This project includes automated test scripts for different scenarios:

#### 1. Integration Tests (Full Stack)

Test all services, gateway routing, caching, and event processing:

```bash
bash test-all.sh
```

**What it tests:**
- Service health checks (auth, product, notification)
- NGINX gateway routing
- User registration and login flow
- JWT token validation
- Product creation and retrieval
- Redis caching (database vs cache source)
- Kafka event publishing
- Protected endpoint authorization

#### 2. Docker Test Runner

Start stack, run integration tests, then cleanup:

```bash
bash run-tests.sh test
```

Additional commands:

```bash
bash run-tests.sh build       # Build Docker images
bash run-tests.sh up         # Start stack (keep running)
bash run-tests.sh down       # Stop stack
bash run-tests.sh clean      # Clean up all resources
bash run-tests.sh logs       # Follow stack logs
```

#### 3. Local Tests (No Docker)

Run unit tests, code formatting checks, and module verification:

```bash
bash test-local.sh
```

**What it tests:**
- Go code compilation
- Unit test suite
- Code formatting (gofmt)
- Go module verification
- Optional: Linting (if golangci-lint installed)

#### 4. CI/CD Test Runner

Comprehensive test for CI/CD pipelines:

```bash
bash test-ci.sh
```

**What it does:**
- Checks prerequisites (go, docker, docker-compose)
- Code quality checks (formatting, modules)
- Builds and unit tests
- Docker image builds
- Full integration tests
- Cleanup

### Manual Testing

Start the stack and run tests manually:

```bash
# Terminal 1: Start the stack
docker compose up --build

# Terminal 2: Run integration tests
bash test-all.sh

# Terminal 3: Check logs
docker compose logs -f

# Terminal 4: Manual curl tests
curl -X POST http://localhost/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

## Building Services Individually

The `Dockerfile` uses multi-stage builds and accepts a `SERVICE` build argument:

### Build Auth Service

```bash
docker build --build-arg SERVICE=auth -t gogateway-auth:latest .
```

### Build Product Service

```bash
docker build --build-arg SERVICE=product -t gogateway-product:latest .
```

### Build Notification Service

```bash
docker build --build-arg SERVICE=notification -t gogateway-notification:latest .
```

## Environment Variables

Configure services via environment variables or `.env` file:

| Variable | Default | Service | Purpose |
|----------|---------|---------|---------|
| `PORT` | varies | all | Service port |
| `DATABASE_URL` | (required) | auth, product | PostgreSQL DSN |
| `REDIS_URL` | redis:6379 | product | Redis address |
| `KAFKA_BROKERS` | kafka:9092 | product, notification | Kafka brokers |
| `JWT_SECRET` | secret-key | auth, product | JWT signing secret |

### Example `.env`

```env
DATABASE_URL=postgres://user:password@db:5432/gin_db?sslmode=disable
REDIS_URL=redis:6379
KAFKA_BROKERS=kafka:9092
JWT_SECRET=your-secret-key-2026
```

## Service Details

### Auth Service (8081)

Handles user authentication and JWT issuance.

**Features:**
- User registration with bcrypt password hashing
- Login with password verification
- JWT token generation with 24-hour expiry
- Health check endpoint

**Routes:**
- `POST /auth/register` — Register new user
- `POST /auth/login` — Login and get JWT
- `GET /healthz` — Service health

**Database:** PostgreSQL (users table)

### Product Service (8082)

Manages products with caching and event publishing.

**Features:**
- Product creation with atomic transactions
- Redis cache-aside pattern
- Kafka event publishing via outbox pattern
- JWT-protected endpoints

**Routes:**
- `POST /api/v1/products` — Create product (requires JWT)
- `GET /api/v1/products/:id` — Get product, cached (requires JWT)
- `GET /healthz` — Service health

**Database:** PostgreSQL (products, outbox tables)
**Cache:** Redis (product snapshots)
**Events:** Kafka (product_created topic)

### Notification Service (8083)

Consumes Kafka events and processes background tasks.

**Features:**
- Kafka consumer for product_created events
- Asynchronous event processing
- Health check endpoint

**Routes:**
- `GET /healthz` — Service health

**Events:** Consumes Kafka product_created topic

## Cleanup

Remove all containers and volumes:

```bash
docker compose down --volumes
```

Remove all GoGateway images:

```bash
docker rmi $(docker images | grep gogateway | awk '{print $3}')
```

## Development Workflow

### Local Development (No Docker)

```bash
# Terminal 1: Start PostgreSQL
docker run -d -e POSTGRES_PASSWORD=password -e POSTGRES_DB=gin_db -p 5432:5432 postgres:16-alpine

# Terminal 2: Start Kafka and Redis
docker run -d -p 9092:9092 apache/kafka:3.7.0
docker run -d -p 6379:6379 redis:alpine

# Terminal 3: Run auth service
go run cmd/auth/main.go

# Terminal 4: Run product service
go run cmd/product/main.go

# Terminal 5: Run notification service
go run cmd/notification/main.go
```

### Adding New Services

To add a new microservice:

1. Create `cmd/<service>/main.go`
2. Add service to `docker-compose.yml`
3. Add NGINX routing in `nginx/nginx.conf`
4. Update this README

## Performance Notes

- **Caching:** Product queries hit Redis first (10-minute TTL)
- **Events:** Kafka provides reliable event publishing with outbox transactional safety
- **Auth:** JWT validation happens on each protected request (middleware)
- **Scaling:** Each service can be scaled independently

## Known Limitations

- Shared database (production: separate per service)
- In-memory JWT secret (production: use secret manager)
- No authentication between services (production: use mTLS or service-to-service tokens)
- No distributed tracing (production: add OpenTelemetry)

## Testing Coverage

- Unit tests with mocks (`internal/test/auth_test.go`)
- Integration tests with real database
- Mock repository implementations for testing

## License

Open source for learning and experimentation. Use freely for educational purposes.

## Next Steps

- Add distributed tracing with OpenTelemetry
- Implement gRPC for inter-service communication
- Add API documentation with OpenAPI/Swagger
- Set up CI/CD pipeline with GitHub Actions
- Add metrics collection with Prometheus
- Implement circuit breakers for resilience
