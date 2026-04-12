# TaskFlow

TaskFlow is a robust, minimal but real task management system built with **Go** and **PostgreSQL**. It features a secure RESTful API, relational data modeling, and an observability-first architecture. This project was developed as a submission for the TaskFlow engineering assignment.

## 1. Overview

TaskFlow allows users to manage projects and tasks efficiently. It represents a production-ready approach to task management with mandatory authentication, structured logging, and automated infrastructure setup.

**Core Tech Stack:**
- **Language:** Go 1.25
- **Database:** PostgreSQL 16
- **Architecture:** Modular Clean Architecture (Repository-UseCase-Delivery)
- **Framework:** [Flux](https://github.com/ocuris/flux) (Custom high-performance Go framework)
- **ORM:** GORM (v2)
- **Migrations:** Goose (Automated SQL migrations)
- **Logging:** Standard Library `slog` (No 3rd-party logging dependencies)
- **Telemetry:** OpenTelemetry with Jaeger (Self-hosted)

---

## 2. Architecture Decisions

### Structure
I followed a **Modular Clean Architecture** pattern combined with **Repository-UseCase-Delivery** separation.
- `cmd/api`: The application entry point.
- `internal/app`: Centralized dependency injection and graceful shutdown logic.
- `internal/config`: Singleton configuration management using `envconfig` for type-safe environment access.
- `internal/dto`: Data Transfer Objects (DTOs) used to decouple the external API surface from internal domain models.
- `internal/modules`: Domain-specific logic isolated into `auth`, `projects`, and `tasks`.
- `database/migrations`: Timestamp-based SQL migrations managed by **Goose**.
- `database/seeders`: Standalone SQL seed scripts for pre-populating the environment.

### Key Decisions & Tradeoffs
- **DTO Layer:** I implemented a dedicated DTO layer for all requests and responses. This ensures that internal database changes (models) don't accidentally break the public API and allows for granular control over JSON serialization.
- **SQL Migrations over Auto-Migrate:** I used Goose for SQL-based migrations to maintain precise control over the database schema, which is essential for relational integrity and production reliability.
- **Container-First Development:** The entire stack, including observability tools like Jaeger and Prometheus (via OTEL), is containerized. This ensures a consistent environment for both development and review.
- **Structured Error Handling:** Errors are handled via a centralized context wrapper that ensures consistent JSON responses for all failure scenarios.
- **Standard Library Logging (`slog`):** To minimize dependencies and adhere to modern Go best practices, I used the built-in `log/slog` package for structured, JSON-formatted logging. This replaces the need for 3rd-party libraries like Zap or Logrus while providing same-tier performance and observability.
- **Performance:** Leveraging the Flux framework allows for high-throughput request handling with minimal overhead.

---

## 3. Running Locally

Ensure you have **Docker** and **Docker Compose** installed.

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/rohanchauhan02/taskflow-rohanchauhan
    cd taskflow
    ```

2.  **Setup Environment:**
    ```bash
    cp .env.example .env
    ```

3.  **Start the services:**
    ```bash
    make up
    ```
    *This command builds the API image and starts all services (PostgreSQL, Jaeger, OTEL Collector, etc.) in the background.*

4.  **Verify Services:**
    - **API Endpoint:** [http://localhost:8080](http://localhost:8080)
    - **Interactive Documentation (Swagger):** [http://localhost:8080/docs](http://localhost:8080/docs)
    - **OpenAPI JSON Schema:** [http://localhost:8080/openapi.json](http://localhost:8080/openapi.json)

---

## 4. Running Migrations

Migrations and Seed data run **automatically** on container startup. To manage them manually:
```bash
# Apply up migrations
make migrate-up

# Rollback migrations
make migrate-down

# Re-seed the database
make seed
```

---

## 5. Test Credentials

You can use the following credentials to log in immediately:

- **Email:** `test@example.com`
- **Password:** `password123`

**Sample Project ID:** `550e8400-e29b-41d4-a716-446655440001` (Auto-seeded)

---

## 6. API Reference

### Authentication
- `POST /auth/register`: Register a new user.
- `POST /auth/login`: Exchange credentials for a JWT token (24h expiry).

### Projects
- `GET /projects`: List all accessible projects. Supports pagination `?page=1&limit=10`.
- `POST /projects`: Create a new project.
- `GET /projects/:id`: Get project details and tasks.
- `PATCH /projects/:id`: Update project details (Owner only).
- `DELETE /projects/:id`: Delete project and tasks (Owner only).
- `GET /projects/:id/stats`: Get task counts by status and assignee.

### Tasks
- `GET /projects/:id/tasks`: List tasks with filters (`?status=todo`, `?assignee=uuid`).
- `POST /projects/:id/tasks`: Create a new task in a project.
- `PATCH /tasks/:id`: Update task title, status, priority, or assignee.
- `DELETE /tasks/:id`: Delete a task (Owner/Creator only).

---

## 7. What I'd Do With More Time

1.  **Full Stack Frontend:** Complete the React/TypeScript frontend implementation with shadcn/ui and Radix components.
2.  **Advanced Error Logic:** Implement more granular error mapping in the delivery layer to distinguish between Validation (400), Authorization (403), and Resource Exhaustion.
3.  **Integration Testing:** Add a comprehensive integration test suite using `go-testcontainers` to mock the PostgreSQL database and verify JWT middleware logic.
4.  **Real-Time Subscriptions:** Integrate WebSockets or Server-Sent Events (SSE) to provide live task status updates across multiple clients.
5.  **Optimistic UI:** Implement optimistic updates on the frontend (once built) for status changes to ensure a snappy user experience.
6.  **Production Hardening:** Add rate limiting, TLS support (via a reverse proxy like Caddy/Nginx), and more comprehensive health check probes.
