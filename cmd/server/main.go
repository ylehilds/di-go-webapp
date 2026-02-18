package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/byu-oit/golib/runtime/experimental/appkit"
	"github.com/byu-oit/golib/runtime/slogx"
	"github.com/byu-oit/hw-go-webapp/internal/app"
)

func main() {
	cfg := app.LoadConfig()
	slog.SetDefault(app.NewLogger(cfg))
	mux, dependencies, err := app.Build(cfg)
	if err != nil {
		slog.Error("failed to build app", slogx.Err(err))
		os.Exit(1)
	}

	err = appkit.ServeHTTP(
		context.Background(),
		mux,
		appkit.WithDependencies(dependencies...),
		appkit.WithHealthCheck(),
	)

	if err != nil {
		slog.Error("http server failed", slogx.Err(err))
		os.Exit(1)
	}
}
