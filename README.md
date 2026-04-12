# TaskFlow

TaskFlow is a robust, minimal task management system built with Go. This project was developed as part of an engineering take-home assignment.

## 1. Overview

TaskFlow allows users to manage projects and tasks efficiently. It features a RESTful API with secure JWT authentication, relational data modeling with PostgreSQL, and high-fidelity observability.

**Tech Stack:**
- **Backend:** Go 1.25
- **Database:** PostgreSQL 16
- **Tracing:** OpenTelemetry (OTel) + Jaeger
- **Static Analysis:** SonarQube
- **Admin Tools:** pgAdmin 4
- **Framework:** Flux (Custom high-performance Go framework)
- **Data Access:** GORM with OTel instrumentation
- **Authentication:** JWT (HS256) with bcrypt hashing
- **Containerization:** Docker & Docker Compose

## 2. Infrastructure & Observability

This project includes a complete monitoring and quality stack:

- **Jaeger ([http://localhost:16686](http://localhost:16686))**: Visualizes performance traces. You can see how long every API request and SQL query takes.
- **SonarQube ([http://localhost:9000](http://localhost:9000))**: Self-hosted code quality and security analysis.
- **pgAdmin ([http://localhost:5050](http://localhost:5050))**: Web-based interface for managing the PostgreSQL databases.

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

3.  **Start all services:**
    ```bash
    make up
    ```
    The API will be available at `http://localhost:8080`.
    Interactive Documentation: `http://localhost:8080/docs`

## 4. Makefile Commands

| Command | Description |
| :--- | :--- |
| `make up` | Build and start all services in detached mode |
| `make logs` | Follow the API application logs |
| `make test` | Run all unit tests locally |
| `make sonar-up` | Start the SonarQube infrastructure |
| `make sonar-scan` | Run a code quality scan (requires `SONAR_TOKEN`) |
| `make reset` | **Wipe all data** and restart the entire stack fresh |

## 5. Test Credentials

The database is pre-seeded with a test user:
- **Email:** `test@example.com`
- **Password:** `password123`
- **Project ID:** `550e8400-e29b-41d4-a716-446655440001`

## 6. API Reference

### Authentication
- `POST /auth/register`: Register with name, email, password.
- `POST /auth/login`: Exchange credentials for a JWT.

### Projects
- `GET /projects`: List projects owned or assigned. Supports `?page=` and `?limit=`.
- `POST /projects`: Create a new project.
- `GET /projects/:id/stats`: Get task counts by status and assignee.

### Tasks
- `GET /projects/:id/tasks`: List tasks with filters for status and assignee.
- `POST /projects/:id/tasks`: Add a task to a project.
- `PATCH /tasks/:id`: Update task status/priority.
- `DELETE /tasks/:id`: Remove a task.

---
*Developed as a high-fidelity coding demonstration.*
