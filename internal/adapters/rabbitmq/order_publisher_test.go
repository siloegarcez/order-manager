package rabbitmq

import (
	"context"
	"errors"
	"order-manager/internal/domain"
	"order-manager/internal/ports"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func sampleDomainOrder() domain.Order {
	now := time.Now()
	return domain.Order{
		ID:          uuid.New(),
		CustomerID:  uuid.New(),
		Status:      domain.OrderStatusCreated,
		TotalAmount: decimal.NewFromInt(10),
		Currency:    "USD",
		Shipping: domain.ShippingInfo{
			Address: "A",
			City:    "B",
			State:   "C",
			ZipCode: "D",
			Method:  "standard",
			Cost:    decimal.NewFromInt(1),
		},
		Billing: domain.BillingInfo{
			Name:     "N",
			Document: "123",
			Address:  "A",
			City:     "B",
			State:    "C",
			ZipCode:  "D",
		},
		Payment: domain.PaymentInfo{
			TransactionID: uuid.New(),
			Method:        "pix",
			Status:        "pending",
		},
		Items: []domain.OrderItem{{
			ProductID:  uuid.New(),
			Name:       "i",
			Quantity:   1,
			UnitPrice:  decimal.NewFromInt(9),
			TotalPrice: decimal.NewFromInt(9),
		}},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestOrderEventString(t *testing.T) {
	if OrderCreated.String() != string(OrderCreated) {
		t.Fatalf("unexpected order created string: %s", OrderCreated.String())
	}
	if OrderStatusUpdated.String() != string(OrderStatusUpdated) {
		t.Fatalf("unexpected order status updated string: %s", OrderStatusUpdated.String())
	}
}

func TestOrderPublisherPingNilConnection(t *testing.T) {
	p := &orderPublisher{conn: nil, channel: nil}
	err := p.Ping(context.Background())
	if err == nil {
		t.Fatal("expected error for nil connection")
	}
	if !errors.Is(err, ErrClosedConnection) {
		t.Fatalf("expected ErrClosedConnection, got: %v", err)
	}
}

func TestOrderPublisherPublishInvalidEventType(t *testing.T) {
	p := &orderPublisher{conn: nil, channel: nil}
	err := p.publish(context.Background(), OrderEvent("unknown.event"), []byte(`{}`))
	if err == nil {
		t.Fatal("expected invalid event type error")
	}
	if !errors.Is(err, ErrInvalidEventType) {
		t.Fatalf("expected ErrInvalidEventType, got: %v", err)
	}
	if !strings.Contains(err.Error(), "unknown.event") {
		t.Fatalf("expected error to include event type, got: %v", err)
	}
}

func TestOrderPublisherPublishOrderEventPanicsWithNilChannel(t *testing.T) {
	p := &orderPublisher{conn: nil, channel: nil}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic with nil channel")
		}
	}()

	p.PublishOrderEvent(context.Background(), sampleDomainOrder())
}

func TestOrderPublisherPublishOrderStatusUpdateEventPanicsWithNilChannel(t *testing.T) {
	p := &orderPublisher{conn: nil, channel: nil}
	event := ports.OrderStatusUpdateEvent{
		OrderID:        uuid.New(),
		CostumerID:     uuid.New(),
		PreviousStatus: domain.OrderStatusCreated,
		NewStatus:      domain.OrderStatusProcessing,
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic with nil channel")
		}
	}()

	p.PublishOrderStatusUpdateEvent(context.Background(), event)
}
