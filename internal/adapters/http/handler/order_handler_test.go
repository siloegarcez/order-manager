package handler

import (
	"context"
	"errors"
	"order-manager/internal/domain"
	"order-manager/internal/ports"
	"testing"
	"time"

	"github.com/google/uuid"
)

var errServiceFailure = errors.New("service failure")

type mockOrderService struct {
	createOrderFn           func(ctx context.Context, order ports.CreateOrder) (ports.OrderRes, error)
	updateOrderStatusByIDFn func(ctx context.Context, orderID uuid.UUID, update ports.UpdateOrderStatus) (ports.OrderRes, error)
	getOrderByIDFn          func(ctx context.Context, orderID uuid.UUID) (ports.OrderRes, error)
	getHealthFn             func(ctx context.Context) error
}

func (m *mockOrderService) CreateOrder(
	ctx context.Context,
	order ports.CreateOrder,
) (ports.OrderRes, error) {
	return m.createOrderFn(ctx, order)
}

func (m *mockOrderService) UpdateOrderStatusByID(
	ctx context.Context,
	orderID uuid.UUID,
	update ports.UpdateOrderStatus,
) (ports.OrderRes, error) {
	return m.updateOrderStatusByIDFn(ctx, orderID, update)
}

func (m *mockOrderService) GetOrderByID(
	ctx context.Context,
	orderID uuid.UUID,
) (ports.OrderRes, error) {
	return m.getOrderByIDFn(ctx, orderID)
}

func (m *mockOrderService) GetHealth(ctx context.Context) error {
	return m.getHealthFn(ctx)
}

func newMockOrderService() *mockOrderService {
	return &mockOrderService{
		createOrderFn: func(ctx context.Context, order ports.CreateOrder) (ports.OrderRes, error) {
			return ports.OrderRes{}, errServiceFailure
		},
		updateOrderStatusByIDFn: func(ctx context.Context, orderID uuid.UUID, update ports.UpdateOrderStatus) (ports.OrderRes, error) {
			return ports.OrderRes{}, errServiceFailure
		},
		getOrderByIDFn: func(ctx context.Context, orderID uuid.UUID) (ports.OrderRes, error) {
			return ports.OrderRes{}, errServiceFailure
		},
		getHealthFn: func(ctx context.Context) error {
			return errServiceFailure
		},
	}
}

func sampleOrderRes() ports.OrderRes {
	now := time.Now()
	return ports.OrderRes{
		ID:         uuid.New(),
		CustomerID: uuid.New(),
		Status:     domain.OrderStatusCreated,
		Currency:   "USD",
		Shipping: ports.ShippingInfoRes{
			Address: "A",
			City:    "B",
			State:   "C",
			ZipCode: "D",
			Method:  "standard",
			Cost:    5,
		},
		Billing: ports.BillingInfoRes{
			Name:     "N",
			Document: "123",
			Address:  "A",
			City:     "B",
			State:    "C",
			ZipCode:  "D",
		},
		Payment: ports.PaymentInfoRes{
			TransactionID: uuid.New(),
			Method:        "pix",
			Status:        "pending",
		},
		Items: []ports.OrderItemRes{{
			ProductID:  uuid.New(),
			Name:       "item",
			Quantity:   1,
			UnitPrice:  10,
			TotalPrice: 10,
		}},
		TotalAmount: 10,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func sampleCreateOrder() ports.CreateOrder {
	return ports.CreateOrder{
		CustomerID:  uuid.New(),
		Status:      domain.OrderStatusCreated,
		TotalAmount: 10,
		Currency:    "USD",
		Shipping: ports.CreateShippingInfo{
			Address: "A",
			City:    "B",
			State:   "C",
			ZipCode: "D",
			Method:  "standard",
			Cost:    1,
		},
		Billing: ports.CreateBillingInfo{
			Name:     "N",
			Document: "123",
			Address:  "A",
			City:     "B",
			State:    "C",
			ZipCode:  "D",
		},
		Payment: ports.CreatePaymentInfo{
			TransactionID: uuid.New(),
			Method:        "pix",
			Status:        "pending",
		},
		Items: []ports.CreateOrderItem{{
			ProductID:  uuid.New(),
			Name:       "i",
			Quantity:   1,
			UnitPrice:  9,
			TotalPrice: 9,
		}},
	}
}

func TestNewOrderHandler(t *testing.T) {
	h := newOrderHandler(newMockOrderService())
	if h == nil {
		t.Fatal("expected handler instance, got nil")
	}
}

func TestOrderHandler_HandleCreateOrder(t *testing.T) {
	expected := sampleOrderRes()
	mockSvc := newMockOrderService()
	mockSvc.createOrderFn = func(ctx context.Context, order ports.CreateOrder) (ports.OrderRes, error) {
		return expected, nil
	}
	h := newOrderHandler(mockSvc)

	res, err := h.HandleCreateOrder(
		context.Background(),
		&createOrderReq{Body: sampleCreateOrder()},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || res.Body.ID != expected.ID {
		t.Fatalf("unexpected response body")
	}
}

func TestOrderHandler_HandleCreateOrderError(t *testing.T) {
	h := newOrderHandler(newMockOrderService())

	res, err := h.HandleCreateOrder(
		context.Background(),
		&createOrderReq{Body: sampleCreateOrder()},
	)
	if err == nil {
		t.Fatal("expected error")
	}
	if res != nil {
		t.Fatal("expected nil response on error")
	}
}

func TestOrderHandler_HandleGetOrderByID(t *testing.T) {
	expected := sampleOrderRes()
	mockSvc := newMockOrderService()
	mockSvc.getOrderByIDFn = func(ctx context.Context, orderID uuid.UUID) (ports.OrderRes, error) {
		return expected, nil
	}
	h := newOrderHandler(mockSvc)

	res, err := h.HandleGetOrderByID(context.Background(), &getOrderByIDReq{ID: uuid.New()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || res.Body.ID != expected.ID {
		t.Fatalf("unexpected response body")
	}
}

func TestOrderHandler_HandleGetOrderByIDError(t *testing.T) {
	h := newOrderHandler(newMockOrderService())

	res, err := h.HandleGetOrderByID(context.Background(), &getOrderByIDReq{ID: uuid.New()})
	if err == nil {
		t.Fatal("expected error")
	}
	if res != nil {
		t.Fatal("expected nil response on error")
	}
}

func TestOrderHandler_HandleHealthCheck(t *testing.T) {
	mockSvc := newMockOrderService()
	mockSvc.getHealthFn = func(ctx context.Context) error {
		return nil
	}
	h := newOrderHandler(mockSvc)

	res, err := h.HandleHealthCheck(context.Background(), &healthCheckReq{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || res.Body.Detail != "OK" {
		t.Fatalf("expected health OK")
	}
}

func TestOrderHandler_HandleHealthCheckUnavailable(t *testing.T) {
	h := newOrderHandler(newMockOrderService())

	res, err := h.HandleHealthCheck(context.Background(), &healthCheckReq{})
	if err == nil {
		t.Fatal("expected service unavailable error")
	}
	if res != nil {
		t.Fatal("expected nil response on error")
	}
}

func TestOrderHandler_HandleUpdateOrderStatus(t *testing.T) {
	expected := sampleOrderRes()
	mockSvc := newMockOrderService()
	mockSvc.updateOrderStatusByIDFn = func(ctx context.Context, orderID uuid.UUID, update ports.UpdateOrderStatus) (ports.OrderRes, error) {
		return expected, nil
	}
	h := newOrderHandler(mockSvc)

	res, err := h.HandleUpdateOrderStatus(
		context.Background(),
		&updateOrderStatusReq{
			ID:   uuid.New(),
			Body: ports.UpdateOrderStatus{Status: domain.OrderStatusProcessing},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || res.Body.ID != expected.ID {
		t.Fatalf("unexpected response body")
	}
}

func TestOrderHandler_HandleUpdateOrderStatusError(t *testing.T) {
	h := newOrderHandler(newMockOrderService())

	res, err := h.HandleUpdateOrderStatus(
		context.Background(),
		&updateOrderStatusReq{
			ID:   uuid.New(),
			Body: ports.UpdateOrderStatus{Status: domain.OrderStatusProcessing},
		},
	)
	if err == nil {
		t.Fatal("expected error")
	}
	if res != nil {
		t.Fatal("expected nil response on error")
	}
}
