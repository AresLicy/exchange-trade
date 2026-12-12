package impl

import "order-service/message/messageiface"

type MQ struct {
}

func Publish(mqpusher messageiface.MessagePusher, str string) error {

	return nil
}
