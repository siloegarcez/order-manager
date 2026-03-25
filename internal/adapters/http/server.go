package http

import (
	"context"
	"fmt"
	"net/http"
	"order-manager/config"
	"order-manager/internal/adapters/http/handler"
	"order-manager/internal/adapters/http/middleware"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type server struct {
	router     *gin.Engine
	huma       huma.API
	httpServer *http.Server
	config     config.Config
}

func New(c *config.Config) *server {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	humaConfig := huma.DefaultConfig(c.Name, c.Version)

	srv := &http.Server{ // nolint:exhaustruct
		Addr:         fmt.Sprintf(":%d", c.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(c.ReadTimeoutSec) * time.Second,
		WriteTimeout: time.Duration(c.WriteTimeoutSec) * time.Second,
		IdleTimeout:  time.Duration(c.IdleTimeoutSec) * time.Second,
	}

	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		if status >= 500 {
			log.Error().
				Int("status", status).
				Str("msg", msg).
				Errs("errors", errs).
				Msg("Server error occurred")
			return &huma.ErrorModel{ // nolint:exhaustruct
				Status: status,
				Title:  http.StatusText(status),
				Detail: http.StatusText(status),
			}
		}
		details := make([]*huma.ErrorDetail, len(errs))
		for i := range errs {
			if converted, ok := errs[i].(huma.ErrorDetailer); ok {
				details[i] = converted.ErrorDetail()
			}
		}
		return &huma.ErrorModel{ // nolint:exhaustruct
			Status: status,
			Title:  http.StatusText(status),
			Detail: msg,
			Errors: details,
		}
	}

	return &server{
		router:     router,
		huma:       humagin.New(router, humaConfig),
		httpServer: srv,
		config:     *c,
	}
}

func (s *server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

func (s *server) GracefulShutdown() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(s.config.GracefulShutdownTimeoutSec)*time.Second,
	)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}

func (s *server) RegisterRoutes(db *mongo.Client, conn *amqp.Connection) {
	s.huma.UseMiddleware(middleware.Logger(s.config, s.huma))
	s.huma.UseMiddleware(middleware.Recoverer(s.config, s.huma))

	handlers, err := handler.GetHandlers(db, conn)

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize handlers")
	}

	registerOrderRoutes(s, handlers)
}
