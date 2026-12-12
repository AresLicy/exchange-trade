package common

import (
	"errors"

	"github.com/gin-gonic/gin"
)

func ParseHeader(c *gin.Context) (RequestHeader, error) {
	var header RequestHeader
	header.UserID = c.GetHeader("X-User-ID")
	if header.UserID == "" {
		return header, errors.New("用户未认证")
	}
	header.AccountID = c.GetHeader("X-Account-ID")
	if header.AccountID == "" {
		return header, errors.New("账户未认证")
	}
	header.IdempotencyKey = c.GetHeader("X-Idempotency-Key")
	if header.IdempotencyKey == "" {
		return header, errors.New("缺少幂等键")
	}
	header.RequestID = c.GetHeader("X-Request-ID")
	if header.RequestID == "" {
		return header, errors.New("缺少请求追踪ID")
	}
	return header, nil
}
