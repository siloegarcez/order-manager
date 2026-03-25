package ports

import (
	"context"
	"order-manager/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type (
	OrderService interface {
		CreateOrder(ctx context.Context, order CreateOrder) (OrderRes, error)
		UpdateOrderStatusByID(
			ctx context.Context,
			orderID uuid.UUID,
			update UpdateOrderStatus,
		) (OrderRes, error)
		GetOrderByID(ctx context.Context, orderID uuid.UUID) (OrderRes, error)
		GetHealth(ctx context.Context) error
	}
)

type (
	UpdateOrderStatus struct {
		Status domain.OrderStatus `enum:"created,processing,sent,delivered" json:"status" maxLength:"10"`
	}
)

type (
	CreateOrder struct {
		CustomerID  uuid.UUID          `format:"uuid"                            json:"customer_id"`
		Status      domain.OrderStatus `enum:"created,processing,sent,delivered" json:"status"      maxLength:"10"`
		TotalAmount float64            `json:"total_amount"`
		Currency    string             `json:"currency"                          maxLength:"3"`
		Shipping    CreateShippingInfo `json:"shipping"`
		Billing     CreateBillingInfo  `json:"billing"`
		Payment     CreatePaymentInfo  `json:"payment"`
		Items       []CreateOrderItem  `json:"items"                             minItems:"1"`
	}
	CreateOrderItem struct {
		ProductID  uuid.UUID `format:"uuid"        json:"product_id"`
		Name       string    `json:"name"          maxLength:"255"`
		Quantity   int64     `exclusiveMinimum:"0" json:"quantity"`
		UnitPrice  float64   `exclusiveMinimum:"0" json:"unit_price"`
		TotalPrice float64   `exclusiveMinimum:"0" json:"total_price"`
	}
	CreateShippingInfo struct {
		Address string  `json:"address"          maxLength:"255"`
		City    string  `json:"city"             maxLength:"100"`
		State   string  `json:"state"            maxLength:"100"`
		ZipCode string  `json:"zip_code"         maxLength:"20"`
		Method  string  `enum:"standard,express" json:"method"   maxLength:"20"`
		Cost    float64 `exclusiveMinimum:"0"    json:"cost"`
	}
	CreateBillingInfo struct {
		Name     string `json:"name"     maxLength:"255"`
		Document string `json:"document" maxLength:"20"`
		Address  string `json:"address"  maxLength:"255"`
		City     string `json:"city"     maxLength:"100"`
		State    string `json:"state"    maxLength:"100"`
		ZipCode  string `json:"zip_code" maxLength:"20"`
	}
	CreatePaymentInfo struct {
		TransactionID uuid.UUID `format:"uuid"                   json:"transaction_id"`
		Method        string    `enum:"credit_card,pix,boleto"   json:"method"         maxLength:"20"`
		Status        string    `enum:"pending,completed,failed" json:"status"         maxLength:"20"`
	}
)

type (
	OrderRes struct {
		ID          uuid.UUID          `format:"uuid"                            json:"id"`
		CustomerID  uuid.UUID          `format:"uuid"                            json:"customer_id"`
		TotalAmount float64            `exclusiveMinimum:"0"                     json:"total_amount"`
		Currency    string             `json:"currency"                          maxLength:"3"`
		Shipping    ShippingInfoRes    `json:"shipping"`
		Billing     BillingInfoRes     `json:"billing"`
		Payment     PaymentInfoRes     `json:"payment"`
		Items       []OrderItemRes     `json:"items"`
		Status      domain.OrderStatus `enum:"created,processing,sent,delivered" json:"status"       maxLength:"10"`
		CreatedAt   time.Time          `format:"date-time"                       json:"created_at"`
		UpdatedAt   time.Time          `format:"date-time"                       json:"updated_at"`
	}
	OrderItemRes struct {
		ProductID  uuid.UUID `format:"uuid"        json:"product_id"`
		Name       string    `json:"name"          maxLength:"255"`
		Quantity   int64     `exclusiveMinimum:"0" json:"quantity"`
		UnitPrice  float64   `exclusiveMinimum:"0" json:"unit_price"`
		TotalPrice float64   `exclusiveMinimum:"0" json:"total_price"`
	}
	ShippingInfoRes struct {
		Address string  `json:"address"          maxLength:"255"`
		City    string  `json:"city"             maxLength:"100"`
		State   string  `json:"state"            maxLength:"100"`
		ZipCode string  `json:"zip_code"         maxLength:"20"`
		Method  string  `enum:"standard,express" json:"method"   maxLength:"20"`
		Cost    float64 `exclusiveMinimum:"0"    json:"cost"`
	}
	BillingInfoRes struct {
		Name     string `json:"name"     maxLength:"255"`
		Document string `json:"document" maxLength:"20"`
		Address  string `json:"address"  maxLength:"255"`
		City     string `json:"city"     maxLength:"100"`
		State    string `json:"state"    maxLength:"100"`
		ZipCode  string `json:"zip_code" maxLength:"20"`
	}
	PaymentInfoRes struct {
		TransactionID uuid.UUID `format:"uuid"                   json:"transaction_id"`
		Method        string    `enum:"credit_card,pix,boleto"   json:"method"         maxLength:"20"`
		Status        string    `enum:"pending,completed,failed" json:"status"         maxLength:"20"`
	}
)

func (o CreateOrder) ToDomain() (domain.Order, error) {
	items := make([]domain.OrderItem, len(o.Items))
	for i, item := range o.Items {
		items[i] = domain.OrderItem{
			ProductID:  item.ProductID,
			Name:       item.Name,
			Quantity:   item.Quantity,
			UnitPrice:  decimal.NewFromFloat(item.UnitPrice),
			TotalPrice: decimal.NewFromFloat(item.TotalPrice),
		}
	}
	order, err := domain.NewOrder(
		o.CustomerID,
		o.Currency,
		items,
		domain.ShippingInfo{
			Address: o.Shipping.Address,
			City:    o.Shipping.City,
			State:   o.Shipping.State,
			ZipCode: o.Shipping.ZipCode,
			Method:  o.Shipping.Method,
			Cost:    decimal.NewFromFloat(o.Shipping.Cost),
		},
		domain.BillingInfo{
			Name:     o.Billing.Name,
			Document: o.Billing.Document,
			Address:  o.Billing.Address,
			City:     o.Billing.City,
			State:    o.Billing.State,
			ZipCode:  o.Billing.ZipCode,
		},
		domain.PaymentInfo{
			TransactionID: o.Payment.TransactionID,
			Method:        o.Payment.Method,
			Status:        o.Payment.Status,
		},
	)

	if err != nil {
		return domain.Order{}, err
	}

	return *order, nil
}
