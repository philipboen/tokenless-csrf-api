package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/philipboen/tokenless-csrf-api/internal/app"
	"go.uber.org/zap"
)

var TagVersion string = "1.0.0"

func main() {
	application := app.New(TagVersion)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.Start(ctx); err != nil {
		application.Deps.Logger.Error("server encountered an error", zap.Error(err))
		_ = application.Deps.Logger.Sync()
		os.Exit(1)
	}
}
