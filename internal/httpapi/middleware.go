package httpapi

import "github.com/gin-gonic/gin"

const requestIDHeader = "X-Request-ID"

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(requestIDHeader)
		if requestID != "" {
			c.Header(requestIDHeader, requestID)
		}
		c.Next()
	}
}
