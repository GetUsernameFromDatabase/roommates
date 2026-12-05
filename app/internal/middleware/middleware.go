// Package middleware -- collection of [gin.HandlerFunc]s
package middleware

import (
	"time"

	"roommates/internal/logger"
	"roommates/internal/routes"

	"github.com/gin-gonic/gin"
)

var log = logger.Main

// NewZerolog https://gin-gonic.com/en/docs/logging/structured-logging/#using-zerolog
func NewZerolog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		// the compose healthcheck probes it every 10 s
		if c.Request.URL.Path == routes.Healthz {
			return
		}
		log.Info().
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int("status", c.Writer.Status()).
			Dur("latency", time.Since(start)).
			Str("client_ip", c.ClientIP()).
			Msg("request")
	}
}
