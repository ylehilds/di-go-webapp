package app

import (
	"log/slog"

	"github.com/byu-oit/golib/runtime/slogx"
)

func NewLogger(cfg Config) *slog.Logger {
	log := slogx.NewFromEnv()
	return log.With(
		slog.String("env", cfg.Env),
	)
}
