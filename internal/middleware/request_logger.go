package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"go.uber.org/zap"
)

const (
	RequestIDKey   = "request_id"
	RequestStartKey = "request_start"
)

func RequestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.Must(uuid.NewV4()).String()
		}

		c.Set(RequestIDKey, requestID)
		c.Set(RequestStartKey, time.Now())

		c.Header("X-Request-ID", requestID)

		c.Next()

		latencyMs := float64(time.Since(time.Now()).Microseconds()) / 1000.0

		Logger.Info("http request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status_code", c.Writer.Status()),
			zap.String("client_ip", c.ClientIP()),
			zap.String("request_id", requestID),
			zap.Float64("latency_ms", latencyMs),
		)
	}
}

func GetRequestID(c *gin.Context) string {
	if id, exists := c.Get(RequestIDKey); exists {
		return id.(string)
	}
	return ""
}
