package mongodb

import (
	"order-manager/internal/domain"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestToShippingDocument(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.ShippingInfo
		validate func(t *testing.T, result shippingDocument)
	}{
		{
			name: "valid shipping info",
			input: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "Springfield",
				State:   "IL",
				ZipCode: "62701",
				Method:  "standard",
				Cost:    decimal.NewFromFloat(10.50),
			},
			validate: func(t *testing.T, result shippingDocument) {
				if result.Address != "123 Main St" {
					t.Errorf("Address = %v, want 123 Main St", result.Address)
				}
				if result.City != "Springfield" {
					t.Errorf("City = %v, want Springfield", result.City)
				}
				if result.State != "IL" {
					t.Errorf("State = %v, want IL", result.State)
				}
				if result.ZipCode != "62701" {
					t.Errorf("ZipCode = %v, want 62701", result.ZipCode)
				}
				if result.Method != "standard" {
					t.Errorf("Method = %v, want standard", result.Method)
				}
				if result.Cost != "10.5" {
					t.Errorf("Cost = %v, want 10.5", result.Cost)
				}
			},
		},
		{
			name: "express shipping",
			input: domain.ShippingInfo{
				Address: "456 Oak Ave",
				City:    "Chicago",
				State:   "IL",
				ZipCode: "60601",
				Method:  "express",
				Cost:    decimal.NewFromFloat(25.00),
			},
			validate: func(t *testing.T, result shippingDocument) {
				if result.Method != "express" {
					t.Errorf("Method = %v, want express", result.Method)
				}
				if result.Cost != "25" {
					t.Errorf("Cost = %v, want 25", result.Cost)
				}
			},
		},
		{
			name: "zero shipping cost",
			input: domain.ShippingInfo{
				Address: "789 Pickup St",
				City:    "Denver",
				State:   "CO",
				ZipCode: "80201",
				Method:  "pickup",
				Cost:    decimal.NewFromFloat(0),
			},
			validate: func(t *testing.T, result shippingDocument) {
				if result.Cost != "0" {
					t.Errorf("Cost = %v, want 0", result.Cost)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toShippingDocument(tt.input)
			tt.validate(t, result)
		})
	}
}

func TestToBillingDocument(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.BillingInfo
		validate func(t *testing.T, result billingDocument)
	}{
		{
			name: "valid billing info",
			input: domain.BillingInfo{
				Name:     "John Doe",
				Document: "12345678901",
				Address:  "123 Main St",
				City:     "Springfield",
				State:    "IL",
				ZipCode:  "62701",
			},
			validate: func(t *testing.T, result billingDocument) {
				if result.Name != "John Doe" {
					t.Errorf("Name = %v, want John Doe", result.Name)
				}
				if result.Document != "12345678901" {
					t.Errorf("Document = %v, want 12345678901", result.Document)
				}
				if result.Address != "123 Main St" {
					t.Errorf("Address = %v, want 123 Main St", result.Address)
				}
				if result.City != "Springfield" {
					t.Errorf("City = %v, want Springfield", result.City)
				}
				if result.State != "IL" {
					t.Errorf("State = %v, want IL", result.State)
				}
				if result.ZipCode != "62701" {
					t.Errorf("ZipCode = %v, want 62701", result.ZipCode)
				}
			},
		},
		{
			name: "different person",
			input: domain.BillingInfo{
				Name:     "Jane Smith",
				Document: "98765432100",
				Address:  "456 Oak Ave",
				City:     "Chicago",
				State:    "IL",
				ZipCode:  "60601",
			},
			validate: func(t *testing.T, result billingDocument) {
				if result.Name != "Jane Smith" {
					t.Errorf("Name = %v, want Jane Smith", result.Name)
				}
				if result.Document != "98765432100" {
					t.Errorf("Document = %v, want 98765432100", result.Document)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toBillingDocument(tt.input)
			tt.validate(t, result)
		})
	}
}

func TestToPaymentDocument(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.PaymentInfo
		validate func(t *testing.T, result paymentDocument)
	}{
		{
			name: "credit card payment",
			input: domain.PaymentInfo{
				TransactionID: uuid.New(),
				Method:        "credit_card",
				Status:        "pending",
			},
			validate: func(t *testing.T, result paymentDocument) {
				if result.Method != "credit_card" {
					t.Errorf("Method = %v, want credit_card", result.Method)
				}
				if result.Status != "pending" {
					t.Errorf("Status = %v, want pending", result.Status)
				}
				if result.TransactionID == "" {
					t.Error("TransactionID should not be empty")
				}
			},
		},
		{
			name: "pix payment",
			input: domain.PaymentInfo{
				TransactionID: uuid.New(),
				Method:        "pix",
				Status:        "completed",
			},
			validate: func(t *testing.T, result paymentDocument) {
				if result.Method != "pix" {
					t.Errorf("Method = %v, want pix", result.Method)
				}
				if result.Status != "completed" {
					t.Errorf("Status = %v, want completed", result.Status)
				}
			},
		},
		{
			name: "boleto payment",
			input: domain.PaymentInfo{
				TransactionID: uuid.New(),
				Method:        "boleto",
				Status:        "failed",
			},
			validate: func(t *testing.T, result paymentDocument) {
				if result.Method != "boleto" {
					t.Errorf("Method = %v, want boleto", result.Method)
				}
				if result.Status != "failed" {
					t.Errorf("Status = %v, want failed", result.Status)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toPaymentDocument(tt.input)
			tt.validate(t, result)
		})
	}
}

func TestToItemDocuments(t *testing.T) {
	tests := []struct {
		name     string
		input    []domain.OrderItem
		validate func(t *testing.T, result []itemDocument)
	}{
		{
			name: "single item",
			input: []domain.OrderItem{
				{
					ProductID:  uuid.New(),
					Name:       "Test Product",
					Quantity:   2,
					UnitPrice:  decimal.NewFromFloat(50.00),
					TotalPrice: decimal.NewFromFloat(100.00),
				},
			},
			validate: func(t *testing.T, result []itemDocument) {
				if len(result) != 1 {
					t.Errorf("Length = %d, want 1", len(result))
				}
				if result[0].Name != "Test Product" {
					t.Errorf("Name = %v, want Test Product", result[0].Name)
				}
				if result[0].Quantity != 2 {
					t.Errorf("Quantity = %d, want 2", result[0].Quantity)
				}
				if result[0].UnitPrice != "50" {
					t.Errorf("UnitPrice = %v, want 50", result[0].UnitPrice)
				}
				if result[0].TotalPrice != "100" {
					t.Errorf("TotalPrice = %v, want 100", result[0].TotalPrice)
				}
			},
		},
		{
			name: "multiple items",
			input: []domain.OrderItem{
				{
					ProductID:  uuid.New(),
					Name:       "Product 1",
					Quantity:   1,
					UnitPrice:  decimal.NewFromFloat(25.00),
					TotalPrice: decimal.NewFromFloat(25.00),
				},
				{
					ProductID:  uuid.New(),
					Name:       "Product 2",
					Quantity:   3,
					UnitPrice:  decimal.NewFromFloat(15.50),
					TotalPrice: decimal.NewFromFloat(46.50),
				},
			},
			validate: func(t *testing.T, result []itemDocument) {
				if len(result) != 2 {
					t.Errorf("Length = %d, want 2", len(result))
				}
				if result[0].Name != "Product 1" {
					t.Errorf("First item name = %v, want Product 1", result[0].Name)
				}
				if result[1].Name != "Product 2" {
					t.Errorf("Second item name = %v, want Product 2", result[1].Name)
				}
			},
		},
		{
			name:  "empty items",
			input: []domain.OrderItem{},
			validate: func(t *testing.T, result []itemDocument) {
				if len(result) != 0 {
					t.Errorf("Length = %d, want 0", len(result))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := toItemDocuments(tt.input)
			if err != nil {
				t.Fatalf("toItemDocuments() error = %v", err)
			}
			tt.validate(t, result)
		})
	}
}

func TestToDocument(t *testing.T) {
	customerID := uuid.New()
	productID := uuid.New()
	now := time.Now()

	tests := []struct {
		name     string
		input    domain.Order
		validate func(t *testing.T, result orderDocument)
	}{
		{
			name: "valid order with single item",
			input: domain.Order{
				ID:          uuid.New(),
				CustomerID:  customerID,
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
						ProductID:  productID,
						Name:       "Test Product",
						Quantity:   2,
						UnitPrice:  decimal.NewFromFloat(50.00),
						TotalPrice: decimal.NewFromFloat(100.00),
					},
				},
				CreatedAt: now,
				UpdatedAt: now,
			},
			validate: func(t *testing.T, result orderDocument) {
				if result.Status != "created" {
					t.Errorf("Status = %v, want created", result.Status)
				}
				if result.Currency != "USD" {
					t.Errorf("Currency = %v, want USD", result.Currency)
				}
				if result.TotalAmount != "105" {
					t.Errorf("TotalAmount = %v, want 105", result.TotalAmount)
				}
				if len(result.Items) != 1 {
					t.Errorf("Items length = %d, want 1", len(result.Items))
				}
				if result.Shipping.Method != "standard" {
					t.Errorf("Shipping method = %v, want standard", result.Shipping.Method)
				}
				if result.Billing.Name != "John Doe" {
					t.Errorf("Billing name = %v, want John Doe", result.Billing.Name)
				}
				if result.Payment.Method != "credit_card" {
					t.Errorf("Payment method = %v, want credit_card", result.Payment.Method)
				}
			},
		},
		{
			name: "valid order with multiple items",
			input: domain.Order{
				ID:          uuid.New(),
				CustomerID:  customerID,
				Status:      domain.OrderStatusProcessing,
				TotalAmount: decimal.NewFromFloat(150.00),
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
						Quantity:   2,
						UnitPrice:  decimal.NewFromFloat(40.00),
						TotalPrice: decimal.NewFromFloat(80.00),
					},
				},
				CreatedAt: now,
				UpdatedAt: now,
			},
			validate: func(t *testing.T, result orderDocument) {
				if result.Status != "processing" {
					t.Errorf("Status = %v, want processing", result.Status)
				}
				if result.Currency != "BRL" {
					t.Errorf("Currency = %v, want BRL", result.Currency)
				}
				if len(result.Items) != 2 {
					t.Errorf("Items length = %d, want 2", len(result.Items))
				}
				if result.CreatedAt != now {
					t.Errorf("CreatedAt mismatch")
				}
				if result.UpdatedAt != now {
					t.Errorf("UpdatedAt mismatch")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := toDocument(tt.input)
			if err != nil {
				t.Fatalf("toDocument() error = %v", err)
			}
			tt.validate(t, result)
		})
	}
}
