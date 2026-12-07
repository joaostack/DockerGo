package middlewares

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		log.Printf("Request: %s %s | Status: %d | Latency: %v", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), latency)
	}
}
