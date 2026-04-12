package main

import (
	"context"
	"log"

	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/app"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/telemetry"
)

func main() {
	// Root context for telemetry
	ctx := context.Background()

	// 📊 Initialize Telemetry (Jaeger)
	shutdown, err := telemetry.Init(ctx, telemetry.Config{
		ServiceName: "taskflow-api",
		JaegerURL:   "jaeger:4317",
	})
	if err != nil {
		log.Fatalf("Failed to initialize telemetry: %v", err)
	}
	defer shutdown()

	app.Init()
}
