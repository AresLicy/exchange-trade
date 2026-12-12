package dto

import (
	"order-service/entity"
	"time"
)

type CreateOrderResponse struct {
	Status        string `json:"status"`
	OrderId       string `json:"order_id"`
	ClientOrderId string `json:"client_order_id"`
	TimeStamp     string `json:"timestamp"`
}

func (createOrderResponse *CreateOrderResponse) FromOrderEntity(order *entity.Order) {
	createOrderResponse.Status = "success"
	createOrderResponse.OrderId = order.OrderID
	createOrderResponse.ClientOrderId = order.ClientOrderID
	createOrderResponse.TimeStamp = time.Now().GoString()
}

func (createOrderResponse *CreateOrderResponse) FailedResponse(order *entity.Order) *CreateOrderResponse {

	createOrderResponse.Status = "failed"
	createOrderResponse.OrderId = order.OrderID
	createOrderResponse.ClientOrderId = order.ClientOrderID
	createOrderResponse.TimeStamp = time.Now().GoString()

	return createOrderResponse
}
