package application

import (
	"order-manager/internal/domain"
	"order-manager/internal/ports"
)

func mapDomainOrderToOrderRes(order domain.Order) ports.OrderRes {
	items := make([]ports.OrderItemRes, len(order.Items))
	for i, item := range order.Items {
		items[i] = ports.OrderItemRes{
			ProductID:  item.ProductID,
			Name:       item.Name,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice.InexactFloat64(),
			TotalPrice: item.TotalPrice.InexactFloat64(),
		}
	}
	return ports.OrderRes{
		ID:          order.ID,
		CustomerID:  order.CustomerID,
		Status:      order.Status,
		TotalAmount: order.TotalAmount.InexactFloat64(),
		Currency:    order.Currency,
		Shipping: ports.ShippingInfoRes{
			Address: order.Shipping.Address,
			City:    order.Shipping.City,
			State:   order.Shipping.State,
			ZipCode: order.Shipping.ZipCode,
			Method:  order.Shipping.Method,
			Cost:    order.Shipping.Cost.InexactFloat64(),
		},
		Billing: ports.BillingInfoRes{
			Name:     order.Billing.Name,
			Document: order.Billing.Document,
			Address:  order.Billing.Address,
			City:     order.Billing.City,
			State:    order.Billing.State,
			ZipCode:  order.Billing.ZipCode,
		},
		Payment: ports.PaymentInfoRes{
			TransactionID: order.Payment.TransactionID,
			Method:        order.Payment.Method,
			Status:        order.Payment.Status,
		},
		Items:     items,
		CreatedAt: order.CreatedAt,
		UpdatedAt: order.UpdatedAt,
	}
}
