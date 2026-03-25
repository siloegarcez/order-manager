package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func NewOrder(
	customerID uuid.UUID,
	currency string,
	items []OrderItem,
	shipping ShippingInfo,
	billing BillingInfo,
	payment PaymentInfo,
) (*Order, error) {
	if customerID == uuid.Nil {
		return nil, ErrInvalidCustomerID
	}
	currency = strings.TrimSpace(currency)
	if currency == "" {
		return nil, ErrInvalidCurrency
	}
	if len(items) == 0 {
		return nil, ErrOrderRequiresItems
	}
	itemsCopy := make([]OrderItem, len(items))
	var total decimal.Decimal
	for i, it := range items {
		if err := validateOrderItem(it); err != nil {
			return nil, err
		}
		itemsCopy[i] = it
		line := it.UnitPrice.Mul(decimal.NewFromInt(it.Quantity))
		total = total.Add(line)
	}
	if err := validateShipping(shipping); err != nil {
		return nil, err
	}
	if err := validateBilling(billing); err != nil {
		return nil, err
	}
	if err := validatePayment(payment); err != nil {
		return nil, err
	}
	total = total.Add(shipping.Cost)
	now := time.Now().UTC()
	return &Order{
		ID:          uuid.New(),
		CustomerID:  customerID,
		Status:      OrderStatusCreated,
		TotalAmount: total,
		Currency:    currency,
		Shipping:    shipping,
		Billing:     billing,
		Payment:     payment,
		Items:       itemsCopy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}
func validateOrderItem(it OrderItem) error {
	if it.ProductID == uuid.Nil {
		return ErrInvalidProductID
	}
	if strings.TrimSpace(it.Name) == "" {
		return ErrInvalidItemName
	}
	if it.Quantity <= 0 {
		return ErrInvalidQuantity
	}
	if it.UnitPrice.IsNegative() || it.TotalPrice.IsNegative() {
		return ErrInvalidItemPrice
	}
	expected := it.UnitPrice.Mul(decimal.NewFromInt(it.Quantity))
	if !it.TotalPrice.Equal(expected) {
		return ErrItemTotalMismatch
	}
	return nil
}
func validateShipping(s ShippingInfo) error {
	switch {
	case strings.TrimSpace(s.Address) == "",
		strings.TrimSpace(s.City) == "",
		strings.TrimSpace(s.State) == "",
		strings.TrimSpace(s.ZipCode) == "",
		strings.TrimSpace(s.Method) == "":
		return ErrInvalidShipping
	}
	if s.Cost.IsNegative() {
		return ErrInvalidShippingCost
	}
	return nil
}
func validateBilling(b BillingInfo) error {
	switch {
	case strings.TrimSpace(b.Name) == "",
		strings.TrimSpace(b.Document) == "",
		strings.TrimSpace(b.Address) == "",
		strings.TrimSpace(b.City) == "",
		strings.TrimSpace(b.State) == "",
		strings.TrimSpace(b.ZipCode) == "":
		return ErrInvalidBilling
	}
	return nil
}
func validatePayment(p PaymentInfo) error {
	if strings.TrimSpace(p.Method) == "" || strings.TrimSpace(p.Status) == "" {
		return ErrInvalidPayment
	}
	return nil
}

type (
	Order struct {
		ID          uuid.UUID
		CustomerID  uuid.UUID
		Status      OrderStatus
		TotalAmount decimal.Decimal
		Currency    string // Poderiamos usar ISO 4217 aqui com o pacote golang.org/x/text/currency, mas para simplicidade vamos usar string mesmo
		Shipping    ShippingInfo
		Billing     BillingInfo
		Payment     PaymentInfo

		Items     []OrderItem
		CreatedAt time.Time
		UpdatedAt time.Time
	}
	OrderItem struct {
		ProductID  uuid.UUID
		Name       string
		Quantity   int64
		UnitPrice  decimal.Decimal
		TotalPrice decimal.Decimal
	}
	ShippingInfo struct {
		Address string
		City    string
		State   string
		ZipCode string
		Method  string
		Cost    decimal.Decimal
	}
	BillingInfo struct {
		Name     string
		Document string
		Address  string
		City     string
		State    string
		ZipCode  string
	}
	PaymentInfo struct {
		TransactionID uuid.UUID
		Method        string // credit_card, pix, boleto
		Status        string // pending, paid, failed
	}
)
