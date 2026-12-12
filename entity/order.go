package entity

import (
	"errors"
	"time"

	"github.com/shopspring/decimal" // ✅ 导入 decimal
)

type Order struct {
	// ============ 核心标识 ============
	OrderID        string `gorm:"column:order_id;primaryKey"`
	ClientOrderID  string `gorm:"column:client_order_id"` //
	IdempotencyKey string `gorm:"column:idempotency_key"`
	RequestID      string `gorm:"column:request_id"`

	// ============ 用户和账户 ============
	UserID    string `gorm:"column:user_id;not null"`
	AccountID string `gorm:"column:account_id;not null"`

	// ============ 交易参数 ============
	Symbol              string `gorm:"column:symbol;not null"`                                     //
	Side                string `gorm:"column:side;not null"`                                       //
	PositionSide        string `gorm:"column:position_side;not null;default:BOTH"`                 //
	OrderType           string `gorm:"column:order_type;not null"`                                 //
	TimeInForce         string `gorm:"column:time_in_force;not null"`                              //
	MarginMode          string `gorm:"column:margin_mode;not null;default:ISOLATED"`               //
	SelfTradePrevention string `gorm:"column:self_trade_prevention;not null;default:CANCEL_MAKER"` //

	// ============ 数量和价格（使用 decimal） ============
	Price             *decimal.Decimal `gorm:"column:price;type:numeric(30,12)"`             //
	Quantity          decimal.Decimal  `gorm:"column:quantity;not null;type:numeric(30,12)"` //
	FilledQuantity    decimal.Decimal  `gorm:"column:filled_quantity;not null;default:0;type:numeric(30,12)"`
	RemainingQuantity decimal.Decimal  `gorm:"column:remaining_quantity;->"` // 只读
	FilledQuoteAmount decimal.Decimal  `gorm:"column:filled_quote_amount;not null;default:0;type:numeric(38,18)"`
	AverageFillPrice  *decimal.Decimal `gorm:"column:average_fill_price;type:numeric(30,12)"`

	// ============ 风控 ============
	ReduceOnly        bool   `gorm:"column:reduce_only;not null;default:false"`
	OrderSource       string `gorm:"column:order_source;not null;default:NORMAL"`
	RiskReservationID string `gorm:"column:risk_reservation_id"`
	LiquidationID     string `gorm:"column:liquidation_id"`

	// ============ 状态 ============
	Status       string `gorm:"column:status;not null;default:PENDING_RISK"`
	StatusReason string `gorm:"column:status_reason"`

	// ============ 时间戳 ============
	ExpireAt              time.Time `gorm:"column:expire_at"`
	RiskApprovedAt        time.Time `gorm:"column:risk_approved_at"`
	SubmittedToMatchingAt time.Time `gorm:"column:submitted_to_matching_at"`
	AcceptedAt            time.Time `gorm:"column:accepted_at"`
	FilledAt              time.Time `gorm:"column:filled_at"`
	CanceledAt            time.Time `gorm:"column:canceled_at"`
	ExpiredAt             time.Time `gorm:"column:expired_at"`
	RejectedAt            time.Time `gorm:"column:rejected_at"`

	// ============ 系统字段 ============
	LastMatchingSequence int64     `gorm:"column:last_matching_sequence"`
	CreatedAt            time.Time `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
	Version              int64     `gorm:"column:version;not null;default:1"`
	Metadata             string    `gorm:"column:metadata;type:jsonb;default:'{}'"`
}

func (Order) TableName() string {
	return "orders"
}

func (order *Order) Validator() error {

	// if order.OrderID == "" {
	// 	return errors.New("order id is null")
	// }

	// if order.IdempotencyKey == "" {
	// 	return errors.New("幂等键不能为空")
	// }

	// if order.RequestID == "" {
	// 	return errors.New("请求追踪ID不能为空")
	// }

	// if order.UserID == "" {
	// 	return errors.New("用户ID不能为空")
	// }

	// if order.AccountID == "" {
	// 	return errors.New("账户ID不能为空")
	// }

	// --------------------------------------------

	if order.Symbol == "" {
		// todo query pair in db
		return errors.New("交易对不能为空")
	}

	if order.Side == "" {
		return errors.New("买卖方向不能为空")
	}

	if order.PositionSide == "" {
		return errors.New("PositionSide不能为空")
	}

	if order.OrderType == "" {
		return errors.New("订单类型不能为空")
	}

	if order.TimeInForce == "" {
		return errors.New("有效期类型不能为空")
	}

	// if order.MarginMode == "" {

	// }

	// if order.SelfTradePrevention == "" {

	// }

	// if order.Price.IsZero() {

	// }

	// if order.Quantity.IsZero() {

	// }
	return nil

}
