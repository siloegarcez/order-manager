package rabbitmq

import (
	"order-manager/internal/domain"
	"order-manager/internal/ports"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type envelope struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	Version    string    `json:"version"`
	OccurredAt time.Time `json:"occurred_at"`
	Payload    any       `json:"payload"`
}

type orderCreatedPayload struct {
	OrderID     string             `json:"order_id"`
	CustomerID  string             `json:"customer_id"`
	Items       []orderItemPayload `json:"items"`
	TotalAmount decimal.Decimal    `json:"total_amount"`
	Status      string             `json:"status"`
}

type orderItemPayload struct {
	ProductID   string          `json:"product_id"`
	ProductName string          `json:"product_name"`
	Quantity    int64           `json:"quantity"`
	UnitPrice   decimal.Decimal `json:"unit_price"`
	TotalPrice  decimal.Decimal `json:"subtotal"`
}

type orderStatusUpdatedPayload struct {
	OrderID        string    `json:"order_id"`
	CustomerID     string    `json:"customer_id"`
	PreviousStatus string    `json:"previous_status"`
	NewStatus      string    `json:"new_status"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func toOrderCreatedPayload(order domain.Order) envelope {
	items := make([]orderItemPayload, len(order.Items))

	for i, item := range order.Items {
		items[i] = orderItemPayload{
			ProductID:   item.ProductID.String(),
			ProductName: item.Name,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.TotalPrice,
		}
	}

	return envelope{
		EventID:    uuid.NewString(),
		EventType:  "order.created",
		Version:    "1.0",
		OccurredAt: time.Now().UTC(),
		Payload: orderCreatedPayload{
			OrderID:     order.ID.String(),
			CustomerID:  order.CustomerID.String(),
			Items:       items,
			TotalAmount: order.TotalAmount,
			Status:      string(order.Status),
		},
	}
}

func toOrderStatusUpdatedPayload(event ports.OrderStatusUpdateEvent) envelope {
	return envelope{
		EventID:    uuid.NewString(),
		EventType:  "order.status_updated",
		Version:    "1.0",
		OccurredAt: time.Now().UTC(),
		Payload: orderStatusUpdatedPayload{
			OrderID:        event.OrderID.String(),
			CustomerID:     event.CostumerID.String(),
			PreviousStatus: string(event.PreviousStatus),
			NewStatus:      string(event.NewStatus),
			UpdatedAt:      time.Now().UTC(),
		},
	}
}
