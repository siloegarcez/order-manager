package mongodb

import (
	"context"
	"order-manager/internal/domain"
	"order-manager/internal/ports"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	databaseName   = "order_manager"
	collectionName = "orders"
)

func NewOrderRepository(client *mongo.Client) ports.OrderRepository {
	collection := client.Database(databaseName).Collection(collectionName)
	return &orderRepository{collection: collection}
}

type orderRepository struct {
	collection *mongo.Collection
}

// CreateOrder implements [ports.OrderRepository].
func (o *orderRepository) CreateOrder(
	ctx context.Context,
	order domain.Order,
) (domain.Order, error) {
	doc, err := toDocument(order)
	if err != nil {
		return domain.Order{}, err
	}

	_, err = o.collection.InsertOne(ctx, doc)

	if err != nil {
		return domain.Order{}, err
	}

	return order, nil
}

// GetOrderByID implements [ports.OrderRepository].
func (o *orderRepository) GetOrderByID(
	ctx context.Context,
	orderID uuid.UUID,
) (domain.Order, error) {
	res := o.collection.FindOne(ctx, bson.M{"order_id": orderID.String()})
	if res.Err() != nil {
		return domain.Order{}, res.Err()
	}

	var doc orderDocument
	err := res.Decode(&doc)
	if err != nil {
		return domain.Order{}, err
	}
	domainOrder, err := doc.ToDomain()
	if err != nil {
		return domain.Order{}, err
	}

	return domainOrder, nil
}

// UpdateOrderStatusByID implements [ports.OrderRepository].
func (o *orderRepository) UpdateOrderStatusByID(
	ctx context.Context,
	orderID uuid.UUID,
	status domain.OrderStatus,
) (domain.Order, error) {
	update := bson.M{"$set": bson.M{"status": status}}

	res := o.collection.FindOneAndUpdate(ctx, bson.M{"order_id": orderID.String()}, update)

	if res.Err() != nil {
		return domain.Order{}, res.Err()
	}

	var doc orderDocument
	err := res.Decode(&doc)
	if err != nil {
		return domain.Order{}, err
	}

	domainOrder, err := doc.ToDomain()
	if err != nil {
		return domain.Order{}, err
	}

	return domainOrder, nil
}

// Ping implements [ports.OrderRepository].
func (o *orderRepository) Ping(ctx context.Context) error {
	return o.collection.Database().Client().Ping(ctx, nil)
}
