package handler

import (
	"order-manager/internal/ports"

	"github.com/google/uuid"
)

type (
	createOrderReq struct {
		Body ports.CreateOrder
	}
	createOrderRes struct {
		Body ports.OrderRes
	}
)

type (
	getOrderByIDReq struct {
		ID uuid.UUID `format:"uuid" path:"id"`
	}
	getOrderByIDRes struct {
		Body ports.OrderRes
	}
)

type (
	updateOrderStatusReq struct {
		ID   uuid.UUID `format:"uuid" path:"id"`
		Body ports.UpdateOrderStatus
	}
	updateOrderStatusRes struct {
		Body ports.OrderRes
	}
)

type (
	healthCheckReq struct{}
	healthCheckRes struct {
		Body struct {
			Detail string `json:"detail"`
		}
	}
)
