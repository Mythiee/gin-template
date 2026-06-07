package rabbit

import (
	"fmt"
	"go-gin/internal/config/logger"
	"log"

	// amqp "github.com/rabbitmq/amqp091-go"
	"github.com/spf13/viper"
	"github.com/wagslane/go-rabbitmq"
)

type RabbitMQ struct {
	conn *rabbitmq.Conn
}

var MQ *RabbitMQ

func InitMQ() {
	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%s/",
		viper.GetString("rabbitmq.username"),
		viper.GetString("rabbitmq.password"),
		viper.GetString("rabbitmq.host"),
		viper.GetString("rabbitmq.port"),
	)

	conn, err := rabbitmq.NewConn(
		url,
		rabbitmq.WithConnectionOptionsLogger(logger.RabbitMQLogger),
	)
	if err != nil {
		panic(err.Error())
	}

	MQ = &RabbitMQ{
		conn: conn,
	}
}

func (r *RabbitMQ) Publish(exchange, routingKey, msg string) bool {
	publisher, err := rabbitmq.NewPublisher(
		r.conn,
		rabbitmq.WithPublisherOptionsExchangeName(exchange),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
		rabbitmq.WithPublisherOptionsLogger(logger.RabbitMQLogger),
	)
	if err != nil {
		log.Fatal(err)
		return false
	}
	defer publisher.Close()

	err = publisher.Publish(
		[]byte(msg),
		[]string{routingKey},
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsExchange(exchange),
	)
	if err != nil {
		log.Println(err)
		return false
	}

	return true
}

func (r *RabbitMQ) Consume(queue, routingKey, exchange string) {
	consumer, err := rabbitmq.NewConsumer(
		r.conn,
		queue,
		rabbitmq.WithConsumerOptionsLogger(logger.RabbitMQLogger),
		rabbitmq.WithConsumerOptionsRoutingKey(routingKey),
		rabbitmq.WithConsumerOptionsExchangeName(exchange),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer consumer.Close()

	err = consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
		log.Printf("consumed: %v", string(d.Body))
		return rabbitmq.Ack
	})
	if err != nil {
		log.Fatal(err)
	}
}
