package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	// defer func() {
	// 	if err := client.Disconnect(ctx); err != nil {
	// 		log.Panic().Err(err).Msg("Failed to disconnect MongoDB client")
	// 	}
	// }()
	err = client.Ping(ctx, nil)
	return client, err
}
