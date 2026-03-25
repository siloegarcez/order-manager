package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"order-manager/internal/domain"
	"order-manager/internal/ports"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog/log"
)

var (
	ErrInvalidEventType = errors.New("invalid event type")
	ErrMarshalEvent     = errors.New("failed to marshal event")
	ErrClosedConnection = errors.New("connection is closed")
)

type queueConfig struct {
	exchange   string
	routingKey string
	queue      string
}

type OrderEvent string

const (
	OrderCreated       OrderEvent = "order.created"
	OrderStatusUpdated OrderEvent = "order.status.updated"
)

func (e OrderEvent) String() string {
	return string(e)
}

var topologyMap = map[OrderEvent]queueConfig{
	OrderCreated: {
		exchange:   "orders.exchange",
		routingKey: "order.created",
		queue:      "orders.created",
	},
	OrderStatusUpdated: {
		exchange:   "orders.exchange",
		routingKey: "order.status.updated",
		queue:      "orders.status_changed",
	},
}

func NewPublisher(conn *amqp.Connection) (ports.OrderPublisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	p := &orderPublisher{conn: conn, channel: ch}

	if err := p.setupTopology(); err != nil {
		return nil, err
	}

	return p, nil
}

type orderPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// Ping implements [ports.OrderPublisher].
func (p *orderPublisher) Ping(ctx context.Context) error {
	if p.conn == nil || p.conn.IsClosed() {
		return fmt.Errorf("rabbitmq: %w", ErrClosedConnection)
	}
	ch, err := p.conn.Channel()
	if err != nil {
		return err
	}
	defer func() {
		err := ch.Close()
		if err != nil {
			log.Ctx(ctx).Error().Err(err).Msg("failed to close channel")
		}
	}()

	return nil
}

// PublishOrderEvent implements [ports.OrderPublisher].
func (p *orderPublisher) PublishOrderEvent(ctx context.Context, order domain.Order) {
	body, err := json.Marshal(toOrderCreatedPayload(order))
	if err != nil {
		log.Ctx(ctx).
			Error().
			Err(err).
			Interface("struct", order).
			Msg("failed to marshal order created event")
	}

	err = p.publish(ctx, OrderCreated, body)

	if err != nil {
		log.Ctx(ctx).
			Error().
			Err(err).
			RawJSON("body", body).
			Msg("failed to publish order created event")
	}
}

// PublishOrderStatusUpdateEvent implements [ports.OrderPublisher].
func (p *orderPublisher) PublishOrderStatusUpdateEvent(
	ctx context.Context,
	event ports.OrderStatusUpdateEvent,
) {
	body, err := json.Marshal(toOrderStatusUpdatedPayload(event))
	if err != nil {
		log.Ctx(ctx).
			Error().
			Err(err).
			Interface("struct", event).
			Msg("failed to marshal order status updated event")
	}

	err = p.publish(ctx, OrderStatusUpdated, body)

	if err != nil {
		log.Ctx(ctx).
			Error().
			Err(err).
			RawJSON("body", body).
			Msg("failed to publish order status updated event")
	}
}

func (p *orderPublisher) setupTopology() error {
	exchanges := map[string]bool{}

	for _, cfg := range topologyMap {
		if !exchanges[cfg.exchange] {
			if err := p.channel.ExchangeDeclare(
				cfg.exchange,
				"direct",
				true,  // durable
				false, // auto-delete
				false, // internal
				false, // no-wait
				nil,
			); err != nil {
				return err
			}
			exchanges[cfg.exchange] = true
		}

		if _, err := p.channel.QueueDeclare(
			cfg.queue,
			true,  // durable
			false, // auto-delete
			false, // exclusive
			false, // no-wait
			nil,
		); err != nil {
			return err
		}

		if err := p.channel.QueueBind(
			cfg.queue,
			cfg.routingKey,
			cfg.exchange,
			false,
			nil,
		); err != nil {
			return err
		}
	}

	return nil
}

func (p *orderPublisher) publish(ctx context.Context, eventType OrderEvent, body []byte) error {
	cfg, ok := topologyMap[eventType]
	if !ok {
		return fmt.Errorf("rabbitmq: %w: %s", ErrInvalidEventType, eventType)
	}

	return p.channel.PublishWithContext(
		ctx,
		cfg.exchange,
		cfg.routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{ // nolint:exhaustruct
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    uuid.NewString(),
			Timestamp:    time.Now().UTC(),
			Body:         body,
		},
	)
}
