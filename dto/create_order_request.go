package dto

import (
	"order-service/entity"

	"github.com/shopspring/decimal"
)

type CreateOrderRequest struct {
	// OrderID        string `json:"order_id"`
	ClientOrderID string `json:"client_order_id"`
	// IdempotencyKey string `json:"idempotency_key"`
	// RequestID      string `json:"request_id"`

	// ============ 用户和账户 ============
	// UserID    string `json:"user_id" binding:"required"`
	// AccountID string `json:"account_id" binding:"required"`

	// ============ 交易参数 ============
	Symbol              string `json:"symbol" binding:"required"`
	Side                string `json:"side" binding:"required,oneof=BUY SELL"`
	PositionSide        string `json:"position_side" binding:"required,oneof=LONG SHORT"`
	OrderType           string `json:"order_type" binding:"required,oneof=MARKET LIMIT"`
	TimeInForce         string `json:"time_in_force" binding:"required,oneof=GTC IOC FOK GTD"`
	MarginMode          string `json:"margin_mode"`
	SelfTradePrevention string `json:"self_trade_prevention"`

	// ============ 数量和价格 ============
	Price    *decimal.Decimal `json:"price"`                       // 限价单必填，市价单可为0
	Quantity decimal.Decimal  `json:"quantity" binding:"required"` // 数量必须大于0

	// ============ GTD 订单过期时间 ============
	// ExpireAt *time.Time `json:"expire_at"`

}

func (createOrderRequest *CreateOrderRequest) ToOrderEntity(order *entity.Order) {
	if order == nil {
		return
	}

	order.ClientOrderID = createOrderRequest.ClientOrderID

	order.Symbol = createOrderRequest.Symbol
	order.Side = createOrderRequest.Side
	order.PositionSide = createOrderRequest.PositionSide
	order.OrderType = createOrderRequest.OrderType
	order.TimeInForce = createOrderRequest.TimeInForce
	order.MarginMode = createOrderRequest.MarginMode
	order.SelfTradePrevention = createOrderRequest.SelfTradePrevention

	if order.OrderType == "MARKET" {
		order.Price = nil
	} else {
		order.Price = createOrderRequest.Price
	}
	order.Quantity = createOrderRequest.Quantity
}
