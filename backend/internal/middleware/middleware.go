package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	appErr "github.com/autopilot-ai/autopilot/pkg/errors"
)

// RequestIDMiddleware generates a unique request ID for tracing.
func RequestIDMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Locals("request_id", requestID)
		c.Set("X-Request-ID", requestID)
		return c.Next()
	}
}

// RecoveryMiddleware recovers from panics and returns a structured error response.
func RecoveryMiddleware(log zerolog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				log.Error().
					Interface("panic", r).
					Str("path", c.Path()).
					Str("method", c.Method()).
					Msg("Recovered from panic")

				_ = c.Status(500).JSON(appErr.NewErrorResponse(
					appErr.NewInternalError(fmt.Errorf("panic: %v", r)),
				))
			}
		}()
		return c.Next()
	}
}

// LoggingMiddleware logs request details with structured fields.
func LoggingMiddleware(log zerolog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)
		status := c.Response().StatusCode()

		event := log.Info()
		if status >= 400 {
			event = log.Warn()
		}
		if status >= 500 {
			event = log.Error()
		}

		requestID, _ := c.Locals("request_id").(string)

		event.
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", status).
			Dur("duration", duration).
			Str("ip", c.IP()).
			Str("request_id", requestID).
			Str("user_agent", c.Get("User-Agent")).
			Msg("HTTP request")

		return err
	}
}

// CORSMiddleware configures CORS headers.
func CORSMiddleware(allowOrigins string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", allowOrigins)
		c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-ID")
		c.Set("Access-Control-Allow-Credentials", "true")
		c.Set("Access-Control-Max-Age", "86400")

		if c.Method() == "OPTIONS" {
			return c.SendStatus(204)
		}

		return c.Next()
	}
}

// RateLimitMiddleware implements a simple in-memory rate limiter.
// For production, use the Redis-backed rate limiter instead.
func RateLimitMiddleware(maxRequests int, window time.Duration) fiber.Handler {
	type client struct {
		count    int
		resetAt  time.Time
	}
	clients := make(map[string]*client)

	return func(c *fiber.Ctx) error {
		ip := c.IP()
		now := time.Now()

		cl, exists := clients[ip]
		if !exists || now.After(cl.resetAt) {
			clients[ip] = &client{count: 1, resetAt: now.Add(window)}
			return c.Next()
		}

		cl.count++
		if cl.count > maxRequests {
			c.Set("Retry-After", fmt.Sprintf("%d", int(cl.resetAt.Sub(now).Seconds())))
			return c.Status(429).JSON(appErr.NewErrorResponse(appErr.NewRateLimitError()))
		}

		return c.Next()
	}
}

// SecurityHeadersMiddleware adds standard security headers.
func SecurityHeadersMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Content-Security-Policy", "default-src 'self'")
		return c.Next()
	}
}
