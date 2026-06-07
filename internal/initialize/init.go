package initialize

import (
	"go-gin/internal/config/db"
	"go-gin/internal/config/logger"
	mq "go-gin/internal/config/rabbitmq"
	"go-gin/internal/config/redis"
	"go-gin/internal/config/router"
	"go-gin/internal/config/viper"
)

func Init() {
	viper.InitViper()
	logger.InitLogger()
	db.InitDB()
	redis.InitRedis()
	mq.InitMQ()
	// 在这里声明交换机并绑定routing_key
	go mq.MQ.Consume("test_queue", "test_routing_key", "test_exchange")
	router.InitRouter()
}
