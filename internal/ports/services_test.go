//nolint:exhaustruct,goconst
package ports

import (
	"order-manager/internal/domain"
	"testing"

	"github.com/google/uuid"
)

func TestCreateOrderToDomain(t *testing.T) {
	tests := []struct {
		name        string
		request     CreateOrder
		expectError bool
		validate    func(t *testing.T, order domain.Order)
	}{
		{
			name: "valid request converts to domain order",
			request: CreateOrder{
				CustomerID: uuid.New(),
				Currency:   "USD",
				Shipping: CreateShippingInfo{
					Address: "123 Main St",
					City:    "Springfield",
					State:   "IL",
					ZipCode: "62701",
					Method:  "standard",
					Cost:    5.0,
				},
				Billing: CreateBillingInfo{
					Name:     "John Doe",
					Document: "12345678901",
					Address:  "123 Main St",
					City:     "Springfield",
					State:    "IL",
					ZipCode:  "62701",
				},
				Payment: CreatePaymentInfo{
					TransactionID: uuid.New(),
					Method:        "credit_card",
					Status:        "pending",
				},
				Items: []CreateOrderItem{
					{
						ProductID:  uuid.New(),
						Name:       "Test Product",
						Quantity:   2,
						UnitPrice:  50.0,
						TotalPrice: 100.0,
					},
				},
			},
			expectError: false,
			validate: func(t *testing.T, order domain.Order) {
				if order.Status != domain.OrderStatusCreated {
					t.Errorf("Status = %v, want created", order.Status)
				}
				if order.Currency != "USD" {
					t.Errorf("Currency = %v, want USD", order.Currency)
				}
				if len(order.Items) != 1 {
					t.Errorf("Items length = %d, want 1", len(order.Items))
				}
				if order.Items[0].Name != "Test Product" {
					t.Errorf("Item Name = %v, want Test Product", order.Items[0].Name)
				}
			},
		},
		{
			name: "multiple items convert correctly",
			request: CreateOrder{
				CustomerID: uuid.New(),
				Currency:   "BRL",
				Shipping: CreateShippingInfo{
					Address: "456 Oak Ave",
					City:    "Rio",
					State:   "RJ",
					ZipCode: "20040020",
					Method:  "express",
					Cost:    20.0,
				},
				Billing: CreateBillingInfo{
					Name:     "Maria Silva",
					Document: "98765432100",
					Address:  "456 Oak Ave",
					City:     "Rio",
					State:    "RJ",
					ZipCode:  "20040020",
				},
				Payment: CreatePaymentInfo{
					TransactionID: uuid.New(),
					Method:        "pix",
					Status:        "completed",
				},
				Items: []CreateOrderItem{
					{
						ProductID:  uuid.New(),
						Name:       "Item 1",
						Quantity:   1,
						UnitPrice:  50.0,
						TotalPrice: 50.0,
					},
					{
						ProductID:  uuid.New(),
						Name:       "Item 2",
						Quantity:   3,
						UnitPrice:  30.0,
						TotalPrice: 90.0,
					},
				},
			},
			expectError: false,
			validate: func(t *testing.T, order domain.Order) {
				if len(order.Items) != 2 {
					t.Errorf("Items length = %d, want 2", len(order.Items))
				}
				if order.Items[0].Name != "Item 1" {
					t.Errorf("First item = %v, want Item 1", order.Items[0].Name)
				}
				if order.Items[1].Name != "Item 2" {
					t.Errorf("Second item = %v, want Item 2", order.Items[1].Name)
				}
			},
		},
		{
			name: "invalid customer ID fails",
			request: CreateOrder{
				CustomerID: uuid.Nil,
				Currency:   "USD",
				Items:      []CreateOrderItem{},
			},
			expectError: true,
		},
		{
			name: "empty items fails",
			request: CreateOrder{
				CustomerID: uuid.New(),
				Currency:   "USD",
				Items:      []CreateOrderItem{},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.request.ToDomain()
			if tt.expectError {
				if err == nil {
					t.Error("Expected error, but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
					return
				}
				tt.validate(t, result)
			}
		})
	}
}
