package logger

import (
	"context"
	"order-manager/config"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func Configure(ctx context.Context, conf config.Config) {
	baseLogger := log.With().
		Timestamp().
		Caller().
		Stack().
		Str("version", conf.Version).
		Logger()

	log.Logger = baseLogger.Output(zerolog.ConsoleWriter{Out: os.Stderr}) //nolint:exhaustruct
}
