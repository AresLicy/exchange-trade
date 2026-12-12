package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func TimerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		start := time.Now()

		c.Next()

		end := time.Now()

		elapsed := end.Sub(start)
		log.Printf("[Timer] %s %s took %v", c.Request.Method, c.Request.URL.Path, elapsed)
	}
}
