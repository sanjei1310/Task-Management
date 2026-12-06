package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger logs structured request metadata including request ID, status, and duration.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		reqID, _ := c.Get(RequestIDKey)

		if rawQuery != "" {
			path = path + "?" + rawQuery
		}

		log.Printf("request_id=%v method=%s path=%s status=%d latency=%s client_ip=%s",
			reqID,
			c.Request.Method,
			path,
			status,
			latency.Round(time.Microsecond),
			c.ClientIP(),
		)
	}
}
