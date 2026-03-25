package middleware

import (
	"order-manager/config"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/rs/zerolog/log"
)

func Logger(conf config.Config, api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		newCtx := log.With().
			Caller().
			Stack().
			Str("remote_addr", ctx.RemoteAddr()).Str("proto", ctx.Version().Proto).
			Str("method", ctx.Method()).
			Str("path", ctx.URL().Path).
			Logger().
			WithContext(ctx.Context())
		ctx = huma.WithContext(ctx, newCtx)

		log.Ctx(ctx.Context()).Info().Caller().Msg("Request received")

		reqStart := time.Now()

		next(ctx)

		reqDuration := time.Since(reqStart)

		log.Ctx(ctx.Context()).
			Info().
			Int("status_code", ctx.Status()).
			Float64("response_time_sec", reqDuration.Seconds()).
			Msg("Request completed successfully")
	}
}
