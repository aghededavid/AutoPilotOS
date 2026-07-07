module github.com/autopilot-ai/autopilot

go 1.23

require (
	github.com/gofiber/fiber/v2 v2.52.6
	github.com/gofiber/contrib/websocket v1.3.2
	github.com/gofiber/contrib/otelfiber/v2 v2.2.0
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.7.2
	github.com/nats-io/nats.go v1.38.0
	github.com/redis/go-redis/v9 v9.7.0
	github.com/rs/zerolog v1.33.0
	github.com/sashabaranov/go-openai v1.36.1
	github.com/anthropics/anthropic-sdk-go v0.2.0-beta.3
	go.temporal.io/sdk v1.31.0
	go.opentelemetry.io/otel v1.33.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.33.0
	go.opentelemetry.io/otel/sdk v1.33.0
	go.opentelemetry.io/otel/trace v1.33.0
	golang.org/x/crypto v0.31.0
	github.com/go-playground/validator/v10 v10.23.0
	github.com/joho/godotenv v1.5.1
	github.com/prometheus/client_golang v1.20.5
	github.com/pressly/goose/v3 v3.24.1
	github.com/stretchr/testify v1.10.0
)
