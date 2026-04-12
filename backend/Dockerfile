# Build stage
FROM golang:1.25.9-bookworm AS builder

WORKDIR /app

# Using standard builder without extra apt-get calls to avoid network timeouts
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api

# Final stage - Using Distroless to avoid apt-get/apk networking issues
FROM gcr.io/distroless/static-debian12

WORKDIR /app/

# Copy the binary and necessary directories
COPY --from=builder /app/main /usr/local/bin/taskflow
COPY --from=builder /app/database ./database

# Expose port
EXPOSE 8080

# Command to run
CMD ["/usr/local/bin/taskflow"]
