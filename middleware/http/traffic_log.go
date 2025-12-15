package http

import (
	"net/http"
	"time"
)

// TrafficLogger is a middleware that logs HTTP requests
type TrafficLogger struct {
	logger Logger
}

// Logger interface for logging
type Logger interface {
	Info(msg string, fields ...interface{})
}

// NewTrafficLogger creates a new traffic logger middleware
//
// Example:
//
//	logger := middleware.NewTrafficLogger(yourLogger)
//	http.Handle("/api", logger.Handler(apiHandler))
func NewTrafficLogger(logger Logger) *TrafficLogger {
	return &TrafficLogger{
		logger: logger,
	}
}

// Handler wraps an http.Handler with traffic logging
func (tl *TrafficLogger) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the ResponseWriter to capture status code
		wrapper := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrapper, r)

		duration := time.Since(start)

		tl.logger.Info("HTTP Request",
			"method", r.Method,
			"path", r.URL.Path,
			"query", r.URL.RawQuery,
			"status", wrapper.statusCode,
			"duration_ms", duration.Milliseconds(),
			"ip", getClientIP(r),
			"user_agent", r.UserAgent(),
		)
	})
}

// HandlerFunc wraps an http.HandlerFunc with traffic logging
func (tl *TrafficLogger) HandlerFunc(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapper := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next(wrapper, r)

		duration := time.Since(start)

		tl.logger.Info("HTTP Request",
			"method", r.Method,
			"path", r.URL.Path,
			"query", r.URL.RawQuery,
			"status", wrapper.statusCode,
			"duration_ms", duration.Milliseconds(),
			"ip", getClientIP(r),
			"user_agent", r.UserAgent(),
		)
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	if !rw.written {
		rw.statusCode = code
		rw.written = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

// Write ensures WriteHeader is called
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

// SimpleTrafficLogger is a basic traffic logger using standard output
type SimpleTrafficLogger struct{}

// NewSimpleTrafficLogger creates a simple traffic logger
func NewSimpleTrafficLogger() *SimpleTrafficLogger {
	return &SimpleTrafficLogger{}
}

// Handler wraps an http.Handler with simple traffic logging
func (stl *SimpleTrafficLogger) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapper := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrapper, r)

		duration := time.Since(start)

		// Simple log format: [timestamp] method path status duration
		println(time.Now().Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			wrapper.statusCode,
			duration.String())
	})
}
