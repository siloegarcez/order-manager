package application

import (
	"context"
	"errors"
	"order-manager/internal/ports"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func NewOrderService(
	orderRepository ports.OrderRepository,
	orderPublisher ports.OrderPublisher,
) ports.OrderService {
	return &orderService{
		orderRepository: orderRepository,
		orderPublisher:  orderPublisher,
	}
}

type orderService struct {
	orderRepository ports.OrderRepository
	orderPublisher  ports.OrderPublisher
}

// GetHealth implements [ports.OrderService].
func (o *orderService) GetHealth(ctx context.Context) error {
	err := o.orderRepository.Ping(ctx)

	if err != nil {
		return err
	}

	return o.orderPublisher.Ping(ctx)
}

// CreateOrder implements [ports.OrderService].
func (o *orderService) CreateOrder(
	ctx context.Context,
	order ports.CreateOrder,
) (ports.OrderRes, error) {
	newOrder, err := order.ToDomain()

	if err != nil {
		return ports.OrderRes{}, err
	}

	_, err = o.orderRepository.CreateOrder(ctx, newOrder)

	if err != nil {
		return ports.OrderRes{}, err
	}

	go o.orderPublisher.PublishOrderEvent(context.WithoutCancel(ctx), newOrder)

	return mapDomainOrderToOrderRes(newOrder), nil
}

// GetOrderByID implements [ports.OrderService].
func (o *orderService) GetOrderByID(
	ctx context.Context,
	orderID uuid.UUID,
) (ports.OrderRes, error) {
	order, err := o.orderRepository.GetOrderByID(ctx, orderID)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ports.OrderRes{}, ErrOrderNotFound
	}
	if err != nil {
		return ports.OrderRes{}, err
	}

	return mapDomainOrderToOrderRes(order), nil
}

// UpdateOrderStatusByID implements [ports.OrderService].
func (o *orderService) UpdateOrderStatusByID(
	ctx context.Context,
	orderID uuid.UUID,
	update ports.UpdateOrderStatus,
) (ports.OrderRes, error) {
	order, err := o.orderRepository.GetOrderByID(ctx, orderID)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ports.OrderRes{}, ErrOrderNotFound
	}
	if err != nil {
		return ports.OrderRes{}, err
	}

	if !order.Status.IsValid() || !order.Status.CanTransitionTo(update.Status) {
		return ports.OrderRes{}, ErrInvalidOrderStatusTransition
	}

	updatedOrder, err := o.orderRepository.UpdateOrderStatusByID(ctx, orderID, update.Status)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ports.OrderRes{}, ErrOrderNotFound
	}
	if err != nil {
		return ports.OrderRes{}, err
	}

	go o.orderPublisher.PublishOrderStatusUpdateEvent(
		context.WithoutCancel(ctx),
		ports.OrderStatusUpdateEvent{
			OrderID:        updatedOrder.ID,
			CostumerID:     updatedOrder.CustomerID,
			PreviousStatus: order.Status,
			NewStatus:      updatedOrder.Status,
		},
	)

	return mapDomainOrderToOrderRes(updatedOrder), nil
}
