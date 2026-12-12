package services

import (
	"context"
	"fmt"
	"order-service/common"
	"order-service/dto"
	"order-service/entity"
	"order-service/repository"
	"order-service/utils"
)

type OrderService struct {
	orderRepository *repository.OrderRepository
}

func NewOrderService(db_repo *repository.OrderRepository) *OrderService {
	return &OrderService{
		orderRepository: db_repo,
	}
}

func (o_s *OrderService) QueryOrderById(ctx context.Context, user_id, order_id, client_id string) (*entity.Order, error) {
	var order *entity.Order
	var err error
	if order_id != "" {
		order, err = o_s.orderRepository.QueryOrderById(ctx, user_id, order_id)
	} else {
		order, err = o_s.orderRepository.QueryOrderByClientId(ctx, user_id, client_id)
	}
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (o_s *OrderService) QueryOrder(ctx context.Context, user_id, order_id, client_id string) (*entity.Order, error) {
	var order *entity.Order
	var err error
	if order_id != "" {
		order, err = o_s.orderRepository.QueryOrderById(ctx, user_id, order_id)
	} else {
		order, err = o_s.orderRepository.QueryOrderByClientId(ctx, user_id, client_id)
	}
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (o_s *OrderService) CreateOrder(ctx context.Context, req dto.CreateOrderRequest) (*dto.CreateOrderResponse, error) {

	snow := utils.GenerateIDString()

	var order entity.Order
	// todo use snow to occupy
	order.OrderID = snow
	order.UserID = snow
	order.AccountID = snow
	order.IdempotencyKey = snow
	order.RequestID = snow
	req.ToOrderEntity(&order)

	var order_res *entity.Order
	var res *dto.CreateOrderResponse = &dto.CreateOrderResponse{}

	// order verify
	if err := order.Validator(); err != nil {
		return res.FailedResponse(&order), err
	}

	// todo risk_check

	// todo balance_check

	// todo send mq

	// todo write to pgsql

	order_res, err := o_s.orderRepository.CreateOrder(ctx, &order)
	if err != nil {
		return res.FailedResponse(&order), fmt.Errorf("create order: %w", err)
	}

	res.FromOrderEntity(order_res)
	return res, nil
}

func (o_s *OrderService) UpdateOrder(ctx context.Context, header common.RequestHeader, req dto.CreateOrderRequest) (interface{}, error) {

	snow := utils.GenerateIDString()

	var order entity.Order
	order.OrderID = snow
	order.UserID = snow
	order.AccountID = snow
	order.IdempotencyKey = snow
	order.RequestID = snow
	// order.ClientOrderID = "not set"
	// order.Symbol = "btc_usdt"
	// order.Side = "BUY"
	// order.PositionSide = "BOTH"
	// order.OrderType = "MARKET"
	// order.TimeInForce = "IOC"
	// order.MarginMode = "ISOLATED"
	// order.Price = nil
	// order.Quantity, _ = decimal.NewFromString("2.2")
	req.ToOrderEntity(&order)

	err := order.Validator()
	if err != nil {
		return "", err
	}

	// todo write to pgsql
	var order_res *entity.Order
	order_res, err = o_s.orderRepository.CreateOrder(ctx, &order)
	if err != nil {
		return "nil", err
	}

	var res dto.CreateOrderResponse
	res.FromOrderEntity(order_res)

	return res, nil
}

func (o_s *OrderService) CancelOrder(ctx context.Context, user_id, order_id, client_id string) (*entity.Order, error) {
	var order *entity.Order
	var err error
	if order_id != "" {
		order, err = o_s.orderRepository.QueryOrderById(ctx, user_id, order_id)
	} else {
		order, err = o_s.orderRepository.QueryOrderByClientId(ctx, user_id, client_id)
	}
	if err != nil {
		return nil, err
	}
	return order, nil
}
