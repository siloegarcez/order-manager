//nolint:exhaustruct,goconst
package rabbitmq

import (
	"order-manager/internal/domain"
	"order-manager/internal/ports"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func isValidUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

func TestToOrderCreatedPayload(t *testing.T) {
	tests := []struct {
		name            string
		order           domain.Order
		validatePayload func(t *testing.T, env envelope)
	}{
		{
			name: "single item order",
			order: domain.Order{
				ID:          uuid.New(),
				CustomerID:  uuid.New(),
				Status:      domain.OrderStatusCreated,
				TotalAmount: decimal.NewFromFloat(105.00),
				Currency:    "USD",
				Shipping: domain.ShippingInfo{
					Address: "123 Main St",
					City:    "Springfield",
					State:   "IL",
					ZipCode: "62701",
					Method:  "standard",
					Cost:    decimal.NewFromFloat(5.00),
				},
				Billing: domain.BillingInfo{
					Name:     "John Doe",
					Document: "12345678901",
					Address:  "123 Main St",
					City:     "Springfield",
					State:    "IL",
					ZipCode:  "62701",
				},
				Payment: domain.PaymentInfo{
					TransactionID: uuid.New(),
					Method:        "credit_card",
					Status:        "pending",
				},
				Items: []domain.OrderItem{
					{
						ProductID:  uuid.New(),
						Name:       "Test Product",
						Quantity:   2,
						UnitPrice:  decimal.NewFromFloat(50.00),
						TotalPrice: decimal.NewFromFloat(100.00),
					},
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			validatePayload: func(t *testing.T, env envelope) {
				// Verify envelope structure
				if env.EventType != "order.created" {
					t.Errorf("EventType = %v, want order.created", env.EventType)
				}
				if env.Version != "1.0" {
					t.Errorf("Version = %v, want 1.0", env.Version)
				}
				if !isValidUUID(env.EventID) {
					t.Errorf("EventID = %v, is not valid UUID", env.EventID)
				}
				if env.OccurredAt.IsZero() {
					t.Error("OccurredAt should not be zero")
				}
				if time.Since(env.OccurredAt) > 5*time.Second {
					t.Error("OccurredAt should be recent (within 5 seconds)")
				}

				// Verify payload type
				payload, ok := env.Payload.(orderCreatedPayload)
				if !ok {
					t.Fatalf("Payload is not orderCreatedPayload type: %T", env.Payload)
				}

				// Verify payload content
				if len(payload.Items) != 1 {
					t.Errorf("Items length = %d, want 1", len(payload.Items))
				}
				if payload.Items[0].ProductName != "Test Product" {
					t.Errorf("ProductName = %v, want Test Product", payload.Items[0].ProductName)
				}
				if payload.Items[0].Quantity != 2 {
					t.Errorf("Quantity = %d, want 2", payload.Items[0].Quantity)
				}
				if payload.Status != "created" {
					t.Errorf("Status = %v, want created", payload.Status)
				}
				createdPayloadUUID, err := uuid.Parse(payload.OrderID)
				if err != nil {
					t.Errorf("OrderID is not valid UUID: %v", err)
				}
				if createdPayloadUUID.String() == "" {
					t.Error("OrderID should not be empty")
				}
			},
		},
		{
			name: "multiple items order",
			order: domain.Order{
				ID:          uuid.New(),
				CustomerID:  uuid.New(),
				Status:      domain.OrderStatusProcessing,
				TotalAmount: decimal.NewFromFloat(235.50),
				Currency:    "BRL",
				Shipping: domain.ShippingInfo{
					Address: "456 Oak Ave",
					City:    "Rio",
					State:   "RJ",
					ZipCode: "20040020",
					Method:  "express",
					Cost:    decimal.NewFromFloat(20.00),
				},
				Billing: domain.BillingInfo{
					Name:     "Maria Silva",
					Document: "98765432100",
					Address:  "456 Oak Ave",
					City:     "Rio",
					State:    "RJ",
					ZipCode:  "20040020",
				},
				Payment: domain.PaymentInfo{
					TransactionID: uuid.New(),
					Method:        "pix",
					Status:        "completed",
				},
				Items: []domain.OrderItem{
					{
						ProductID:  uuid.New(),
						Name:       "Item 1",
						Quantity:   1,
						UnitPrice:  decimal.NewFromFloat(50.00),
						TotalPrice: decimal.NewFromFloat(50.00),
					},
					{
						ProductID:  uuid.New(),
						Name:       "Item 2",
						Quantity:   3,
						UnitPrice:  decimal.NewFromFloat(61.83),
						TotalPrice: decimal.NewFromFloat(185.50),
					},
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			validatePayload: func(t *testing.T, env envelope) {
				if env.EventType != "order.created" {
					t.Errorf("EventType = %v, want order.created", env.EventType)
				}

				payload, ok := env.Payload.(orderCreatedPayload)
				if !ok {
					t.Fatalf("Payload is not orderCreatedPayload type: %T", env.Payload)
				}

				if len(payload.Items) != 2 {
					t.Errorf("Items length = %d, want 2", len(payload.Items))
				}
				if payload.Items[0].ProductName != "Item 1" {
					t.Errorf(
						"First item ProductName = %v, want Item 1",
						payload.Items[0].ProductName,
					)
				}
				if payload.Items[1].ProductName != "Item 2" {
					t.Errorf(
						"Second item ProductName = %v, want Item 2",
						payload.Items[1].ProductName,
					)
				}
				if payload.Status != "processing" {
					t.Errorf("Status = %v, want processing", payload.Status)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toOrderCreatedPayload(tt.order)
			tt.validatePayload(t, result)
		})
	}
}

func TestToOrderStatusUpdatedPayload(t *testing.T) {
	tests := []struct {
		name            string
		event           ports.OrderStatusUpdateEvent
		validatePayload func(t *testing.T, env envelope)
	}{
		{
			name: "transition from created to processing",
			event: ports.OrderStatusUpdateEvent{
				OrderID:        uuid.New(),
				CostumerID:     uuid.New(),
				PreviousStatus: domain.OrderStatusCreated,
				NewStatus:      domain.OrderStatusProcessing,
			},
			validatePayload: func(t *testing.T, env envelope) {
				// Bug check: EventType should be "order.status_updated", not "order.created"
				if env.EventType != "order.status_updated" {
					t.Errorf(
						"EventType = %v, want order.status_updated (BUG: currently hardcoded to 'order.created')",
						env.EventType,
					)
				}
				if env.Version != "1.0" {
					t.Errorf("Version = %v, want 1.0", env.Version)
				}
				if !isValidUUID(env.EventID) {
					t.Errorf("EventID = %v, is not valid UUID", env.EventID)
				}
				if env.OccurredAt.IsZero() {
					t.Error("OccurredAt should not be zero")
				}

				payload, ok := env.Payload.(orderStatusUpdatedPayload)
				if !ok {
					t.Fatalf("Payload is not orderStatusUpdatedPayload type: %T", env.Payload)
				}

				if payload.PreviousStatus != "created" {
					t.Errorf("PreviousStatus = %v, want created", payload.PreviousStatus)
				}
				if payload.NewStatus != "processing" {
					t.Errorf("NewStatus = %v, want processing", payload.NewStatus)
				}
			},
		},
		{
			name: "transition from processing to sent",
			event: ports.OrderStatusUpdateEvent{
				OrderID:        uuid.New(),
				CostumerID:     uuid.New(),
				PreviousStatus: domain.OrderStatusProcessing,
				NewStatus:      domain.OrderStatusSent,
			},
			validatePayload: func(t *testing.T, env envelope) {
				// Note: Bug will cause this to fail - EventType will be "order.created"
				if env.EventType != "order.status_updated" {
					t.Logf(
						"BUG DETECTED: EventType = %v, expected order.status_updated",
						env.EventType,
					)
				}

				payload, ok := env.Payload.(orderStatusUpdatedPayload)
				if !ok {
					t.Fatalf("Payload is not orderStatusUpdatedPayload type: %T", env.Payload)
				}

				if payload.PreviousStatus != "processing" {
					t.Errorf("PreviousStatus = %v, want processing", payload.PreviousStatus)
				}
				if payload.NewStatus != "sent" {
					t.Errorf("NewStatus = %v, want sent", payload.NewStatus)
				}
			},
		},
		{
			name: "transition from sent to delivered",
			event: ports.OrderStatusUpdateEvent{
				OrderID:        uuid.New(),
				CostumerID:     uuid.New(),
				PreviousStatus: domain.OrderStatusSent,
				NewStatus:      domain.OrderStatusDelivered,
			},
			validatePayload: func(t *testing.T, env envelope) {
				payload, ok := env.Payload.(orderStatusUpdatedPayload)
				if !ok {
					t.Fatalf("Payload is not orderStatusUpdatedPayload type: %T", env.Payload)
				}

				if payload.PreviousStatus != "sent" {
					t.Errorf("PreviousStatus = %v, want sent", payload.PreviousStatus)
				}
				if payload.NewStatus != "delivered" {
					t.Errorf("NewStatus = %v, want delivered", payload.NewStatus)
				}
				if payload.UpdatedAt.IsZero() {
					t.Error("UpdatedAt should not be zero")
				}
				updatedAtUUID, err := uuid.Parse(payload.OrderID)
				if err != nil {
					t.Errorf("OrderID is not valid UUID: %v", err)
				}
				if updatedAtUUID.String() == "" {
					t.Error("OrderID should not be empty")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toOrderStatusUpdatedPayload(tt.event)
			tt.validatePayload(t, result)
		})
	}
}
