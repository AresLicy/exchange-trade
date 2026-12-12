package repository

import (
	"context"
	"errors"
	"order-service/entity"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (orderRepository *OrderRepository) QueryOrderById(ctx context.Context, user_id, order_id string) (*entity.Order, error) {
	var order entity.Order
	result := orderRepository.db.Where("order_id = ? AND user_id = ?", order_id, user_id).First(&order)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &order, nil
}

func (orderRepository *OrderRepository) QueryOrderByClientId(ctx context.Context, user_id, client_id string) (*entity.Order, error) {
	var order entity.Order

	result := orderRepository.db.WithContext(ctx).Where("client_order_id = ? AND user_id = ?", client_id, user_id).First(&order)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &order, nil
}

func (orderRepository *OrderRepository) CreateOrder(ctx context.Context, order *entity.Order) (*entity.Order, error) {

	result := orderRepository.db.WithContext(ctx).Create(&order)

	if result.Error != nil {
		// log.ErrorContextf(ctx, "CreateOrder failed: %v, order: %+v", result.Error, order)
		return order, result.Error
	}

	// 可选：检查影响行数
	if result.RowsAffected == 0 {
		return order, errors.New("create order failed: no rows affected")
	}

	return order, nil
}

// func (orderRepository *OrderRepository) QueryOrdersByUser(user_id string, query_req QueryOrdersRequest) ([]*entity.Order, error) {

// 	var orders []*entity.Order

// 	query := Pg.Where("user_id = ?", user_id)

// 	return nil, nil
// }
