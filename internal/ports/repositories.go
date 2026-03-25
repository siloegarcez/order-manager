package ports

import (
	"context"
	"order-manager/internal/domain"

	"github.com/google/uuid"
)

type (
	OrderRepository interface {
		Ping(ctx context.Context) error
		CreateOrder(ctx context.Context, order domain.Order) (domain.Order, error)
		GetOrderByID(ctx context.Context, orderID uuid.UUID) (domain.Order, error)
		UpdateOrderStatusByID(
			ctx context.Context,
			orderID uuid.UUID,
			status domain.OrderStatus,
		) (domain.Order, error)
	}
)
