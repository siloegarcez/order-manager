package application

import "github.com/danielgtaylor/huma/v2"

var (
	ErrOrderNotFound                = huma.Error404NotFound("order not found")
	ErrInvalidOrderStatusTransition = huma.Error400BadRequest("invalid order status transition")
)
