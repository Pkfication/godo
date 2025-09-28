# Todo API

A production-grade REST API for managing todos, built with Go, PostgreSQL, and Docker.

## Features

- **CRUD Operations**: Create, read, update, and delete todos
- **RESTful API**: Clean HTTP endpoints following REST conventions
- **Database Migrations**: Automated database schema management with Goose
- **Docker Support**: Full containerization with docker-compose
- **Graceful Shutdown**: Proper server shutdown handling
- **Health Checks**: Built-in health monitoring
- **Production Ready**: Error handling, logging, and best practices

## Tech Stack

- **Go 1.22+**: Programming language
- **PostgreSQL**: Database
- **sqlx**: Database interaction library
- **chi**: HTTP router
- **goose**: Database migrations
- **Docker**: Containerization

## Project Structure

```
todo-api/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── db/
│   │   ├── migrations/         # Database migrations
│   │   └── postgres.go         # Database connection
│   ├── todo/
│   │   ├── handler.go          # HTTP handlers
│   │   ├── repository.go       # Data access layer
│   │   └── service.go          # Business logic
│   └── server/
│       └── server.go           # HTTP server setup
├── go.mod                      # Go module definition
├── go.sum                      # Go module checksums
├── Dockerfile                  # Docker image definition
├── docker-compose.yml          # Multi-container setup
├── Makefile                    # Development commands
├── env.example                 # Environment variables template
└── README.md                   # This file
```

## Quick Start

### Prerequisites

- Go 1.22 or higher
- Docker and Docker Compose
- Make (optional, for using Makefile commands)

### 1. Clone and Setup

```bash
git clone <repository-url>
cd todo-api
make setup
```

### 2. Start with Docker Compose

```bash
# Start all services (API + PostgreSQL)
make docker-compose-up

# Or start only the database for local development
make dev
```

### 3. Run Migrations (if not using docker-compose)

```bash
make migrate-up
```

### 4. Start the API

```bash
# With Docker
make docker-run

# Or locally
make run
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Health Check

- `GET /health` - Check API health status

### Todos

- `POST /api/v1/todos` - Create a new todo
- `GET /api/v1/todos` - Get all todos
- `GET /api/v1/todos/{id}` - Get a specific todo
- `PUT /api/v1/todos/{id}` - Update a todo
- `DELETE /api/v1/todos/{id}` - Delete a todo

## API Usage Examples

### Create a Todo

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go",
    "description": "Study Go programming language"
  }'
```

### Get All Todos

```bash
curl http://localhost:8080/api/v1/todos
```

### Update a Todo

```bash
curl -X PUT http://localhost:8080/api/v1/todos/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go Advanced",
    "is_done": true
  }'
```

### Delete a Todo

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/{id}
```

## Development

### Available Make Commands

```bash
# Development
make run              # Run the application locally
make dev              # Start development environment
make build            # Build the application
make test             # Run tests
make test-coverage    # Run tests with coverage
make lint             # Run linter
make fmt              # Format code

# Database
make migrate-up       # Run migrations up
make migrate-down     # Run migrations down
make migrate-status   # Show migration status
make migrate-create   # Create new migration

# Docker
make docker-build     # Build Docker image
make docker-run       # Run Docker container
make docker-compose-up    # Start all services
make docker-compose-down  # Stop all services
make docker-compose-logs  # Show logs

# Setup
make setup            # Setup development environment
make check-deps       # Check dependencies
make health           # Check API health
```

### Environment Variables

Copy `env.example` to `.env` and customize:

```bash
cp env.example .env
```

Available variables:

- `SERVER_PORT`: API server port (default: 8080)
- `SERVER_HOST`: API server host (default: 0.0.0.0)
- `DATABASE_URL`: PostgreSQL connection string

### Database Migrations

Migrations are located in `internal/db/migrations/`. Use goose to manage them:

```bash
# Create a new migration
make migrate-create NAME=add_user_table

# Run migrations
make migrate-up

# Rollback migrations
make migrate-down

# Check migration status
make migrate-status
```

## Production Deployment

### Docker Deployment

1. Build the production image:

```bash
make prod-build
```

2. Deploy with docker-compose:

```bash
docker-compose up -d
```

### Environment Configuration

For production, ensure you have:

- Secure database credentials
- Proper CORS configuration
- SSL/TLS termination
- Logging and monitoring
- Health check endpoints

## Database Schema

The `todos` table includes:

- `id`: UUID primary key
- `title`: Todo title (required, max 255 chars)
- `description`: Todo description (optional, max 1000 chars)
- `is_done`: Completion status (boolean)
- `created_at`: Creation timestamp
- `updated_at`: Last update timestamp

## Error Handling

The API returns consistent error responses:

```json
{
  "error": "Error type",
  "message": "Detailed error message"
}
```

Common HTTP status codes:

- `200`: Success
- `201`: Created
- `400`: Bad Request
- `404`: Not Found
- `500`: Internal Server Error

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run the test suite
6. Submit a pull request

## License

This project is licensed under the MIT License.
