// entity/order_fill.go
package entity

import (
	"time"
)

// OrderFill 订单成交记录表
// 对应 PostgreSQL 表名: order_fills
type OrderFill struct {
	FillID        string `gorm:"column:fill_id;primaryKey" json:"fill_id"`                                           // 成交记录ID（主键）
	TradeID       string `gorm:"column:trade_id;not null" json:"trade_id"`                                           // 撮合引擎的成交ID
	OrderID       string `gorm:"column:order_id;not null;index:idx_order_fills_order" json:"order_id"`               // 关联的订单ID
	UserID        string `gorm:"column:user_id;not null;index:idx_order_fills_user_history" json:"user_id"`          // 用户ID
	AccountID     string `gorm:"column:account_id;not null;index:idx_order_fills_account_history" json:"account_id"` // 账户ID
	Symbol        string `gorm:"column:symbol;not null;index:idx_order_fills_symbol_history" json:"symbol"`          // 合约代码
	Side          string `gorm:"column:side;not null" json:"side"`                                                   // 买卖方向: BUY / SELL
	PositionSide  string `gorm:"column:position_side;not null;default:BOTH" json:"position_side"`                    // 持仓方向: BOTH / LONG / SHORT
	LiquidityRole string `gorm:"column:liquidity_role;not null" json:"liquidity_role"`                               // 流动性角色: MAKER / TAKER

	Price       float64  `gorm:"column:price;not null;type:numeric(30,12)" json:"price"`       // 成交价格
	Quantity    float64  `gorm:"column:quantity;not null;type:numeric(30,12)" json:"quantity"` // 成交数量
	QuoteAmount *float64 `gorm:"column:quote_amount;->" json:"quote_amount"`                   // 成交金额（计算列，只读）

	MatchingSequence int64     `gorm:"column:matching_sequence;not null" json:"matching_sequence"`             // 撮合引擎的事件序列号
	OccurredAt       time.Time `gorm:"column:occurred_at;not null" json:"occurred_at"`                         // 成交发生时间
	CreatedAt        time.Time `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP" json:"created_at"` // 记录创建时间
	Metadata         string    `gorm:"column:metadata;type:jsonb;default:'{}'" json:"metadata"`                // 扩展元数据
}

// TableName 指定表名
func (OrderFill) TableName() string {
	return "order_fills"
}
