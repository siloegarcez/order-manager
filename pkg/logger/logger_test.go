package logger

import (
	"context"
	"order-manager/config"
	"testing"
)

func TestConfigure(t *testing.T) {
	cfg := config.Config{
		RabbitMQURI:                "amqp://localhost:5672/",
		MongoURI:                   "mongodb://localhost:27017",
		Port:                       8080,
		Version:                    "test-version",
		Name:                       "test",
		GracefulShutdownTimeoutSec: 10,
		ReadTimeoutSec:             15,
		WriteTimeoutSec:            15,
		IdleTimeoutSec:             60,
		DBConnMaxLifetimeSec:       0,
		DBMaxIdleConns:             10,
		DBMaxOpenConns:             10,
	}
	Configure(context.Background(), cfg)
}
