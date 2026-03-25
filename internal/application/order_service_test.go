//nolint:exhaustruct,goconst
package application

import (
	"context"
	"errors"
	"order-manager/internal/domain"
	"order-manager/internal/ports"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	errShouldNotBeCalled       = errors.New("should not be called")
	errDatabaseError           = errors.New("database error")
	errUnexpectedOrderID       = errors.New("unexpected order id")
	errUnexpectedStatus        = errors.New("unexpected status")
	errDatabaseConnectionError = errors.New("database connection error")
)

type mockOrderRepository struct {
	createOrderFn           func(ctx context.Context, order domain.Order) (domain.Order, error)
	getOrderByIDFn          func(ctx context.Context, orderID uuid.UUID) (domain.Order, error)
	updateOrderStatusByIDFn func(ctx context.Context, orderID uuid.UUID, status domain.OrderStatus) (domain.Order, error)
	pingFn                  func(ctx context.Context) error
}

func (m *mockOrderRepository) CreateOrder(
	ctx context.Context,
	order domain.Order,
) (domain.Order, error) {
	return m.createOrderFn(ctx, order)
}

func (m *mockOrderRepository) GetOrderByID(
	ctx context.Context,
	orderID uuid.UUID,
) (domain.Order, error) {
	return m.getOrderByIDFn(ctx, orderID)
}

func (m *mockOrderRepository) UpdateOrderStatusByID(
	ctx context.Context,
	orderID uuid.UUID,
	status domain.OrderStatus,
) (domain.Order, error) {
	return m.updateOrderStatusByIDFn(ctx, orderID, status)
}

func (m *mockOrderRepository) Ping(ctx context.Context) error {
	return m.pingFn(ctx)
}

type mockOrderPublisher struct {
	publishOrderEventFn             func(ctx context.Context, order domain.Order)
	publishOrderStatusUpdateEventFn func(ctx context.Context, event ports.OrderStatusUpdateEvent)
	pingFn                          func(ctx context.Context) error
}

func (m *mockOrderPublisher) PublishOrderEvent(ctx context.Context, order domain.Order) {
	m.publishOrderEventFn(ctx, order)
}

func (m *mockOrderPublisher) PublishOrderStatusUpdateEvent(
	ctx context.Context,
	event ports.OrderStatusUpdateEvent,
) {
	m.publishOrderStatusUpdateEventFn(ctx, event)
}

func (m *mockOrderPublisher) Ping(ctx context.Context) error {
	return m.pingFn(ctx)
}

func createValidOrderRequest() ports.CreateOrder {
	customerID := uuid.New()
	productID := uuid.New()
	transactionID := uuid.New()

	return ports.CreateOrder{
		CustomerID:  customerID,
		Currency:    "USD",
		Status:      domain.OrderStatusCreated,
		TotalAmount: 105.00,
		Shipping: ports.CreateShippingInfo{
			Address: "123 Main St",
			City:    "Springfield",
			State:   "IL",
			ZipCode: "62701",
			Method:  "standard",
			Cost:    5.00,
		},
		Billing: ports.CreateBillingInfo{
			Name:     "John Doe",
			Document: "12345678901",
			Address:  "123 Main St",
			City:     "Springfield",
			State:    "IL",
			ZipCode:  "62701",
		},
		Payment: ports.CreatePaymentInfo{
			TransactionID: transactionID,
			Method:        "credit_card",
			Status:        "pending",
		},
		Items: []ports.CreateOrderItem{
			{
				ProductID:  productID,
				Name:       "Test Product",
				Quantity:   2,
				UnitPrice:  50.00,
				TotalPrice: 100.00,
			},
		},
	}
}

func createValidDomainOrder() domain.Order {
	customerID := uuid.New()
	productID := uuid.New()
	transactionID := uuid.New()

	return domain.Order{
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
			TransactionID: transactionID,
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
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func Test_orderService_CreateOrder(t *testing.T) {
	validOrderReq := createValidOrderRequest()
	validOrder := createValidDomainOrder()

	tests := []struct {
		name             string
		order            ports.CreateOrder
		repoCreateFn     func(ctx context.Context, order domain.Order) (domain.Order, error)
		repoSetupFn      func(*mockOrderRepository)
		publisherSetupFn func(*mockOrderPublisher)
		expectError      bool
		validateResult   func(t *testing.T, result ports.OrderRes)
	}{
		{
			name:         "valid order creation",
			order:        validOrderReq,
			repoCreateFn: nil,
			repoSetupFn: func(m *mockOrderRepository) {
				m.createOrderFn = func(ctx context.Context, order domain.Order) (domain.Order, error) {
					return validOrder, nil
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.publishOrderEventFn = func(ctx context.Context, order domain.Order) {}
			},
			expectError: false,
			validateResult: func(t *testing.T, result ports.OrderRes) {
				if result.ID == uuid.Nil {
					t.Error("OrderRes.ID should not be nil")
				}
				if result.Currency != "USD" {
					t.Errorf("OrderRes.Currency = %v, want USD", result.Currency)
				}
				if result.Status != domain.OrderStatusCreated {
					t.Errorf(
						"OrderRes.Status = %v, want %v",
						result.Status,
						domain.OrderStatusCreated,
					)
				}
			},
		},
		{
			name: "order with invalid customer id",
			order: ports.CreateOrder{
				CustomerID:  uuid.Nil,
				Currency:    "USD",
				Status:      domain.OrderStatusCreated,
				TotalAmount: 100.00,
				Shipping:    validOrderReq.Shipping,
				Billing:     validOrderReq.Billing,
				Payment:     validOrderReq.Payment,
				Items:       validOrderReq.Items,
			},
			repoCreateFn: nil,
			repoSetupFn: func(m *mockOrderRepository) {
				m.createOrderFn = func(ctx context.Context, order domain.Order) (domain.Order, error) {
					return domain.Order{}, errShouldNotBeCalled
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			validateResult:   nil,
		},
		{
			name: "order with empty currency",
			order: ports.CreateOrder{
				CustomerID:  validOrderReq.CustomerID,
				Currency:    "",
				Status:      domain.OrderStatusCreated,
				TotalAmount: 100.00,
				Shipping:    validOrderReq.Shipping,
				Billing:     validOrderReq.Billing,
				Payment:     validOrderReq.Payment,
				Items:       validOrderReq.Items,
			},
			repoCreateFn: nil,
			repoSetupFn: func(m *mockOrderRepository) {
				m.createOrderFn = func(ctx context.Context, order domain.Order) (domain.Order, error) {
					return domain.Order{}, errShouldNotBeCalled
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			validateResult:   nil,
		},
		{
			name: "order with no items",
			order: ports.CreateOrder{
				CustomerID:  validOrderReq.CustomerID,
				Currency:    "USD",
				Status:      domain.OrderStatusCreated,
				TotalAmount: 0,
				Shipping:    validOrderReq.Shipping,
				Billing:     validOrderReq.Billing,
				Payment:     validOrderReq.Payment,
				Items:       []ports.CreateOrderItem{},
			},
			repoCreateFn: nil,
			repoSetupFn: func(m *mockOrderRepository) {
				m.createOrderFn = func(ctx context.Context, order domain.Order) (domain.Order, error) {
					return domain.Order{}, errShouldNotBeCalled
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			validateResult:   nil,
		},
		{
			name:  "repository error during creation",
			order: validOrderReq,
			repoCreateFn: func(ctx context.Context, order domain.Order) (domain.Order, error) {
				return domain.Order{}, errDatabaseError
			},
			repoSetupFn: func(m *mockOrderRepository) {
				m.createOrderFn = func(ctx context.Context, order domain.Order) (domain.Order, error) {
					return domain.Order{}, errDatabaseError
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			validateResult:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockOrderRepository{
				createOrderFn:           nil,
				getOrderByIDFn:          nil,
				updateOrderStatusByIDFn: nil,
				pingFn:                  nil,
			}
			mockPub := &mockOrderPublisher{
				publishOrderEventFn:             nil,
				publishOrderStatusUpdateEventFn: nil,
				pingFn:                          nil,
			}

			tt.repoSetupFn(mockRepo)
			tt.publisherSetupFn(mockPub)

			service := NewOrderService(mockRepo, mockPub)
			got, gotErr := service.CreateOrder(context.Background(), tt.order)

			if tt.expectError && gotErr == nil {
				t.Errorf("CreateOrder() expected error but got none")
				return
			}

			if !tt.expectError && gotErr != nil {
				t.Errorf("CreateOrder() unexpected error: %v", gotErr)
				return
			}

			if !tt.expectError && tt.validateResult != nil {
				tt.validateResult(t, got)
			}
		})
	}
}

func TestOrderService_GetHealth(t *testing.T) {
	tests := []struct {
		name             string
		repoSetupFn      func(*mockOrderRepository)
		publisherSetupFn func(*mockOrderPublisher)
		expectError      bool
	}{
		{
			name: "healthy status when both repos are accessible",
			repoSetupFn: func(m *mockOrderRepository) {
				m.pingFn = func(ctx context.Context) error {
					return nil
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.pingFn = func(ctx context.Context) error {
					return nil
				}
			},
			expectError: false,
		},
		{
			name: "unhealthy when repository ping fails",
			repoSetupFn: func(m *mockOrderRepository) {
				m.pingFn = func(ctx context.Context) error {
					return errDatabaseConnectionError
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.pingFn = func(ctx context.Context) error {
					return nil
				}
			},
			expectError: true,
		},
		{
			name: "unhealthy when publisher ping fails",
			repoSetupFn: func(m *mockOrderRepository) {
				m.pingFn = func(ctx context.Context) error {
					return nil
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.pingFn = func(ctx context.Context) error {
					return errDatabaseError
				}
			},
			expectError: true,
		},
		{
			name: "unhealthy when both repos fail",
			repoSetupFn: func(m *mockOrderRepository) {
				m.pingFn = func(ctx context.Context) error {
					return errDatabaseConnectionError
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.pingFn = func(ctx context.Context) error {
					return errDatabaseError
				}
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockOrderRepository{}
			mockPub := &mockOrderPublisher{}

			tt.repoSetupFn(mockRepo)
			tt.publisherSetupFn(mockPub)

			service := NewOrderService(mockRepo, mockPub)
			err := service.GetHealth(context.Background())

			if tt.expectError {
				if err == nil {
					t.Error("GetHealth() expected error, but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("GetHealth() unexpected error = %v", err)
				}
			}
		})
	}
}
func Test_orderService_GetOrderByID(t *testing.T) {
	validOrder := createValidDomainOrder()
	orderID := validOrder.ID

	tests := []struct {
		name             string
		orderID          uuid.UUID
		repoSetupFn      func(*mockOrderRepository)
		publisherSetupFn func(*mockOrderPublisher)
		expectError      bool
		expectedErrMsg   error
		validateResult   func(t *testing.T, result ports.OrderRes)
	}{
		{
			name:    "valid order retrieval",
			orderID: orderID,
			repoSetupFn: func(m *mockOrderRepository) {
				m.getOrderByIDFn = func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
					if id != orderID {
						return domain.Order{}, errUnexpectedOrderID
					}
					return validOrder, nil
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      false,
			expectedErrMsg:   nil,
			validateResult: func(t *testing.T, result ports.OrderRes) {
				if result.ID != orderID {
					t.Errorf("OrderRes.ID = %v, want %v", result.ID, orderID)
				}
				if result.Currency != "USD" {
					t.Errorf("OrderRes.Currency = %v, want USD", result.Currency)
				}
			},
		},
		{
			name:    "order not found",
			orderID: uuid.New(),
			repoSetupFn: func(m *mockOrderRepository) {
				m.getOrderByIDFn = func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
					return domain.Order{}, mongo.ErrNoDocuments
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   ErrOrderNotFound,
			validateResult:   nil,
		},
		{
			name:    "repository error",
			orderID: uuid.New(),
			repoSetupFn: func(m *mockOrderRepository) {
				m.getOrderByIDFn = func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
					return domain.Order{}, errDatabaseConnectionError
				}
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   nil,
			validateResult:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockOrderRepository{
				createOrderFn:           nil,
				getOrderByIDFn:          nil,
				updateOrderStatusByIDFn: nil,
				pingFn:                  nil,
			}
			mockPub := &mockOrderPublisher{
				publishOrderEventFn:             nil,
				publishOrderStatusUpdateEventFn: nil,
				pingFn:                          nil,
			}

			tt.repoSetupFn(mockRepo)
			tt.publisherSetupFn(mockPub)

			service := NewOrderService(mockRepo, mockPub)
			got, gotErr := service.GetOrderByID(context.Background(), tt.orderID)

			if tt.expectError && gotErr == nil {
				t.Errorf("GetOrderByID() expected error but got none")
				return
			}

			if !tt.expectError && gotErr != nil {
				t.Errorf("GetOrderByID() unexpected error: %v", gotErr)
				return
			}

			if tt.expectError && tt.expectedErrMsg != nil {
				if !errors.Is(gotErr, tt.expectedErrMsg) {
					t.Errorf("GetOrderByID() error = %v, want %v", gotErr, tt.expectedErrMsg)
				}
			}

			if !tt.expectError && tt.validateResult != nil {
				tt.validateResult(t, got)
			}
		})
	}
}

func Test_orderService_UpdateOrderStatusByID(t *testing.T) {
	validOrder := createValidDomainOrder()
	orderID := validOrder.ID

	updatedOrder := validOrder
	updatedOrder.Status = domain.OrderStatusProcessing

	tests := []struct {
		name             string
		orderID          uuid.UUID
		update           ports.UpdateOrderStatus
		repoGetFn        func(ctx context.Context, id uuid.UUID) (domain.Order, error)
		repoUpdateFn     func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error)
		publisherSetupFn func(*mockOrderPublisher)
		expectError      bool
		expectedErrMsg   error
		validateResult   func(t *testing.T, result ports.OrderRes)
	}{
		{
			name:    "valid status transition created to processing",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusProcessing,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				if id != orderID {
					return domain.Order{}, errUnexpectedOrderID
				}
				return validOrder, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				if status != domain.OrderStatusProcessing {
					return domain.Order{}, errUnexpectedStatus
				}
				return updatedOrder, nil
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.publishOrderStatusUpdateEventFn = func(ctx context.Context, event ports.OrderStatusUpdateEvent) {
					if event.PreviousStatus != domain.OrderStatusCreated {
						t.Fatal("expected previous status to be created")
					}
					if event.NewStatus != domain.OrderStatusProcessing {
						t.Fatal("expected new status to be processing")
					}
				}
			},
			expectError:    false,
			expectedErrMsg: nil,
			validateResult: func(t *testing.T, result ports.OrderRes) {
				if result.Status != domain.OrderStatusProcessing {
					t.Errorf(
						"OrderRes.Status = %v, want %v",
						result.Status,
						domain.OrderStatusProcessing,
					)
				}
			},
		},
		{
			name:    "order not found during get",
			orderID: uuid.New(),
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusProcessing,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				return domain.Order{}, mongo.ErrNoDocuments
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				return domain.Order{}, errShouldNotBeCalled
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   ErrOrderNotFound,
			validateResult:   nil,
		},
		{
			name:    "invalid status transition processing to created",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusCreated,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				// Return order with processing status
				order := validOrder
				order.Status = domain.OrderStatusProcessing
				return order, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				return domain.Order{}, errShouldNotBeCalled
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   ErrInvalidOrderStatusTransition,
			validateResult:   nil,
		},
		{
			name:    "order not found during update",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusProcessing,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				return validOrder, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				return domain.Order{}, mongo.ErrNoDocuments
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   ErrOrderNotFound,
			validateResult:   nil,
		},
		{
			name:    "repository error during update",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusProcessing,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				return validOrder, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				return domain.Order{}, errDatabaseError
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   nil,
			validateResult:   nil,
		},
		{ // nolint:dupl
			name:    "valid transition processing to sent",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusSent,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				order := validOrder
				order.Status = domain.OrderStatusProcessing
				return order, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				order := validOrder
				order.Status = domain.OrderStatusSent
				return order, nil
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.publishOrderStatusUpdateEventFn = func(ctx context.Context, event ports.OrderStatusUpdateEvent) {}
			},
			expectError:    false,
			expectedErrMsg: nil,
			validateResult: func(t *testing.T, result ports.OrderRes) {
				if result.Status != domain.OrderStatusSent {
					t.Errorf("OrderRes.Status = %v, want %v", result.Status, domain.OrderStatusSent)
				}
			},
		},
		{ // nolint:dupl
			name:    "valid transition sent to delivered",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusDelivered,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				order := validOrder
				order.Status = domain.OrderStatusSent
				return order, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				order := validOrder
				order.Status = domain.OrderStatusDelivered
				return order, nil
			},
			publisherSetupFn: func(m *mockOrderPublisher) {
				m.publishOrderStatusUpdateEventFn = func(ctx context.Context, event ports.OrderStatusUpdateEvent) {}
			},
			expectError:    false,
			expectedErrMsg: nil,
			validateResult: func(t *testing.T, result ports.OrderRes) {
				if result.Status != domain.OrderStatusDelivered {
					t.Errorf(
						"OrderRes.Status = %v, want %v",
						result.Status,
						domain.OrderStatusDelivered,
					)
				}
			},
		},
		{
			name:    "invalid transition delivered to any status",
			orderID: orderID,
			update: ports.UpdateOrderStatus{
				Status: domain.OrderStatusCreated,
			},
			repoGetFn: func(ctx context.Context, id uuid.UUID) (domain.Order, error) {
				order := validOrder
				order.Status = domain.OrderStatusDelivered
				return order, nil
			},
			repoUpdateFn: func(ctx context.Context, id uuid.UUID, status domain.OrderStatus) (domain.Order, error) {
				return domain.Order{}, errShouldNotBeCalled
			},
			publisherSetupFn: func(m *mockOrderPublisher) {},
			expectError:      true,
			expectedErrMsg:   ErrInvalidOrderStatusTransition,
			validateResult:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockOrderRepository{
				createOrderFn:           nil,
				getOrderByIDFn:          tt.repoGetFn,
				updateOrderStatusByIDFn: tt.repoUpdateFn,
				pingFn:                  nil,
			}
			mockPub := &mockOrderPublisher{
				publishOrderEventFn:             nil,
				publishOrderStatusUpdateEventFn: nil,
				pingFn:                          nil,
			}

			tt.publisherSetupFn(mockPub)

			service := NewOrderService(mockRepo, mockPub)
			got, gotErr := service.UpdateOrderStatusByID(
				context.Background(),
				tt.orderID,
				tt.update,
			)

			if tt.expectError && gotErr == nil {
				t.Errorf("UpdateOrderStatusByID() expected error but got none")
				return
			}

			if !tt.expectError && gotErr != nil {
				t.Errorf("UpdateOrderStatusByID() unexpected error: %v", gotErr)
				return
			}

			if tt.expectError && tt.expectedErrMsg != nil {
				if !errors.Is(gotErr, tt.expectedErrMsg) {
					t.Errorf(
						"UpdateOrderStatusByID() error = %v, want %v",
						gotErr,
						tt.expectedErrMsg,
					)
				}
			}

			if !tt.expectError && tt.validateResult != nil {
				tt.validateResult(t, got)
			}
		})
	}
}
