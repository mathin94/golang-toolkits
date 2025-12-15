package echo

import (
	"time"

	"github.com/labstack/echo/v4"
)

// Logger interface for traffic logging
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
}

// TrafficLogger is traffic logger middleware for Echo framework
type TrafficLogger struct {
	logger Logger
}

// NewTrafficLogger creates a new traffic logger middleware
//
// Example:
//
//	logger := echo.NewTrafficLogger(yourLogger)
//	e.Use(logger.Handler())
func NewTrafficLogger(logger Logger) *TrafficLogger {
	return &TrafficLogger{
		logger: logger,
	}
}

// Handler returns Echo middleware handler
func (tl *TrafficLogger) Handler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Process request
			err := next(c)

			duration := time.Since(start)

			tl.logger.Info("HTTP Request",
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"query", c.Request().URL.RawQuery,
				"status", c.Response().Status,
				"duration_ms", duration.Milliseconds(),
				"ip", c.RealIP(),
				"user_agent", c.Request().UserAgent(),
			)

			return err
		}
	}
}

// SimpleTrafficLogger is a simple traffic logger
type SimpleTrafficLogger struct{}

// NewSimpleTrafficLogger creates a simple traffic logger
func NewSimpleTrafficLogger() *SimpleTrafficLogger {
	return &SimpleTrafficLogger{}
}

// Handler returns Echo middleware handler
func (stl *SimpleTrafficLogger) Handler() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Process request
			err := next(c)

			duration := time.Since(start)

			// Simple log format
			println(time.Now().Format("2006-01-02 15:04:05"),
				c.Request().Method,
				c.Request().URL.Path,
				c.Response().Status,
				duration.String())

			return err
		}
	}
}
