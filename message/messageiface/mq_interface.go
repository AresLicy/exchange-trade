package messageiface

import "context"

type MessageQueue interface {
	Init() error
	MessagePusher
	MessageReceiver
	Close() error
}

type Delivery interface {
	Body() []byte
	Ack() error
	Nack() error
}

type MessagePusher interface {
	// 发送消息
	Publish(ctx context.Context, body []byte, routingKey string) error
}

type MessageReceiver interface {
	// 接收消息（返回一个 channel，持续接收）
	Consume(ctx context.Context) (<-chan Delivery, error)
}
