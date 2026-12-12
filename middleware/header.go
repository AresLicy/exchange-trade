package middleware

import (
	"context"
	"errors"
	"net/http"
	"order-service/common"

	"github.com/gin-gonic/gin"
)

// HeaderMiddleware 解析并校验 Header，存入 Context
func HeaderMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		err := ParseHeader(c)
		if err != nil {
			c.Abort()
			common.Error(c, http.StatusBadRequest, "auth failed", http.StatusBadRequest)
			return
		}

		c.Next()

	}
}

func ParseHeader(c *gin.Context) error {
	ctx := c.Request.Context()

	// 1. 获取并校验 Header
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		return errors.New("用户未认证")
	}

	accountID := c.GetHeader("X-Account-ID")
	if accountID == "" {
		return errors.New("账户未认证")
	}

	idempotencyKey := c.GetHeader("X-Idempotency-Key")
	if idempotencyKey == "" {
		return errors.New("缺少幂等键")
	}

	requestID := c.GetHeader("X-Request-ID")
	if requestID == "" {
		return errors.New("缺少请求追踪ID")
	}

	// 2. 存入 Context（用自定义类型做 key，避免冲突）
	ctx = context.WithValue(ctx, "X-User-ID", userID)
	ctx = context.WithValue(ctx, "X-Account-ID", accountID)
	ctx = context.WithValue(ctx, "X-Idempotency-Key", idempotencyKey)
	ctx = context.WithValue(ctx, "X-Request-ID", requestID)

	// 3. 替换 Gin 的 Request Context
	c.Request = c.Request.WithContext(ctx)

	return nil
}
