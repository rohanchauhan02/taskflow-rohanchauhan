# TaskFlow

TaskFlow is a robust, minimal task management system built with Go. This project was developed as part of an engineering take-home assignment.

## 1. Overview

TaskFlow allows users to manage projects and tasks efficiently. It features a RESTful API with secure JWT authentication, relational data modeling with PostgreSQL, and structured logging.

**Tech Stack:**
- **Backend:** Go 1.25
- **Database:** PostgreSQL 16
- **Framework:** Flux (Custom high-performance Go framework)
- **Data Access:** GORM (Object Relational Mapper)
- **Authentication:** JWT (HS256) with bcrypt password hashing (cost 12)
- **Containerization:** Docker & Docker Compose
- **Migrations:** Goose (integrated into application startup via Go API)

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
- **Goose over GORM Auto-Migrate:** To maintain full control over the database schema, I used Goose for SQL-based migrations instead of GORM's auto-migration feature.
- **Integrated Setup:** Both migrations and seeders run automatically on application startup, providing a "zero-touch" developer experience.
- **Custom Logger:** Used a structured `slog`-based logger with specific prefixes (`POSTGRES`, `HTTP`, `MIGRATION`) for easier debugging.

## 3. Running Locally

Ensure you have **Docker** and **Docker Compose** installed.

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/rohanchauhan02/taskflow-rohanchauhan
    cd taskflow
    ```

2.  **Setup Environment:**
    ```bash
    cp backend/.env.example backend/.env
    ```

3.  **Start the services:**
    ```bash
    make run
    ```
    OR
    ```bash
    docker compose up --build
    ```
    The API will be available at `http://localhost:8080`.
    Interactive Documentation: `http://localhost:8080/docs`

## 4. Running Migrations

Migrations and Seeders run **automatically** on application startup. To manage them manually via the host, ensure `goose` is installed and run:
```bash
make migrate-up
```

## 5. Test Credentials

The database is pre-seeded with a test user:
- **Email:** `test@example.com`
- **Password:** `password123`
- **Project ID:** `550e8400-e29b-41d4-a716-446655440001` (Pre-seeded Project)

## 6. API Reference

### Authentication
- `POST /auth/register`: Register with name, email, password.
- `POST /auth/login`: Exchange credentials for a JWT.

### Projects
- `GET /projects`: List projects the current user owns, created, or is assigned tasks in.
- `POST /projects`: Create a new project.
- `GET /projects/:id`: Get project details and all its tasks.
- `PATCH /projects/:id`: Update name/description (Project Owner only).
- `DELETE /projects/:id`: Delete project and all its tasks (Project Owner only).
- `GET /projects/:id/stats`: Get task counts by status and by assignee.

### Tasks
- `GET /projects/:id/tasks`: List tasks — supports `?status=` and `?assignee=` filters.
- `POST /projects/:id/tasks`: Create a task within a project.
- `PATCH /tasks/:id`: Update task attributes (Owner/Creator only).
- `DELETE /tasks/:id`: Delete task (Project Owner or Task Creator only).

## 7. What I'd Do With More Time

1.  **Pagination:** Implement pagination on the `GET /projects` and `GET /projects/:id/tasks` endpoints.
2.  **Integration Tests:** Add a full test suite using `testcontainers-go` for database-backed integration testing.
3.  **Real-time Notifications:** Implement WebSockets to broadcast task updates to assigned members.
4.  **Audit Logs:** Add a global audit logging system to track who changed what in the project workspaces.
