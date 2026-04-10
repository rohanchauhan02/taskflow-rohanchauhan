# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the application - correctly pointing to cmd/api/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata postgresql-client

WORKDIR /app/

# Copy the binary and necessary directories
COPY --from=builder /app/main /usr/local/bin/taskflow
COPY --from=builder /app/database ./database
COPY --from=builder /app/configs ./configs

# Expose port
EXPOSE 8080

# Command to run (migrations are handled in code via database.RunMigrations)
CMD ["/usr/local/bin/taskflow"]
