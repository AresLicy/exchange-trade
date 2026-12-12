// entity/outbox_event.go
package entity

import (
	"time"
)

// OutboxEvent 事务性发件箱表
// 用于实现可靠事件发布，在本地事务中写入，由独立进程发布到消息队列。
// 对应 PostgreSQL 表名: outbox_events
type OutboxEvent struct {
	EventID      string `gorm:"column:event_id;primaryKey" json:"event_id"`                   // 事件唯一ID（主键）
	EventType    string `gorm:"column:event_type;not null" json:"event_type"`                 // 事件类型
	EventVersion int    `gorm:"column:event_version;not null;default:1" json:"event_version"` // 事件版本号

	AggregateType string  `gorm:"column:aggregate_type;not null;index:idx_order_outbox_aggregate" json:"aggregate_type"` // 聚合根类型
	AggregateID   string  `gorm:"column:aggregate_id;not null;index:idx_order_outbox_aggregate" json:"aggregate_id"`     // 聚合根ID
	PartitionKey  *string `gorm:"column:partition_key" json:"partition_key"`                                             // 分区键（用于消息路由）
	CorrelationID *string `gorm:"column:correlation_id;index:idx_order_outbox_correlation" json:"correlation_id"`        // 关联ID（用于链路追踪）

	ExchangeName string `gorm:"column:exchange_name;not null;default:perpetual.events" json:"exchange_name"` // 消息交换机名称
	RoutingKey   string `gorm:"column:routing_key;not null" json:"routing_key"`                              // 消息路由键
	Payload      string `gorm:"column:payload;type:jsonb;not null" json:"payload"`                           // 事件体（JSON格式）

	Status      string     `gorm:"column:status;not null;default:PENDING" json:"status"`     // 发布状态: PENDING / PUBLISHING / PUBLISHED / RETRY_PENDING / FAILED
	RetryCount  int        `gorm:"column:retry_count;not null;default:0" json:"retry_count"` // 重试次数
	NextRetryAt *time.Time `gorm:"column:next_retry_at" json:"next_retry_at"`                // 下次重试时间

	OccurredAt    time.Time  `gorm:"column:occurred_at;not null;default:CURRENT_TIMESTAMP" json:"occurred_at"` // 事件发生时间
	CreatedAt     time.Time  `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP" json:"created_at"`   // 记录创建时间
	PublishedAt   *time.Time `gorm:"column:published_at" json:"published_at"`                                  // 事件成功发布到消息队列的时间
	LastAttemptAt *time.Time `gorm:"column:last_attempt_at" json:"last_attempt_at"`                            // 最后一次发布尝试时间

	ErrorCode    *string `gorm:"column:error_code" json:"error_code"`                 // 错误代码
	ErrorMessage *string `gorm:"column:error_message;type:text" json:"error_message"` // 错误详细信息
}

// TableName 指定表名
func (OutboxEvent) TableName() string {
	return "outbox_events"
}
