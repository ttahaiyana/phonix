package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

func LoggingMiddleware(baseLogger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqLogger := baseLogger.With(
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
		)

		c.Next()

		status := c.Writer.Status()
		reqLogger = reqLogger.With(slog.Int("status", status))

		var errMsg string
		if val, ok := c.Get("error"); ok {
			if err, ok := val.(error); ok {
				errMsg = err.Error()
				reqLogger = reqLogger.With(slog.String("error", errMsg))
			}
		}

		var msg string = "request completed"
		if val, ok := c.Get("message"); ok {
			if m, ok := val.(string); ok {
				msg = m
			}
		}

		switch {
		case status >= 500:
			reqLogger.Error(msg)
		case status >= 400:
			reqLogger.Warn(msg)
		default:
			reqLogger.Info(msg)
		}
	}
}
