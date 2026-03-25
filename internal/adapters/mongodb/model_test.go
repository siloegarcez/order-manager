//nolint:exhaustruct,goconst
package mongodb

import (
	"order-manager/internal/domain"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestOrderDocumentToDomain(t *testing.T) {
	tests := []struct {
		name        string
		document    orderDocument
		expectError bool
		validate    func(t *testing.T, order domain.Order)
	}{
		{
			name: "valid single item order",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "created",
				TotalAmount: "105.70",
				Currency:    "USD",
				Shipping: shippingDocument{
					Address: "123 Main St",
					City:    "Springfield",
					State:   "IL",
					ZipCode: "62701",
					Method:  "standard",
					Cost:    "5.70",
				},
				Billing: billingDocument{
					Name:     "John Doe",
					Document: "12345678901",
					Address:  "123 Main St",
					City:     "Springfield",
					State:    "IL",
					ZipCode:  "62701",
				},
				Payment: paymentDocument{
					TransactionID: uuid.New().String(),
					Method:        "credit_card",
					Status:        "pending",
				},
				Items: []itemDocument{
					{
						ProductID:  uuid.New().String(),
						Name:       "Test Product",
						Quantity:   2,
						UnitPrice:  "50",
						TotalPrice: "100",
					},
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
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
				if order.Shipping.Method != "standard" {
					t.Errorf("Shipping method = %v, want standard", order.Shipping.Method)
				}
				if order.Billing.Name != "John Doe" {
					t.Errorf("Billing name = %v, want John Doe", order.Billing.Name)
				}
				if order.Payment.Method != "credit_card" {
					t.Errorf("Payment method = %v, want credit_card", order.Payment.Method)
				}
			},
		},
		{
			name: "multiple items order",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "processing",
				TotalAmount: "150.50",
				Currency:    "BRL",
				Shipping: shippingDocument{
					Address: "456 Oak Ave",
					City:    "Rio",
					State:   "RJ",
					ZipCode: "20040020",
					Method:  "express",
					Cost:    "20.50",
				},
				Billing: billingDocument{
					Name:     "Maria Silva",
					Document: "98765432100",
					Address:  "456 Oak Ave",
					City:     "Rio",
					State:    "RJ",
					ZipCode:  "20040020",
				},
				Payment: paymentDocument{
					TransactionID: uuid.New().String(),
					Method:        "pix",
					Status:        "completed",
				},
				Items: []itemDocument{
					{
						ProductID:  uuid.New().String(),
						Name:       "Item 1",
						Quantity:   1,
						UnitPrice:  "50",
						TotalPrice: "50",
					},
					{
						ProductID:  uuid.New().String(),
						Name:       "Item 2",
						Quantity:   2,
						UnitPrice:  "50.25",
						TotalPrice: "100.50",
					},
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectError: false,
			validate: func(t *testing.T, order domain.Order) {
				if order.Status != domain.OrderStatusProcessing {
					t.Errorf("Status = %v, want processing", order.Status)
				}
				if len(order.Items) != 2 {
					t.Errorf("Items length = %d, want 2", len(order.Items))
				}
				if order.Items[0].Name != "Item 1" {
					t.Errorf("First item name = %v, want Item 1", order.Items[0].Name)
				}
				if order.Items[1].Name != "Item 2" {
					t.Errorf("Second item name = %v, want Item 2", order.Items[1].Name)
				}
			},
		},
		{
			name: "invalid order ID",
			document: orderDocument{
				ID:         bson.NewObjectID(),
				OrderID:    "invalid-uuid",
				CustomerID: uuid.New().String(),
			},
			expectError: true,
		},
		{
			name: "invalid customer ID",
			document: orderDocument{
				ID:         bson.NewObjectID(),
				OrderID:    uuid.New().String(),
				CustomerID: "not-a-uuid",
			},
			expectError: true,
		},
		{
			name: "invalid total amount decimal",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "created",
				TotalAmount: "not-a-number",
				Currency:    "USD",
				Shipping: shippingDocument{
					Cost: "5",
				},
				Billing:   billingDocument{},
				Payment:   paymentDocument{TransactionID: uuid.New().String()},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectError: true,
		},
		{
			name: "invalid shipping cost decimal",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "created",
				TotalAmount: "105",
				Currency:    "USD",
				Shipping: shippingDocument{
					Cost: "invalid-decimal",
				},
				Billing:   billingDocument{},
				Payment:   paymentDocument{TransactionID: uuid.New().String()},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectError: true,
		},
		{
			name: "invalid item unit price decimal",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "created",
				TotalAmount: "50",
				Currency:    "USD",
				Shipping: shippingDocument{
					Cost: "5",
				},
				Billing: billingDocument{},
				Payment: paymentDocument{TransactionID: uuid.New().String()},
				Items: []itemDocument{
					{
						ProductID:  uuid.New().String(),
						Name:       "Item",
						Quantity:   1,
						UnitPrice:  "not-decimal",
						TotalPrice: "45",
					},
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectError: true,
		},
		{
			name: "invalid item product ID",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "created",
				TotalAmount: "50",
				Currency:    "USD",
				Shipping: shippingDocument{
					Cost: "5",
				},
				Billing: billingDocument{},
				Payment: paymentDocument{TransactionID: uuid.New().String()},
				Items: []itemDocument{
					{
						ProductID:  "invalid-product-id",
						Name:       "Item",
						Quantity:   1,
						UnitPrice:  "50",
						TotalPrice: "50",
					},
				},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectError: true,
		},
		{
			name: "invalid payment transaction ID",
			document: orderDocument{
				ID:          bson.NewObjectID(),
				OrderID:     uuid.New().String(),
				CustomerID:  uuid.New().String(),
				Status:      "created",
				TotalAmount: "50",
				Currency:    "USD",
				Shipping: shippingDocument{
					Cost: "5",
				},
				Billing:   billingDocument{},
				Payment:   paymentDocument{TransactionID: "not-a-uuid"},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.document.ToDomain()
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
