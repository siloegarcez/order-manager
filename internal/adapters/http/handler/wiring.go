package handler

import (
	"order-manager/internal/adapters/mongodb"
	"order-manager/internal/adapters/rabbitmq"
	"order-manager/internal/application"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Handlers struct {
	OrderHandler OrderHandler
}

func GetHandlers(db *mongo.Client, conn *amqp.Connection) (*Handlers, error) {
	orderRepository := mongodb.NewOrderRepository(db)
	orderPublisher, err := rabbitmq.NewPublisher(conn)
	if err != nil {
		return nil, err
	}
	orderService := application.NewOrderService(orderRepository, orderPublisher)
	orderHandler := newOrderHandler(orderService)
	return &Handlers{
		OrderHandler: orderHandler,
	}, nil
}
