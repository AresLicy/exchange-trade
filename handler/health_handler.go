// handler/health_handler.go
package handler

import (
	"net/http"
	resp "order-service/common"
	"order-service/utils"
	"time"

	"github.com/gin-gonic/gin"
)

func GetHealth(c *gin.Context) {
	data := gin.H{
		"status":    "ok",
		"message":   "hello",
		"timestamp": time.Now(),
	}
	resp.Success(c, data)
}

func GetError(c *gin.Context) {
	resp.Error(c, 1, "error test")
}

func GetSnow(c *gin.Context) {
	snow := utils.GenerateIDString()
	resp.Success(c, gin.H{
		"snow_id": snow,
	})
}

func NoRoute(c *gin.Context) {
	err_msg := c.Request.URL.Path + " 路由不存在"
	resp.Error(c, 1, err_msg, http.StatusNotFound)
}
