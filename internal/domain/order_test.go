package domain_test

import (
	"errors"
	"order-manager/internal/domain"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewOrder(t *testing.T) {
	validCustomerID := uuid.New()
	validProductID := uuid.New()
	validTransactionID := uuid.New()

	validItem := domain.OrderItem{
		ProductID:  validProductID,
		Name:       "Test Product",
		Quantity:   2,
		UnitPrice:  decimal.NewFromFloat(10.00),
		TotalPrice: decimal.NewFromFloat(20.00),
	}

	validShipping := domain.ShippingInfo{
		Address: "123 Main St",
		City:    "Springfield",
		State:   "IL",
		ZipCode: "62701",
		Method:  "standard",
		Cost:    decimal.NewFromFloat(5.00),
	}

	validBilling := domain.BillingInfo{
		Name:     "John Doe",
		Document: "12345678901",
		Address:  "123 Main St",
		City:     "Springfield",
		State:    "IL",
		ZipCode:  "62701",
	}

	validPayment := domain.PaymentInfo{
		TransactionID: validTransactionID,
		Method:        "credit_card",
		Status:        "pending",
	}

	tests := []struct {
		name       string
		customerID uuid.UUID
		currency   string
		items      []domain.OrderItem
		shipping   domain.ShippingInfo
		billing    domain.BillingInfo
		payment    domain.PaymentInfo
		wantErr    bool
		errMsg     error
	}{
		{
			name:       "valid order creation",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing:    validBilling,
			payment:    validPayment,
			wantErr:    false,
			errMsg:     nil,
		},
		{
			name:       "invalid customer id - nil uuid",
			customerID: uuid.Nil,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing:    validBilling,
			payment:    validPayment,
			wantErr:    true,
			errMsg:     domain.ErrInvalidCustomerID,
		},
		{
			name:       "invalid currency - empty",
			customerID: validCustomerID,
			currency:   "",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing:    validBilling,
			payment:    validPayment,
			wantErr:    true,
			errMsg:     domain.ErrInvalidCurrency,
		},
		{
			name:       "invalid currency - whitespace",
			customerID: validCustomerID,
			currency:   "   ",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing:    validBilling,
			payment:    validPayment,
			wantErr:    true,
			errMsg:     domain.ErrInvalidCurrency,
		},
		{
			name:       "invalid items - empty list",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{},
			shipping:   validShipping,
			billing:    validBilling,
			payment:    validPayment,
			wantErr:    true,
			errMsg:     domain.ErrOrderRequiresItems,
		},
		{
			name:       "invalid item - nil product id",
			customerID: validCustomerID,
			currency:   "USD",
			items: []domain.OrderItem{
				{
					ProductID:  uuid.Nil,
					Name:       "Test Product",
					Quantity:   1,
					UnitPrice:  decimal.NewFromFloat(10.00),
					TotalPrice: decimal.NewFromFloat(10.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  true,
			errMsg:   domain.ErrInvalidProductID,
		},
		{
			name:       "invalid item - empty name",
			customerID: validCustomerID,
			currency:   "USD",
			items: []domain.OrderItem{
				{
					ProductID:  validProductID,
					Name:       "",
					Quantity:   1,
					UnitPrice:  decimal.NewFromFloat(10.00),
					TotalPrice: decimal.NewFromFloat(10.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  true,
			errMsg:   domain.ErrInvalidItemName,
		},
		{
			name:       "invalid item - zero quantity",
			customerID: validCustomerID,
			currency:   "USD",
			items: []domain.OrderItem{
				{
					ProductID:  validProductID,
					Name:       "Test Product",
					Quantity:   0,
					UnitPrice:  decimal.NewFromFloat(10.00),
					TotalPrice: decimal.NewFromFloat(0.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  true,
			errMsg:   domain.ErrInvalidQuantity,
		},
		{
			name:       "invalid item - negative quantity",
			customerID: validCustomerID,
			currency:   "USD",
			items: []domain.OrderItem{
				{
					ProductID:  validProductID,
					Name:       "Test Product",
					Quantity:   -1,
					UnitPrice:  decimal.NewFromFloat(10.00),
					TotalPrice: decimal.NewFromFloat(-10.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  true,
			errMsg:   domain.ErrInvalidQuantity,
		},
		{
			name:       "invalid item - negative unit price",
			customerID: validCustomerID,
			currency:   "USD",
			items: []domain.OrderItem{
				{
					ProductID:  validProductID,
					Name:       "Test Product",
					Quantity:   1,
					UnitPrice:  decimal.NewFromFloat(-10.00),
					TotalPrice: decimal.NewFromFloat(-10.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  true,
			errMsg:   domain.ErrInvalidItemPrice,
		},
		{
			name:       "invalid item - item total mismatch",
			customerID: validCustomerID,
			currency:   "USD",
			items: []domain.OrderItem{
				{
					ProductID:  validProductID,
					Name:       "Test Product",
					Quantity:   2,
					UnitPrice:  decimal.NewFromFloat(10.00),
					TotalPrice: decimal.NewFromFloat(25.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  true,
			errMsg:   domain.ErrItemTotalMismatch,
		},
		{
			name:       "invalid shipping - empty address",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "",
				City:    "Springfield",
				State:   "IL",
				ZipCode: "62701",
				Method:  "standard",
				Cost:    decimal.NewFromFloat(5.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidShipping,
		},
		{
			name:       "invalid shipping - empty city",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "",
				State:   "IL",
				ZipCode: "62701",
				Method:  "standard",
				Cost:    decimal.NewFromFloat(5.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidShipping,
		},
		{
			name:       "invalid shipping - empty state",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "Springfield",
				State:   "",
				ZipCode: "62701",
				Method:  "standard",
				Cost:    decimal.NewFromFloat(5.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidShipping,
		},
		{
			name:       "invalid shipping - empty zip code",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "Springfield",
				State:   "IL",
				ZipCode: "",
				Method:  "standard",
				Cost:    decimal.NewFromFloat(5.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidShipping,
		},
		{
			name:       "invalid shipping - empty method",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "Springfield",
				State:   "IL",
				ZipCode: "62701",
				Method:  "",
				Cost:    decimal.NewFromFloat(5.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidShipping,
		},
		{
			name:       "invalid shipping - negative cost",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "Springfield",
				State:   "IL",
				ZipCode: "62701",
				Method:  "standard",
				Cost:    decimal.NewFromFloat(-5.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidShippingCost,
		},
		{
			name:       "invalid billing - empty name",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing: domain.BillingInfo{
				Name:     "",
				Document: "12345678901",
				Address:  "123 Main St",
				City:     "Springfield",
				State:    "IL",
				ZipCode:  "62701",
			},
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidBilling,
		},
		{
			name:       "invalid billing - empty document",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing: domain.BillingInfo{
				Name:     "John Doe",
				Document: "",
				Address:  "123 Main St",
				City:     "Springfield",
				State:    "IL",
				ZipCode:  "62701",
			},
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidBilling,
		},
		{
			name:       "invalid billing - empty address",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing: domain.BillingInfo{
				Name:     "John Doe",
				Document: "12345678901",
				Address:  "",
				City:     "Springfield",
				State:    "IL",
				ZipCode:  "62701",
			},
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidBilling,
		},
		{
			name:       "invalid billing - empty city",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing: domain.BillingInfo{
				Name:     "John Doe",
				Document: "12345678901",
				Address:  "123 Main St",
				City:     "",
				State:    "IL",
				ZipCode:  "62701",
			},
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidBilling,
		},
		{
			name:       "invalid billing - empty state",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing: domain.BillingInfo{
				Name:     "John Doe",
				Document: "12345678901",
				Address:  "123 Main St",
				City:     "Springfield",
				State:    "",
				ZipCode:  "62701",
			},
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidBilling,
		},
		{
			name:       "invalid billing - empty zip code",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing: domain.BillingInfo{
				Name:     "John Doe",
				Document: "12345678901",
				Address:  "123 Main St",
				City:     "Springfield",
				State:    "IL",
				ZipCode:  "",
			},
			payment: validPayment,
			wantErr: true,
			errMsg:  domain.ErrInvalidBilling,
		},
		{
			name:       "invalid payment - empty method",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing:    validBilling,
			payment: domain.PaymentInfo{
				TransactionID: validTransactionID,
				Method:        "",
				Status:        "pending",
			},
			wantErr: true,
			errMsg:  domain.ErrInvalidPayment,
		},
		{
			name:       "invalid payment - empty status",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping:   validShipping,
			billing:    validBilling,
			payment: domain.PaymentInfo{
				TransactionID: validTransactionID,
				Method:        "credit_card",
				Status:        "",
			},
			wantErr: true,
			errMsg:  domain.ErrInvalidPayment,
		},
		{
			name:       "multiple items valid",
			customerID: validCustomerID,
			currency:   "BRL",
			items: []domain.OrderItem{
				{
					ProductID:  uuid.New(),
					Name:       "Product 1",
					Quantity:   3,
					UnitPrice:  decimal.NewFromFloat(15.50),
					TotalPrice: decimal.NewFromFloat(46.50),
				},
				{
					ProductID:  uuid.New(),
					Name:       "Product 2",
					Quantity:   1,
					UnitPrice:  decimal.NewFromFloat(25.00),
					TotalPrice: decimal.NewFromFloat(25.00),
				},
			},
			shipping: validShipping,
			billing:  validBilling,
			payment:  validPayment,
			wantErr:  false,
			errMsg:   nil,
		},
		{
			name:       "free shipping valid",
			customerID: validCustomerID,
			currency:   "USD",
			items:      []domain.OrderItem{validItem},
			shipping: domain.ShippingInfo{
				Address: "123 Main St",
				City:    "Springfield",
				State:   "IL",
				ZipCode: "62701",
				Method:  "pickup",
				Cost:    decimal.NewFromFloat(0.00),
			},
			billing: validBilling,
			payment: validPayment,
			wantErr: false,
			errMsg:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := domain.NewOrder(
				tt.customerID,
				tt.currency,
				tt.items,
				tt.shipping,
				tt.billing,
				tt.payment,
			)

			if tt.wantErr {
				if gotErr == nil {
					t.Errorf("NewOrder() expected error but got none")
					return
				}
				if !errors.Is(gotErr, tt.errMsg) {
					t.Errorf("NewOrder() error = %v, want %v", gotErr, tt.errMsg)
				}
				return
			}

			if gotErr != nil {
				t.Fatalf("NewOrder() unexpected error: %v", gotErr)
			}

			if got == nil {
				t.Fatal("NewOrder() returned nil order")
			}

			if got.ID == uuid.Nil {
				t.Error("NewOrder() order ID should not be nil")
			}

			if got.CustomerID != tt.customerID {
				t.Errorf("NewOrder() customer ID = %v, want %v", got.CustomerID, tt.customerID)
			}

			if got.Currency != tt.currency {
				t.Errorf("NewOrder() currency = %v, want %v", got.Currency, tt.currency)
			}

			if got.Status != domain.OrderStatusCreated {
				t.Errorf("NewOrder() status = %v, want %v", got.Status, domain.OrderStatusCreated)
			}

			if len(got.Items) != len(tt.items) {
				t.Errorf("NewOrder() items count = %d, want %d", len(got.Items), len(tt.items))
			}

			if got.CreatedAt.IsZero() {
				t.Error("NewOrder() created at should not be zero")
			}

			if got.UpdatedAt.IsZero() {
				t.Error("NewOrder() updated at should not be zero")
			}

			if !got.CreatedAt.Equal(got.UpdatedAt) {
				t.Error("NewOrder() created at should equal updated at")
			}

			// Calculate expected total
			expectedTotal := decimal.NewFromInt(0)
			for _, item := range tt.items {
				expectedTotal = expectedTotal.Add(item.TotalPrice)
			}
			expectedTotal = expectedTotal.Add(tt.shipping.Cost)

			if !got.TotalAmount.Equal(expectedTotal) {
				t.Errorf("NewOrder() total amount = %v, want %v", got.TotalAmount, expectedTotal)
			}
		})
	}
}
