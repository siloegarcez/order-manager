package ports

import (
	"context"
	"order-manager/internal/domain"

	"github.com/google/uuid"
)

type (
	OrderPublisher interface {
		PublishOrderEvent(ctx context.Context, order domain.Order)
		PublishOrderStatusUpdateEvent(ctx context.Context, event OrderStatusUpdateEvent)
		Ping(ctx context.Context) error
	}
)

type (
	OrderStatusUpdateEvent struct {
		OrderID        uuid.UUID
		CostumerID     uuid.UUID
		PreviousStatus domain.OrderStatus
		NewStatus      domain.OrderStatus
	}
)
