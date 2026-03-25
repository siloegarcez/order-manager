package main

import (
	"context"
	"errors"
	"net/http"
	"order-manager/config"
	server "order-manager/internal/adapters/http"
	"order-manager/internal/adapters/mongodb"
	"order-manager/pkg/logger"
	"time"

	"github.com/danielgtaylor/huma/v2/humacli"
	_ "github.com/joho/godotenv/autoload"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog/log"
)

func main() {
	cli := humacli.New(func(hooks humacli.Hooks, conf *config.Config) {
		srv := server.New(conf)
		hooks.OnStart(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			logger.Configure(ctx, *conf)

			db, err := mongodb.Connect(ctx, conf.MongoURI)

			if err != nil {
				log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
			}

			log.Info().Msg("Successfully connected to MongoDB")

			conn, err := amqp.Dial(conf.RabbitMQURI)

			if err != nil {
				log.Fatal().Err(err).Msg("Failed to connect to RabbitMQ")
			}

			log.Info().Msg("Successfully connected to RabbitMQ")

			srv.RegisterRoutes(db, conn)

			log.Info().
				Msgf("%s - Running on port %d", conf.Name, conf.Port)

			err = srv.ListenAndServe()

			if errors.Is(err, http.ErrServerClosed) {
				log.Info().Msg("Server closed.")
			} else {
				log.Error().Err(err).Msg("Server startup failed.")
			}
		})

		hooks.OnStop(func() {
			log.Info().
				Msgf("Shutting down the server, all goroutines must finish the current request within %d seconds...", conf.GracefulShutdownTimeoutSec)

			err := srv.GracefulShutdown()

			if err != nil {
				log.Error().Err(err).Msg("Server shutdown encountered an error.")
			} else {
				log.Info().Msg("Graceful shutdown complete.")
			}
		})
	})

	cli.Run()
}
