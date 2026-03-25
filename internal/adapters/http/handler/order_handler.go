package handler

import (
	"context"
	"order-manager/internal/ports"

	"github.com/danielgtaylor/huma/v2"
)

type OrderHandler interface {
	HandleCreateOrder(ctx context.Context, req *createOrderReq) (*createOrderRes, error)
	HandleGetOrderByID(ctx context.Context, req *getOrderByIDReq) (*getOrderByIDRes, error)
	HandleUpdateOrderStatus(
		ctx context.Context,
		req *updateOrderStatusReq,
	) (*updateOrderStatusRes, error)
	HandleHealthCheck(ctx context.Context, req *healthCheckReq) (*healthCheckRes, error)
}

func newOrderHandler(orderService ports.OrderService) OrderHandler {
	return &orderHandler{
		orderService: orderService,
	}
}

type orderHandler struct {
	orderService ports.OrderService
}

// HandleCreateOrder implements [OrderHandler].
func (o *orderHandler) HandleCreateOrder(
	ctx context.Context,
	req *createOrderReq,
) (*createOrderRes, error) {
	order, err := o.orderService.CreateOrder(ctx, req.Body)

	if err != nil {
		return nil, err
	}

	return &createOrderRes{Body: order}, nil
}

// HandleGetOrderByID implements [OrderHandler].
func (o *orderHandler) HandleGetOrderByID(
	ctx context.Context,
	req *getOrderByIDReq,
) (*getOrderByIDRes, error) {
	order, err := o.orderService.GetOrderByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return &getOrderByIDRes{Body: order}, nil
}

// HandleHealthCheck implements [OrderHandler].
func (o *orderHandler) HandleHealthCheck(
	ctx context.Context,
	req *healthCheckReq,
) (*healthCheckRes, error) {
	res := &healthCheckRes{} // nolint:exhaustruct

	err := o.orderService.GetHealth(ctx)

	if err != nil {
		return nil, huma.Error503ServiceUnavailable("Service is unavailable")
	}

	res.Body.Detail = "OK"

	return res, err
}

// HandleUpdateOrderStatus implements [OrderHandler].
func (o *orderHandler) HandleUpdateOrderStatus(
	ctx context.Context,
	req *updateOrderStatusReq,
) (*updateOrderStatusRes, error) {
	order, err := o.orderService.UpdateOrderStatusByID(ctx, req.ID, req.Body)

	if err != nil {
		return nil, err
	}

	return &updateOrderStatusRes{Body: order}, nil
}
