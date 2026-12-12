package common

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, err_code int, err_msg string, http_status ...int) {
	status := http.StatusOK
	if len(http_status) > 0 && http_status[0] > 0 {
		status = http_status[0]
	}
	c.JSON(status, Response{
		Success: false,
		Code:    err_code,
		Message: err_msg,
		Data:    nil,
	})
}
