package mongodb

import (
	"order-manager/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	orderDocument struct {
		ID          bson.ObjectID    `bson:"_id,omitempty"`
		OrderID     string           `bson:"order_id"`
		CustomerID  string           `bson:"customer_id"`
		Status      string           `bson:"status"`
		TotalAmount string           `bson:"total_amount"` // decimal stored as string to preserve precision
		Currency    string           `bson:"currency"`
		Shipping    shippingDocument `bson:"shipping"`
		Billing     billingDocument  `bson:"billing"`
		Payment     paymentDocument  `bson:"payment"`
		Items       []itemDocument   `bson:"items"`
		CreatedAt   time.Time        `bson:"created_at"`
		UpdatedAt   time.Time        `bson:"updated_at"`
	}

	itemDocument struct {
		ProductID  string `bson:"product_id"`
		Name       string `bson:"name"`
		Quantity   int64  `bson:"quantity"`
		UnitPrice  string `bson:"unit_price"`
		TotalPrice string `bson:"total_price"`
	}

	shippingDocument struct {
		Address string `bson:"address"`
		City    string `bson:"city"`
		State   string `bson:"state"`
		ZipCode string `bson:"zip_code"`
		Method  string `bson:"method"`
		Cost    string `bson:"cost"`
	}

	billingDocument struct {
		Name     string `bson:"name"`
		Document string `bson:"document"`
		Address  string `bson:"address"`
		City     string `bson:"city"`
		State    string `bson:"state"`
		ZipCode  string `bson:"zip_code"`
	}

	paymentDocument struct {
		TransactionID string `bson:"transaction_id"`
		Method        string `bson:"method"`
		Status        string `bson:"status"`
	}
)

func (d orderDocument) ToDomain() (domain.Order, error) {
	items := make([]domain.OrderItem, len(d.Items))
	for i, itemDoc := range d.Items {
		productID, err := uuid.Parse(itemDoc.ProductID)
		if err != nil {
			return domain.Order{}, err
		}
		unitPrice, err := decimal.NewFromString(itemDoc.UnitPrice)
		if err != nil {
			return domain.Order{}, err
		}
		totalPrice, err := decimal.NewFromString(itemDoc.TotalPrice)
		if err != nil {
			return domain.Order{}, err
		}

		items[i] = domain.OrderItem{
			ProductID:  productID,
			Name:       itemDoc.Name,
			Quantity:   itemDoc.Quantity,
			UnitPrice:  unitPrice,
			TotalPrice: totalPrice,
		}
	}

	orderID, err := uuid.Parse(d.OrderID)
	if err != nil {
		return domain.Order{}, err
	}

	customerID, err := uuid.Parse(d.CustomerID)
	if err != nil {
		return domain.Order{}, err
	}

	totalAmount, err := decimal.NewFromString(d.TotalAmount)
	if err != nil {
		return domain.Order{}, err
	}

	transactionID, err := uuid.Parse(d.Payment.TransactionID)
	if err != nil {
		return domain.Order{}, err
	}

	shippingCost, err := decimal.NewFromString(d.Shipping.Cost)
	if err != nil {
		return domain.Order{}, err
	}

	return domain.Order{
		ID:          orderID,
		CustomerID:  customerID,
		Status:      domain.OrderStatus(d.Status),
		TotalAmount: totalAmount,
		Currency:    d.Currency,
		Shipping: domain.ShippingInfo{
			Address: d.Shipping.Address,
			City:    d.Shipping.City,
			State:   d.Shipping.State,
			ZipCode: d.Shipping.ZipCode,
			Method:  d.Shipping.Method,
			Cost:    shippingCost,
		},
		Billing: domain.BillingInfo{
			Name:     d.Billing.Name,
			Document: d.Billing.Document,
			Address:  d.Billing.Address,
			City:     d.Billing.City,
			State:    d.Billing.State,
			ZipCode:  d.Billing.ZipCode,
		},
		Payment: domain.PaymentInfo{
			TransactionID: transactionID,
			Method:        d.Payment.Method,
			Status:        d.Payment.Status,
		},
		Items:     items,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}, nil
}
