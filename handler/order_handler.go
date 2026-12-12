package handler

import (
	"net/http"
	"order-service/common"
	"order-service/dto"
	"order-service/services"

	"github.com/gin-gonic/gin"
)

// 需要结构体 因为需要依赖注入
type OrderHandler struct {
	orderService *services.OrderService
}

// func NewOrderHandler(order_service *services.OrderService) *OrderHandler {
// 	return &OrderHandler{
// 		orderService: order_service,
// 	}
// }

func NewOrderHandler(order_service *services.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: order_service,
	}
}

func (orderHandler *OrderHandler) QueryOrderById(c *gin.Context) {

	user_id := c.Query("user_id")
	order_id := c.Query("order_id")
	client_id := c.Query("client_id")
	ctx := c.Request.Context()

	data, err := orderHandler.orderService.QueryOrderById(ctx, user_id, order_id, client_id)
	if err != nil {
		common.Error(c, http.StatusBadRequest, err.Error())
		return
	} else {
		common.Success(c, data)
		return
	}
}

func (orderHandler *OrderHandler) QueryOrder(c *gin.Context) {

}

func (orderHandler *OrderHandler) CreateOrder(c *gin.Context) {

	ctx := c.Request.Context()
	var req dto.CreateOrderRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		common.Error(c, 400, err.Error())
		return
	}

	order_id, err := orderHandler.orderService.CreateOrder(ctx, req)
	if err != nil {
		common.Error(c, 1, err.Error())
		return
	}

	common.Success(c, order_id)
}

func (orderHandler *OrderHandler) UpdateOrder(c *gin.Context) {

	// ctx := c.Request.Context()
	// var req dto.CreateOrderRequest
	// err := c.ShouldBindJSON(&req)
	// if err != nil {
	// 	common.Error(c, 400, err.Error())
	// 	return
	// }

	// order_id, err := orderHandler.orderService.CreateOrder(ctx, req)
	// if err != nil {
	// 	common.Error(c, 1, err.Error())
	// 	return
	// }

	// common.Success(c, order_id)
}

func (orderHandler *OrderHandler) CancelOrder(c *gin.Context) {

	// ctx := c.Request.Context()
	// var req dto.CreateOrderRequest
	// err := c.ShouldBindJSON(&req)
	// if err != nil {
	// 	common.Error(c, 400, err.Error())
	// 	return
	// }

	// order_id, err := orderHandler.orderService.CreateOrder(ctx, req)
	// if err != nil {
	// 	common.Error(c, 1, err.Error())
	// 	return
	// }

	// common.Success(c, order_id)
}
