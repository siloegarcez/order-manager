package domain_test

import (
	"order-manager/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrderStatus_IsValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status domain.OrderStatus
		want   bool
	}{
		{
			name:   "created",
			status: domain.OrderStatusCreated,
			want:   true,
		},
		{
			name:   "processing",
			status: domain.OrderStatusProcessing,
			want:   true,
		},
		{
			name:   "sent",
			status: domain.OrderStatusSent,
			want:   true,
		},
		{
			name:   "delivered",
			status: domain.OrderStatusDelivered,
			want:   true,
		},
		{
			name:   "empty string",
			status: domain.OrderStatus(""),
			want:   false,
		},
		{
			name:   "unknown value",
			status: domain.OrderStatus("cancelled"),
			want:   false,
		},
		{
			name:   "wrong case",
			status: domain.OrderStatus("CREATED"),
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.status.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestOrderStatus_CanTransitionTo(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		from domain.OrderStatus
		to   domain.OrderStatus
		want bool
	}{
		{
			name: "created to processing",
			from: domain.OrderStatusCreated,
			to:   domain.OrderStatusProcessing,
			want: true,
		},
		{
			name: "processing to sent",
			from: domain.OrderStatusProcessing,
			to:   domain.OrderStatusSent,
			want: true,
		},
		{
			name: "sent to delivered",
			from: domain.OrderStatusSent,
			to:   domain.OrderStatusDelivered,
			want: true,
		},
		{
			name: "created to sent skips step",
			from: domain.OrderStatusCreated,
			to:   domain.OrderStatusSent,
			want: false,
		},
		{
			name: "created to delivered skips steps",
			from: domain.OrderStatusCreated,
			to:   domain.OrderStatusDelivered,
			want: false,
		},
		{
			name: "processing backwards to created",
			from: domain.OrderStatusProcessing,
			to:   domain.OrderStatusCreated,
			want: false,
		},
		{
			name: "same status created",
			from: domain.OrderStatusCreated,
			to:   domain.OrderStatusCreated,
			want: false,
		},
		{
			name: "same status delivered",
			from: domain.OrderStatusDelivered,
			to:   domain.OrderStatusDelivered,
			want: false,
		},
		{
			name: "delivered is terminal",
			from: domain.OrderStatusDelivered,
			to:   domain.OrderStatusSent,
			want: false,
		},
		{
			name: "invalid from status",
			from: domain.OrderStatus(""),
			to:   domain.OrderStatusProcessing,
			want: false,
		},
		{
			name: "invalid to status",
			from: domain.OrderStatusCreated,
			to:   domain.OrderStatus("invalid"),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.from.CanTransitionTo(tt.to)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestOrderStatus_String(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status domain.OrderStatus
		want   string
	}{
		{
			name:   "created converts to string",
			status: domain.OrderStatusCreated,
			want:   "created",
		},
		{
			name:   "processing converts to string",
			status: domain.OrderStatusProcessing,
			want:   "processing",
		},
		{
			name:   "sent converts to string",
			status: domain.OrderStatusSent,
			want:   "sent",
		},
		{
			name:   "delivered converts to string",
			status: domain.OrderStatusDelivered,
			want:   "delivered",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.status.String()
			assert.Equal(t, tt.want, got)
		})
	}
}
