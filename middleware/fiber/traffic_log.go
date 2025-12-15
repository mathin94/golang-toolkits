package fiber

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// Logger interface for traffic logging
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
}

// TrafficLogger is traffic logger middleware for Fiber framework
type TrafficLogger struct {
	logger Logger
}

// NewTrafficLogger creates a new traffic logger middleware
//
// Example:
//
//	logger := fiber.NewTrafficLogger(yourLogger)
//	app.Use(logger.Handler())
func NewTrafficLogger(logger Logger) *TrafficLogger {
	return &TrafficLogger{
		logger: logger,
	}
}

// Handler returns Fiber middleware handler
func (tl *TrafficLogger) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		duration := time.Since(start)

		tl.logger.Info("HTTP Request",
			"method", c.Method(),
			"path", c.Path(),
			"query", string(c.Request().URI().QueryString()),
			"status", c.Response().StatusCode(),
			"duration_ms", duration.Milliseconds(),
			"ip", c.IP(),
			"user_agent", c.Get("User-Agent"),
		)

		return err
	}
}

// SimpleTrafficLogger is a simple traffic logger
type SimpleTrafficLogger struct{}

// NewSimpleTrafficLogger creates a simple traffic logger
func NewSimpleTrafficLogger() *SimpleTrafficLogger {
	return &SimpleTrafficLogger{}
}

// Handler returns Fiber middleware handler
func (stl *SimpleTrafficLogger) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		duration := time.Since(start)

		// Simple log format
		println(time.Now().Format("2006-01-02 15:04:05"),
			c.Method(),
			c.Path(),
			c.Response().StatusCode(),
			duration.String())

		return err
	}
}
