package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/sandoxlabs99/api/internal/app"
)

func main() {
	application := app.New()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.Start(ctx); err != nil {
		srvErrMsg := fmt.Sprintf("Server encountered an error: %v", err)
		application.Logger.Fatal(srvErrMsg)
	}
}
