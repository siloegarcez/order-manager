package mongodb

import (
	"go.mongodb.org/mongo-driver/v2/bson"

	"order-manager/internal/domain"
)

func toDocument(order domain.Order) (orderDocument, error) {
	items, err := toItemDocuments(order.Items)
	if err != nil {
		return orderDocument{}, err
	}

	return orderDocument{
		ID:          bson.NewObjectID(),
		OrderID:     order.ID.String(),
		CustomerID:  order.CustomerID.String(),
		Status:      string(order.Status),
		TotalAmount: order.TotalAmount.String(),
		Currency:    order.Currency,
		Shipping:    toShippingDocument(order.Shipping),
		Billing:     toBillingDocument(order.Billing),
		Payment:     toPaymentDocument(order.Payment),
		Items:       items,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}, nil
}

func toItemDocuments(items []domain.OrderItem) ([]itemDocument, error) {
	docs := make([]itemDocument, len(items))
	for i, item := range items {
		docs[i] = itemDocument{
			ProductID:  item.ProductID.String(),
			Name:       item.Name,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice.String(),
			TotalPrice: item.TotalPrice.String(),
		}
	}
	return docs, nil
}

func toShippingDocument(s domain.ShippingInfo) shippingDocument {
	return shippingDocument{
		Address: s.Address,
		City:    s.City,
		State:   s.State,
		ZipCode: s.ZipCode,
		Method:  s.Method,
		Cost:    s.Cost.String(),
	}
}

func toBillingDocument(b domain.BillingInfo) billingDocument {
	return billingDocument{
		Name:     b.Name,
		Document: b.Document,
		Address:  b.Address,
		City:     b.City,
		State:    b.State,
		ZipCode:  b.ZipCode,
	}
}

func toPaymentDocument(p domain.PaymentInfo) paymentDocument {
	return paymentDocument{
		TransactionID: p.TransactionID.String(),
		Method:        p.Method,
		Status:        p.Status,
	}
}
