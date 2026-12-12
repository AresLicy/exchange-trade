// entity/inbox_message.go
package entity

import (
	"time"
)

// InboxMessage 消费者收件箱表
// 用于实现消息处理的幂等性，记录从消息队列接收到的所有事件。
// 对应 PostgreSQL 表名: inbox_messages
type InboxMessage struct {
	MessageID     string  `gorm:"column:message_id;primaryKey" json:"message_id"`               // 消息唯一ID（主键）
	Source        string  `gorm:"column:source;not null" json:"source"`                         // 消息来源服务
	EventType     string  `gorm:"column:event_type;not null" json:"event_type"`                 // 事件类型
	EventVersion  int     `gorm:"column:event_version;not null;default:1" json:"event_version"` // 事件版本号
	CorrelationID *string `gorm:"column:correlation_id" json:"correlation_id"`                  // 关联ID（用于链路追踪）

	AggregateType *string `gorm:"column:aggregate_type" json:"aggregate_type"`                             // 聚合根类型
	AggregateID   *string `gorm:"column:aggregate_id;index:idx_order_inbox_aggregate" json:"aggregate_id"` // 聚合根ID
	PartitionKey  *string `gorm:"column:partition_key" json:"partition_key"`                               // 分区键（用于消息路由）

	Payload     string     `gorm:"column:payload;type:jsonb;not null" json:"payload"`        // 消息体（JSON格式）
	Status      string     `gorm:"column:status;not null;default:PROCESSING" json:"status"`  // 处理状态: PROCESSING / PROCESSED / RETRY_PENDING / FAILED
	RetryCount  int        `gorm:"column:retry_count;not null;default:0" json:"retry_count"` // 重试次数
	NextRetryAt *time.Time `gorm:"column:next_retry_at" json:"next_retry_at"`                // 下次重试时间

	ReceivedAt  time.Time  `gorm:"column:received_at;not null;default:CURRENT_TIMESTAMP" json:"received_at"` // 消息接收时间
	ProcessedAt *time.Time `gorm:"column:processed_at" json:"processed_at"`                                  // 消息处理完成时间
	FailedAt    *time.Time `gorm:"column:failed_at" json:"failed_at"`                                        // 消息处理失败时间

	ErrorCode    *string `gorm:"column:error_code" json:"error_code"`                 // 错误代码
	ErrorMessage *string `gorm:"column:error_message;type:text" json:"error_message"` // 错误详细信息
}

// TableName 指定表名
func (InboxMessage) TableName() string {
	return "inbox_messages"
}
