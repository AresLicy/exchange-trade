// entity/order_status_history.go
package entity

import (
	"time"
)

// OrderStatusHistory 订单状态审计历史表
// 对应 PostgreSQL 表名: order_status_history
type OrderStatusHistory struct {
	HistoryID int64  `gorm:"column:history_id;primaryKey;autoIncrement" json:"history_id"`                  // 历史记录ID（自增主键）
	OrderID   string `gorm:"column:order_id;not null;index:idx_order_status_history_order" json:"order_id"` // 关联的订单ID

	FromStatus    *string `gorm:"column:from_status" json:"from_status"`       // 变更前状态
	ToStatus      string  `gorm:"column:to_status;not null" json:"to_status"`  // 变更后状态
	ReasonCode    *string `gorm:"column:reason_code" json:"reason_code"`       // 变更原因代码
	ReasonMessage *string `gorm:"column:reason_message" json:"reason_message"` // 变更原因描述

	ChangedBy        string  `gorm:"column:changed_by;not null" json:"changed_by"`      // 变更来源: USER / ORDER_SERVICE / RISK_SERVICE / MATCHING_SERVICE / LIQUIDATION_SERVICE / SYSTEM
	EventID          *string `gorm:"column:event_id" json:"event_id"`                   // 触发变更的事件ID（用于链路追踪）
	CorrelationID    *string `gorm:"column:correlation_id" json:"correlation_id"`       // 关联ID（用于串联多个服务的事件）
	MatchingSequence *int64  `gorm:"column:matching_sequence" json:"matching_sequence"` // 触发变更的撮合事件序列号

	ChangedAt time.Time `gorm:"column:changed_at;not null;default:CURRENT_TIMESTAMP" json:"changed_at"` // 状态变更时间
	Metadata  string    `gorm:"column:metadata;type:jsonb;default:'{}'" json:"metadata"`                // 扩展元数据
}

// TableName 指定表名
func (OrderStatusHistory) TableName() string {
	return "order_status_history"
}
