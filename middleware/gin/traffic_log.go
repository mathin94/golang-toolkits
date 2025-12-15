package gin

import (
	"time"

	"github.com/gin-gonic/gin"
)

// Logger interface for traffic logging
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
}

// TrafficLogger is traffic logger middleware for Gin framework
type TrafficLogger struct {
	logger Logger
}

// NewTrafficLogger creates a new traffic logger middleware
//
// Example:
//
//	logger := gin.NewTrafficLogger(yourLogger)
//	router.Use(logger.Handler())
func NewTrafficLogger(logger Logger) *TrafficLogger {
	return &TrafficLogger{
		logger: logger,
	}
}

// Handler returns Gin middleware handler
func (tl *TrafficLogger) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		duration := time.Since(start)

		tl.logger.Info("HTTP Request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"query", c.Request.URL.RawQuery,
			"status", c.Writer.Status(),
			"duration_ms", duration.Milliseconds(),
			"ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		)
	}
}

// SimpleTrafficLogger is a simple traffic logger
type SimpleTrafficLogger struct{}

// NewSimpleTrafficLogger creates a simple traffic logger
func NewSimpleTrafficLogger() *SimpleTrafficLogger {
	return &SimpleTrafficLogger{}
}

// Handler returns Gin middleware handler
func (stl *SimpleTrafficLogger) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		duration := time.Since(start)

		// Simple log format
		println(time.Now().Format("2006-01-02 15:04:05"),
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration.String())
	}
}
