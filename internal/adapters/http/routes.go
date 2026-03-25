package http

import (
	"net/http"
	"order-manager/internal/adapters/http/handler"

	"github.com/danielgtaylor/huma/v2"
)

func registerOrderRoutes(s *server, h *handler.Handlers) {
	tag := []string{"Orders"}
	huma.Register(
		s.huma,
		huma.Operation{ // nolint:exhaustruct
			Method:      http.MethodPost,
			Path:        "/orders",
			Summary:     "Create a new order.",
			Description: "Create a new order with the provided details.",
			Tags:        tag,
		},
		h.OrderHandler.HandleCreateOrder,
	)
	huma.Register(
		s.huma,
		huma.Operation{ // nolint:exhaustruct
			Method:  http.MethodGet,
			Path:    "/orders/{id}",
			Summary: "Get order details by ID.",
			Description: `Retrieve the details of an order using its ID.

**Status Codes:**

404 - Order not found.
`,
			Tags:   tag,
			Errors: []int{http.StatusNotFound},
		},
		h.OrderHandler.HandleCreateOrder,
	)
	huma.Register(
		s.huma,
		huma.Operation{ // nolint:exhaustruct
			Method:  http.MethodPatch,
			Path:    "/orders/{id}/status",
			Summary: "Update order status by ID.",
			Description: `Update the status of an existing order using its ID.

**Status Codes:**

404 - Order not found.

400 - Invalid status transition.
`,
			Tags:   tag,
			Errors: []int{http.StatusNotFound, http.StatusBadRequest},
		},
		h.OrderHandler.HandleUpdateOrderStatus,
	)
	huma.Register(
		s.huma,
		huma.Operation{ // nolint:exhaustruct
			Method:      http.MethodGet,
			Path:        "/health",
			Summary:     "Health check endpoint.",
			Description: "Check the health status of the application.",
			Tags:        tag,
			Errors:      []int{http.StatusServiceUnavailable},
		},
		h.OrderHandler.HandleHealthCheck,
	)
}
