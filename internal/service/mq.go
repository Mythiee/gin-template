package service

import mq "go-gin/internal/config/rabbitmq"

type MQService struct{}

func (m *MQService) PublishMsg(msg string) bool {
	return mq.MQ.Publish("test_exchange", "test_routing_key", msg)
}
