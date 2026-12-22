package middleware

import (
	"log"
	"net/http"
	"time"

	"eventease/models"

	"github.com/gin-gonic/gin"
)

// RequestLogger logs details for every incoming HTTP request.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		clientIP := c.ClientIP()

		if rawQuery != "" {
			path = path + "?" + rawQuery
		}

		log.Printf("[HTTP] %d | %12s | %15s | %-7s %s", status, latency, clientIP, method, path)

		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				log.Printf("[HTTP ERROR] %s", err.Error())
			}
		}
	}
}

// JSONRecovery catches unexpected panics and responds with a consistent JSON 500 error.
func JSONRecovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Printf("[PANIC RECOVERED] %v", recovered)
		c.AbortWithStatusJSON(http.StatusInternalServerError, models.ErrorResponse{
			Success: false,
			Message: "Internal server error",
		})
	})
}

