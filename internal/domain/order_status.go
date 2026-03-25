package domain

type OrderStatus string

const (
	OrderStatusCreated    OrderStatus = "created"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusSent       OrderStatus = "sent"
	OrderStatusDelivered  OrderStatus = "delivered"
)

var validTransitions = map[OrderStatus]OrderStatus{
	OrderStatusCreated:    OrderStatusProcessing,
	OrderStatusProcessing: OrderStatusSent,
	OrderStatusSent:       OrderStatusDelivered,
}

func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusCreated, OrderStatusProcessing, OrderStatusSent, OrderStatusDelivered:
		return true
	}
	return false
}

func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	allowed, ok := validTransitions[s]
	if !ok {
		return false
	}
	return allowed == next
}

func (s OrderStatus) String() string {
	return string(s)
}
